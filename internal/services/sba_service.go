package services

import (
	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
	"assess/internal/store"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type SBAService struct {
	gatewayFactory *google.GatewayFactory
	store          *store.Store
	// resultRepo     *repositories.ResultRepository
	repository *repositories.SBAResultRepository
}

func NewSBAService(
	gatewayFactory *google.GatewayFactory,
	appStore *store.Store,
	sbaCacheRepo *repositories.SBAResultRepository,
) *SBAService {
	return &SBAService{
		gatewayFactory: gatewayFactory,
		store:          appStore,
		repository:     sbaCacheRepo,
	}
}

// GetClasses returns the classes whose SBA spreadsheets
// are registered in the application store.
func (s *SBAService) GetClasses() ([]domain.SBAClass, error) {
	if s.store == nil {
		return nil, fmt.Errorf("application store is nil")
	}

	dbFiles := s.store.GetDBFiles()

	classes := make([]domain.SBAClass, 0, len(dbFiles.SheetFiles))

	for _, file := range dbFiles.SheetFiles {
		if strings.TrimSpace(file.Name) == "" ||
			strings.TrimSpace(file.ID) == "" {
			continue
		}

		classes = append(classes, domain.SBAClass{
			Name:          file.Name,
			SpreadsheetID: file.ID,
		})
	}

	return classes, nil
}

// GetClassResults retrieves the Summary tab for a class.
//
// Google Sheets remains the source of truth. This method
// reads the existing calculated values rather than
// recalculating SBA scores in Go.
func (s *SBAService) GetClassResults(className string) (*domain.SBAClassResults, error) {

	className = strings.TrimSpace(className)

	if className == "" {
		return nil, fmt.Errorf("class name is required")
	}

	if s.store == nil {
		return nil, fmt.Errorf("application store is nil")
	}

	dbFiles := s.store.GetDBFiles()

	var spreadsheetID string

	for _, file := range dbFiles.SheetFiles {
		if strings.EqualFold(
			strings.TrimSpace(file.Name),
			className,
		) {
			spreadsheetID = file.ID
			break
		}
	}

	if spreadsheetID == "" {
		return nil, fmt.Errorf(
			"SBA spreadsheet not found for class %q",
			className,
		)
	}

	gatewayValue, err := s.gatewayFactory.Create("sheets")
	if err != nil {
		return nil, fmt.Errorf(
			"create Sheets gateway: %w",
			err,
		)
	}

	sheetsGateway, ok := gatewayValue.(*google.SheetsGateway)
	if !ok {
		return nil, fmt.Errorf(
			"unexpected Sheets gateway type",
		)
	}

	values, err := sheetsGateway.ReadRange(
		spreadsheetID,
		"Summary!A1:ZZ",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"read SBA Summary for %q: %w",
			className,
			err,
		)
	}

	return parseSBAClassResults(className, values)
}

// Helper functions for parsing SBA class results
func parseSBAClassResults(className string, values [][]interface{}) (*domain.SBAClassResults, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf(
			"Summary tab for %q is empty",
			className,
		)
	}

	headers := make([]string, len(values[0]))

	for i, value := range values[0] {
		headers[i] = strings.TrimSpace(
			fmt.Sprint(value),
		)
	}

	columnIndex := make(map[string]int, len(headers))

	for i, header := range headers {
		if header == "" {
			continue
		}

		columnIndex[strings.ToLower(header)] = i
	}

	studentIDIndex, ok := columnIndex["student id"]
	if !ok {
		return nil, fmt.Errorf(
			"Student Id column not found in Summary for %q",
			className,
		)
	}

	fullNameIndex, ok := columnIndex["full name"]
	if !ok {
		return nil, fmt.Errorf(
			"Full Name column not found in Summary for %q",
			className,
		)
	}

	totalIndex, hasTotal := columnIndex["total"]
	averageIndex, hasAverage := columnIndex["average"]
	rawScoreIndex, hasRawScore := columnIndex["raw score"]
	aggregateIndex, hasAggregate := columnIndex["aggregate"]
	positionIndex, hasPosition := columnIndex["position"]

	if !hasTotal || !hasAverage ||
		!hasRawScore || !hasAggregate || !hasPosition {
		return nil, fmt.Errorf(
			"one or more calculated result columns are missing in Summary for %q",
			className,
		)
	}

	result := &domain.SBAClassResults{
		Class:    className,
		Subjects: make([]string, 0),
		Students: make([]domain.SBAStudentResult, 0),
	}

	reservedColumns := map[int]bool{
		studentIDIndex: true,
		fullNameIndex:  true,
		totalIndex:     true,
		averageIndex:   true,
		rawScoreIndex:  true,
		aggregateIndex: true,
		positionIndex:  true,
	}

	subjectColumns := make(map[string]int)

	for i, header := range headers {
		if header == "" || reservedColumns[i] {
			continue
		}

		result.Subjects = append(result.Subjects, header)
		subjectColumns[header] = i
	}

	for rowIndex, row := range values[1:] {
		studentID := getSBAString(row, studentIDIndex)
		fullName := getSBAString(row, fullNameIndex)

		if studentID == "" && fullName == "" {
			continue
		}

		student := domain.SBAStudentResult{
			StudentID:     studentID,
			FullName:      fullName,
			SubjectScores: make(map[string]float64),
			Total:         getSBANumber(row, totalIndex),
			Average:       getSBANumber(row, averageIndex),
			RawScore:      getSBANumber(row, rawScoreIndex),
			Aggregate:     getSBANumber(row, aggregateIndex),
			Position:      getSBAString(row, positionIndex),
		}

		// for subject, index := range subjectColumns {
		// 	student.SubjectScores[subject] = getSBANumber(
		// 		row,
		// 		index,
		// 	)
		// }

		for _, subject := range result.Subjects {
			index := subjectColumns[subject]

			student.SubjectScores[subject] = getSBANumber(
				row,
				index,
			)
		}

		result.Students = append(
			result.Students,
			student,
		)

		_ = rowIndex
	}

	return result, nil
}

func getSBAString(row []interface{}, index int) string {
	if index < 0 || index >= len(row) || row[index] == nil {
		return ""
	}

	return strings.TrimSpace(
		fmt.Sprint(row[index]),
	)
}

func getSBANumber(row []interface{}, index int) float64 {
	value := getSBAString(row, index)

	if value == "" {
		return 0
	}

	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}

	return number
}

// AssignSBAAcademicTeacher grants spreadsheet access
// and saves the academic teacher assignment.
func (s *SBAService) AssignSBAAcademicTeacher(spreadsheetID string, assignment store.TeacherAssignment) error {

	if s.store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	if strings.TrimSpace(spreadsheetID) == "" {
		return fmt.Errorf("spreadsheet ID is required")
	}

	if strings.TrimSpace(assignment.TeacherEmail) == "" {
		return fmt.Errorf("teacher email is required")
	}

	// Step 1: Grant spreadsheet access.
	err := s.AssignTeacher(
		spreadsheetID,
		assignment.TeacherEmail,
	)
	if err != nil {
		return fmt.Errorf("grant SBA spreadsheet access: %w", err)
	}

	// Step 2: Persist the academic assignment.
	err = s.AssignAcademicTeacher(assignment)
	if err != nil {
		return fmt.Errorf("save academic teacher assignment: %w", err)
	}

	return nil
}

// AssignTeacher grants a teacher access to an SBA spreadsheet.
func (s *SBAService) AssignTeacher(spreadsheetID string, teacherEmail string) error {

	spreadsheetID = strings.TrimSpace(spreadsheetID)
	teacherEmail = strings.TrimSpace(teacherEmail)

	if spreadsheetID == "" {
		return fmt.Errorf("spreadsheet ID is required")
	}

	if teacherEmail == "" {
		return fmt.Errorf("teacher email is required")
	}

	if s.gatewayFactory == nil {
		return fmt.Errorf("Google gateway factory is not initialized")
	}

	// Create Drive gateway.
	gatewayValue, err := s.gatewayFactory.Create("drive")

	if err != nil {
		return fmt.Errorf(
			"failed to initialize Drive gateway: %w",
			err,
		)
	}

	// Convert to DriveGateway.
	driveGateway, ok := gatewayValue.(*google.DriveGateway)

	if !ok {
		return fmt.Errorf("invalid Drive gateway")
	}

	// Give the teacher editor access.
	err = driveGateway.ShareFile(
		spreadsheetID,
		teacherEmail,
		"writer",
	)

	if err != nil {
		return err
	}

	return nil
}

// AssignAcademicTeacher saves an academic teacher assignment.
func (s *SBAService) AssignAcademicTeacher(assignment store.TeacherAssignment) error {

	if s.store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	return s.store.AssignTeacher(assignment)
}

// GetAssignedTeachers retrieves teachers with Editor access
// to a particular SBA spreadsheet.
func (s *SBAService) GetAssignedTeachers(spreadsheetID string) ([]domain.SBATeacher, error) {

	spreadsheetID = strings.TrimSpace(spreadsheetID)

	if spreadsheetID == "" {
		return nil, fmt.Errorf("spreadsheet ID is required")
	}

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf(
			"Google gateway factory is not initialized",
		)
	}

	gatewayValue, err := s.gatewayFactory.Create("drive")

	if err != nil {
		return nil, fmt.Errorf(
			"failed to initialize Drive gateway: %w",
			err,
		)
	}

	driveGateway, ok := gatewayValue.(*google.DriveGateway)

	if !ok {
		return nil, fmt.Errorf("invalid Drive gateway")
	}

	permissions, err := driveGateway.ListPermissions(
		spreadsheetID,
	)

	if err != nil {
		return nil, err
	}

	teachers := make([]domain.SBATeacher, 0)

	for _, permission := range permissions {

		// Only include individual users with Editor access.
		if permission.Type != "user" ||
			permission.Role != "writer" {
			continue
		}

		teachers = append(
			teachers,
			domain.SBATeacher{
				Email: permission.EmailAddress,
				Name:  permission.DisplayName,
				Role:  permission.Role,
			},
		)
	}

	return teachers, nil
}

// GetTeacherAssignments retrieves academic teacher assignments
// stored in the application store.
func (s *SBAService) GetTeacherAssignments() []store.TeacherAssignment {
	if s.store == nil {
		return nil
	}

	return s.store.GetTeacherAssignments()
}

// RemoveTeacher removes an individual teacher's Editor access
// from an SBA spreadsheet.
func (s *SBAService) RemoveTeacher(spreadsheetID string, teacherEmail string) error {

	spreadsheetID = strings.TrimSpace(spreadsheetID)
	teacherEmail = strings.TrimSpace(teacherEmail)

	if spreadsheetID == "" {
		return fmt.Errorf("spreadsheet ID is required")
	}

	if teacherEmail == "" {
		return fmt.Errorf("teacher email is required")
	}

	if s.gatewayFactory == nil {
		return fmt.Errorf(
			"Google gateway factory is not initialized",
		)
	}

	gatewayValue, err := s.gatewayFactory.Create("drive")

	if err != nil {
		return fmt.Errorf(
			"failed to initialize Drive gateway: %w",
			err,
		)
	}

	driveGateway, ok := gatewayValue.(*google.DriveGateway)

	if !ok {
		return fmt.Errorf("invalid Drive gateway")
	}

	permissions, err := driveGateway.ListPermissions(
		spreadsheetID,
	)

	if err != nil {
		return err
	}

	// Find the teacher's permission.
	for _, permission := range permissions {

		if permission.Type != "user" {
			continue
		}

		if permission.Role != "writer" {
			continue
		}

		if !strings.EqualFold(
			strings.TrimSpace(permission.EmailAddress),
			teacherEmail,
		) {
			continue
		}

		if permission.Role == "owner" {
			return fmt.Errorf(
				"the file owner cannot be removed",
			)
		}

		return driveGateway.RemovePermission(
			spreadsheetID,
			permission.Id,
		)
	}

	return fmt.Errorf(
		"teacher %s does not have Editor access to this spreadsheet",
		teacherEmail,
	)
}

// RemoveAcademicTeacher removes an academic teacher assignment.
func (s *SBAService) RemoveAcademicTeacher(className string, subject string) error {

	if s.store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	return s.store.RemoveTeacherAssignment(className, subject)
}

// RemoveSBAAcademicTeacher removes a teacher's spreadsheet access
// and their academic teacher assignment.
func (s *SBAService) RemoveSBAAcademicTeacher(
	spreadsheetID string,
	teacherEmail string,
	className string,
	subject string,
) error {

	spreadsheetID = strings.TrimSpace(spreadsheetID)
	teacherEmail = strings.TrimSpace(teacherEmail)
	className = strings.TrimSpace(className)
	subject = strings.TrimSpace(subject)

	if spreadsheetID == "" {
		return fmt.Errorf("spreadsheet ID is required")
	}

	if teacherEmail == "" {
		return fmt.Errorf("teacher email is required")
	}

	if className == "" {
		return fmt.Errorf("class name is required")
	}

	// Step 1: Remove Drive access.
	err := s.RemoveTeacher(spreadsheetID, teacherEmail)
	if err != nil {
		return fmt.Errorf("remove SBA spreadsheet access: %w", err)
	}

	// Step 2: Remove academic assignment.
	err = s.RemoveAcademicTeacher(className, subject)
	if err != nil {
		return fmt.Errorf("remove academic teacher assignment: %w", err)
	}

	return nil
}

func (s *SBAService) GetSBAResults(className string, term string, academicYear string) (*domain.SBAResultsResponse, error) {

	className = strings.TrimSpace(className)
	term = strings.TrimSpace(term)
	academicYear = strings.TrimSpace(academicYear)

	// Validate input.
	if className == "" || term == "" || academicYear == "" {
		return nil, fmt.Errorf(
			"class, term, and academic year are required",
		)
	}

	if s.store == nil {
		return nil, fmt.Errorf("application store is not initialized")
	}

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf("Google gateway factory is not initialized")
	}

	if s.repository == nil {
		return nil, fmt.Errorf("SBA cache repository is not initialized")
	}

	// Determine whether the requested results belong to the current term.
	settings := s.store.GetSettings()

	isCurrent := strings.EqualFold(
		strings.TrimSpace(settings.CurrentTerm),
		term,
	) &&
		strings.TrimSpace(settings.CurrentAcademicYear) == academicYear

	// --------------------------------------------------
	// HISTORICAL TERM/YEAR: Retrieve from SQLite cache.
	// --------------------------------------------------
	if isCurrent {

		cache, err := s.repository.Find(
			className,
			term,
			academicYear,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"retrieve cached SBA results: %w",
				err,
			)
		}

		if cache == nil {
			return nil, fmt.Errorf(
				"no cached SBA results found for %s, %s, %s",
				className,
				term,
				academicYear,
			)
		}

		var response domain.SBAResultsResponse

		if err := json.Unmarshal(
			[]byte(cache.Data),
			&response,
		); err != nil {
			return nil, fmt.Errorf(
				"decode cached SBA results: %w",
				err,
			)
		}

		return &response, nil
	}

	// --------------------------------------------------
	// CURRENT TERM/YEAR: Fetch from Google Sheets.
	// --------------------------------------------------

	// Check for internet connection before attempting to fetch results.
	isOnline := NewNetworkService().IsOnline()
	if !isOnline {
		return nil, fmt.Errorf(
			"no internet connection: can not fetch current SBA results without internet connection.",
		)

	}

	// Retrieve the spreadsheet associated with the selected class.
	dbFiles := s.store.GetDBFiles()

	var spreadsheetID string

	for _, file := range dbFiles.SheetFiles {
		if strings.EqualFold(
			strings.TrimSpace(file.Name),
			className,
		) {
			spreadsheetID = file.ID
			break
		}
	}

	if spreadsheetID == "" {
		return nil, fmt.Errorf(
			"no registered spreadsheet found for class %s",
			className,
		)
	}

	// Create the Google Results Gateway.
	gatewayValue, err := s.gatewayFactory.Create("result")
	if err != nil {
		return nil, fmt.Errorf(
			"create result gateway: %w",
			err,
		)
	}

	resultGateway, ok := gatewayValue.(*google.ResultGateway)
	if !ok {
		return nil, fmt.Errorf(
			"invalid result gateway type",
		)
	}

	// Fetch SBA results from Google Sheets.
	results, err := resultGateway.ReadSubjectResultsFromSpreadsheet(
		spreadsheetID,
		google.ResultFilters{
			Term:         term,
			AcademicYear: academicYear,
			Class:        className,
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"fetch SBA results from Google Sheets: %w",
			err,
		)
	}

	// Build the structured response expected by the frontend.
	response := buildSBAResultsResponse(
		className,
		term,
		academicYear,
		results,
	)

	// Serialize the response for caching.
	data, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf(
			"serialize SBA results: %w",
			err,
		)
	}

	// Prepare the cache record.
	cache := domain.SBAResultCache{
		ClassName:    className,
		Term:         term,
		AcademicYear: academicYear,
		Data:         string(data),
		FetchedAt:    time.Now().Unix(),
	}

	// Save the fetched results to SQLite.
	if err := s.repository.Save(cache); err != nil {
		return nil, fmt.Errorf(
			"save SBA results to cache: %w",
			err,
		)
	}

	// Back up the results to the Master SBA spreadsheet.
	// Cloud backup failure should not prevent results from being displayed.
	if err := s.backupSBAResults(response); err != nil {
		fmt.Printf(
			"Warning: failed to back up SBA results to Master spreadsheet: %v\n",
			err,
		)
	}

	return response, nil
}

func buildSBAResultsResponse(
	className string,
	term string,
	academicYear string,
	results []domain.Result,
) *domain.SBAResultsResponse {

	response := &domain.SBAResultsResponse{
		Term:         term,
		AcademicYear: academicYear,
		Class:        className,
		Results:      make(map[string]domain.SBASubjectResult),
	}

	// Group results by subject.
	subjectResults := make(map[string][]domain.Result)

	for _, result := range results {

		subject := strings.TrimSpace(result.Subject)

		if subject == "" {
			continue
		}

		subjectResults[subject] = append(
			subjectResults[subject],
			result,
		)
	}

	// Build the response for each subject.
	for subject, students := range subjectResults {

		subjectResult := domain.SBASubjectResult{
			Students: make(
				[]domain.SBAIndividualResult,
				0,
				len(students),
			),
		}

		var classTotal float64
		var boysTotal float64
		var girlsTotal float64

		var boysCount int
		var girlsCount int

		for _, student := range students {

			classTotal += student.Total

			switch strings.ToLower(
				strings.TrimSpace(student.Gender),
			) {

			case "male", "m", "boy", "boys":
				boysTotal += student.Total
				boysCount++

			case "female", "f", "girl", "girls":
				girlsTotal += student.Total
				girlsCount++
			}

			subjectResult.Students = append(
				subjectResult.Students,
				domain.SBAIndividualResult{
					StudentID:  student.StudentID,
					FullName:   student.FullName,
					Gender:     student.Gender,
					Test1:      student.Test1,
					GroupWork:  student.GroupWork,
					Test2:      student.Test2,
					Project:    student.Project,
					SubTotal:   student.SubTotal,
					ClassScore: student.ClassScore,
					Exam:       student.Exam,
					ExamScore:  student.ExamScore,
					TotalScore: student.Total,
					Grade:      student.Grade,
					Position:   student.Position,
					Remarks:    student.Remarks,
				},
			)
		}

		// Class average.
		if len(students) > 0 {
			subjectResult.ClassAverage =
				classTotal / float64(len(students))
		}

		// Boys' average.
		if boysCount > 0 {
			subjectResult.BoysAverage =
				boysTotal / float64(boysCount)
		}

		// Girls' average.
		if girlsCount > 0 {
			subjectResult.GirlsAverage =
				girlsTotal / float64(girlsCount)
		}

		response.Results[subject] = subjectResult
	}

	return response
}

// backupSBAResults saves SBA results to the Master SBA spreadsheet.
// Backup errors are logged but do not prevent the user from viewing results.
func (s *SBAService) backupSBAResults(response *domain.SBAResultsResponse) error {

	if response == nil {
		return fmt.Errorf("SBA results response is nil")
	}

	if s.gatewayFactory == nil {
		return fmt.Errorf("Google gateway factory is not initialized")
	}

	gatewayValue, err := s.gatewayFactory.Create("sba_backup")
	if err != nil {
		return fmt.Errorf(
			"create SBA backup gateway: %w",
			err,
		)
	}

	backupGateway, ok := gatewayValue.(*google.SBABackupGateway)
	if !ok {
		return fmt.Errorf(
			"invalid SBA backup gateway type",
		)
	}

	data, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf(
			"serialize SBA backup response: %w",
			err,
		)
	}

	backup := domain.SBAResultBackup{
		ClassName:    response.Class,
		Term:         response.Term,
		AcademicYear: response.AcademicYear,
		Data:         string(data),
		BackedUpAt:   time.Now().Unix(),
	}

	return backupGateway.BackupSBAResults(backup)
}

func (s *SBAService) RestoreSBAResultsBackup(
	className string,
	term string,
	academicYear string,
) (*domain.SBAResultsResponse, error) {

	className = strings.TrimSpace(className)
	term = strings.TrimSpace(term)
	academicYear = strings.TrimSpace(academicYear)

	if className == "" {
		return nil, fmt.Errorf("class name is required")
	}

	if term == "" {
		return nil, fmt.Errorf("term is required")
	}

	if academicYear == "" {
		return nil, fmt.Errorf("academic year is required")
	}

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf("Google gateway factory is not initialized")
	}

	if s.repository == nil {
		return nil, fmt.Errorf("SBA result repository is not initialized")
	}

	// Create the backup gateway.
	gatewayValue, err := s.gatewayFactory.Create("sba_backup")
	if err != nil {
		return nil, fmt.Errorf("create SBA backup gateway: %w", err)
	}

	backupGateway, ok := gatewayValue.(*google.SBABackupGateway)
	if !ok {
		return nil, fmt.Errorf("invalid SBA backup gateway type")
	}

	// Retrieve and verify the backup.
	response, err := backupGateway.RestoreSBAResultsBackup(
		className,
		term,
		academicYear,
	)
	if err != nil {
		return nil, fmt.Errorf("restore SBA backup: %w", err)
	}

	if response == nil {
		return nil, fmt.Errorf("restored SBA response is nil")
	}

	// Serialize the restored response.
	data, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("serialize restored SBA results: %w", err)
	}

	// Persist the restored results to SQLite.
	cache := domain.SBAResultCache{
		ClassName:    className,
		Term:         term,
		AcademicYear: academicYear,
		Data:         string(data),
		FetchedAt:    time.Now().Unix(),
	}

	if err := s.repository.Save(cache); err != nil {
		return nil, fmt.Errorf(
			"save restored SBA results to SQLite: %w",
			err,
		)
	}

	return response, nil
}

func (s *SBAService) VerifySBAResultsBackup(
	className string,
	term string,
	academicYear string,
) (*domain.SBABackupVerification, error) {

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf("Google gateway factory is not initialized")
	}

	gatewayValue, err := s.gatewayFactory.Create("sba_backup")
	if err != nil {
		return nil, fmt.Errorf("create SBA backup gateway: %w", err)
	}

	backupGateway, ok := gatewayValue.(*google.SBABackupGateway)
	if !ok {
		return nil, fmt.Errorf("invalid SBA backup gateway type")
	}

	return backupGateway.VerifySBAResultsBackup(
		className,
		term,
		academicYear,
	)
}
