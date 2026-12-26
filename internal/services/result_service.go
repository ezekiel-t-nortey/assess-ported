package services

import (
	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
	"assess/internal/store"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type ResultService struct {
	repository     *repositories.ResultRepository
	gatewayFactory *google.GatewayFactory
	store          *store.Store
}

type ResultResonseData struct {
	Results []domain.Result `json:"results omitempty"`
	Remarks []domain.Remark `json:"remarks omitempty"`
}

type MockFilter struct {
	Term         string `json:"term"`
	AcademicYear string `json:"academic_year"`
	Number       uint   `json:"number"`
}

func NewResultService(
	repository *repositories.ResultRepository,
	gatewayFactory *google.GatewayFactory,
	store *store.Store,
) *ResultService {
	return &ResultService{
		repository:     repository,
		gatewayFactory: gatewayFactory,
		store:          store,
	}
}

func (s *ResultService) GetResults(filters google.ResultFilters) (repositories.ResultResonseData, error) {

	settings := s.store.GetSettings()

	repoFilter := repositories.ResultFilters{
		Term:         filters.Term,
		AcademicYear: filters.AcademicYear,
		Class:        filters.Class,
	}

	// Historical results are retrieved from SQLite.
	isCurrentPeriod :=
		filters.Term == settings.CurrentTerm &&
			filters.AcademicYear == settings.CurrentAcademicYear

	if !isCurrentPeriod {

		results, err := s.repository.FIndClassResults(repoFilter)

		if err != nil {
			return repositories.ResultResonseData{}, fmt.Errorf(
				"retrieve historical class results: %w",
				err,
			)
		}
		var term string = "term 1"
		s.store.SetSettings(store.SettingsPatch{CurrentTerm: &term})
		return results, nil
	}

	// Resolve the SBA spreadsheet belonging to the selected class.
	spreadsheetID, err := s.getClassSBASpreadsheetID(filters.Class)

	if err != nil {
		return repositories.ResultResonseData{}, err
	}

	// Create the Google ResultGateway.
	rawGateway, err := s.gatewayFactory.Create("result")

	if err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"create result gateway: %w",
			err,
		)
	}

	gateway, ok := rawGateway.(*google.ResultGateway)

	if !ok {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"invalid result gateway type",
		)
	}

	// Fetch fresh subject results from the class SBA spreadsheet.
	results, err := gateway.ReadSubjectResultsFromSpreadsheet(
		spreadsheetID,
		filters,
	)

	if err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"fetch class results from Google Sheets: %w",
			err,
		)
	}

	// Synchronize the fetched results with SQLite.
	if err := s.repository.SyncClassResults(repoFilter, results); err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"synchronize class results: %w",
			err,
		)
	}

	// Fetch remarks.
	// remarks, err := gateway.ReadRemarks(filters)
	remarks, err := gateway.ReadRemarksFromSpreadsheet(
		spreadsheetID,
		filters,
	)

	if err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"fetch class remarks: %w",
			err,
		)
	}

	// Synchronize remarks with SQLite.
	if err := s.repository.UpsertRemarks(remarks); err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"synchronize class remarks: %w",
			err,
		)
	}

	// Prepare the complete response.
	data := repositories.ResultResonseData{
		Results: results,
		Remarks: remarks,
	}

	// Back up the results and remarks.
	serializedData, err := json.Marshal(data)
	if err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"serialize class results for backup: %w",
			err,
		)
	}

	backup := domain.ResultsBackup{
		ClassName:    filters.Class,
		Term:         filters.Term,
		AcademicYear: filters.AcademicYear,
		Data:         string(serializedData),
	}

	if err := gateway.BackupClassResults(backup); err != nil {
		return repositories.ResultResonseData{}, fmt.Errorf(
			"backup class results: %w",
			err,
		)
	}

	return data, nil
}

func (s *ResultService) GetStudentResults(studentID string) ([]domain.StudentTermResults, error) {

	if strings.TrimSpace(studentID) == "" {
		return nil, fmt.Errorf("student ID is required")
	}

	// Retrieve all subject results across academic periods.
	results, err := s.repository.FindResultById(studentID)
	if err != nil {
		return nil, fmt.Errorf("retrieve student results: %w", err)
	}

	// Retrieve all remarks across academic periods.
	remarks, err := s.repository.FindRemarksByStudentID(studentID)
	if err != nil {
		return nil, fmt.Errorf("retrieve student remarks: %w", err)
	}

	type periodKey struct {
		Class        string
		AcademicYear string
		Term         string
	}

	periods := make(map[periodKey]int)

	studentResults := make([]domain.StudentTermResults, 0)

	// Group subject results by academic period.
	for _, result := range results {

		key := periodKey{
			Class:        result.Class,
			AcademicYear: result.AcademicYear,
			Term:         result.Term,
		}

		index, exists := periods[key]

		if !exists {
			index = len(studentResults)
			periods[key] = index

			studentResults = append(studentResults, domain.StudentTermResults{
				Class:        result.Class,
				AcademicYear: result.AcademicYear,
				Term:         result.Term,
				Results:      make([]domain.Result, 0),
			})
		}

		studentResults[index].Results = append(
			studentResults[index].Results,
			result,
		)
	}

	// Attach remarks to their corresponding academic periods.
	for _, remark := range remarks {

		key := periodKey{
			Class:        remark.Class,
			AcademicYear: remark.Year,
			Term:         remark.Term,
		}

		index, exists := periods[key]

		if !exists {
			// Preserve periods that have remarks but no subject results.
			index = len(studentResults)
			periods[key] = index

			studentResults = append(studentResults, domain.StudentTermResults{
				Class:        remark.Class,
				AcademicYear: remark.Year,
				Term:         remark.Term,
				Results:      make([]domain.Result, 0),
			})
		}

		remarkCopy := remark
		studentResults[index].Remark = &remarkCopy
	}

	// Keep academic periods in a predictable order.
	sort.Slice(studentResults, func(i, j int) bool {
		if studentResults[i].AcademicYear != studentResults[j].AcademicYear {
			return studentResults[i].AcademicYear < studentResults[j].AcademicYear
		}

		if studentResults[i].Class != studentResults[j].Class {
			return studentResults[i].Class < studentResults[j].Class
		}

		return studentResults[i].Term < studentResults[j].Term
	})

	return studentResults, nil
}

// func (s *ResultService) GetClassResults(filters google.ResultFilters) (domain.ClassResultsResponse, error) {

// 	data, err := s.GetResults(filters)
// 	if err != nil {
// 		return domain.ClassResultsResponse{}, err
// 	}

// 	return domain.ClassResultsResponse{
// 		Class:        filters.Class,
// 		Term:         filters.Term,
// 		AcademicYear: filters.AcademicYear,
// 		Students:     groupResultsByStudent(data.Results),
// 		Remarks:      data.Remarks,
// 	}, nil
// }

func (s *ResultService) GetClassResults(filters google.ResultFilters) (domain.ClassResultsResponse, error) {

	// Retrieve subject results and remarks using the existing logic.
	data, err := s.GetResults(filters)
	if err != nil {
		return domain.ClassResultsResponse{}, err
	}

	// settings := s.store.GetSettings()

	// isCurrentPeriod :=
	// 	filters.Term == settings.CurrentTerm &&
	// 		filters.AcademicYear == settings.CurrentAcademicYear

	// fmt.Println(isCurrentPeriod)

	// // Historical results currently come from SQLite.
	// // Summary information is not yet stored in SQLite.
	// if !isCurrentPeriod {
	// 	return domain.ClassResultsResponse{
	// 		Class:        filters.Class,
	// 		Term:         filters.Term,
	// 		AcademicYear: filters.AcademicYear,
	// 		Students:     groupResultsByStudent(data.Results),
	// 		Remarks:      data.Remarks,
	// 	}, nil
	// }

	// Resolve the class SBA spreadsheet.
	spreadsheetID, err := s.getClassSBASpreadsheetID(filters.Class)
	if err != nil {
		return domain.ClassResultsResponse{}, err
	}

	// Create the ResultGateway.
	rawGateway, err := s.gatewayFactory.Create("result")
	if err != nil {
		return domain.ClassResultsResponse{}, fmt.Errorf(
			"create result gateway: %w",
			err,
		)
	}

	gateway, ok := rawGateway.(*google.ResultGateway)
	if !ok {
		return domain.ClassResultsResponse{}, fmt.Errorf(
			"invalid result gateway type",
		)
	}

	// Read the authoritative class summary.
	summaryStudents, err := gateway.ReadClassSummaryFromSpreadsheet(
		spreadsheetID,
	)
	if err != nil {
		return domain.ClassResultsResponse{}, fmt.Errorf(
			"read class summary: %w",
			err,
		)
	}

	// Group subject results by student.
	groupedStudents := groupResultsByStudent(data.Results)

	// Index grouped subject results by StudentID.
	resultsByStudent := make(map[string]domain.StudentResults)

	for _, student := range groupedStudents {
		resultsByStudent[student.StudentID] = student
	}

	// Attach subject results to the corresponding summary records.
	for i := range summaryStudents {
		if student, exists := resultsByStudent[summaryStudents[i].StudentID]; exists {
			summaryStudents[i].Results = student.Results
		} else {
			summaryStudents[i].Results = make([]domain.Result, 0)
		}
	}

	return domain.ClassResultsResponse{
		Class:        filters.Class,
		Term:         filters.Term,
		AcademicYear: filters.AcademicYear,
		Students:     summaryStudents,
		Remarks:      data.Remarks,
	}, nil
}

func (s *ResultService) GetRemarks(filters google.ResultFilters) ([]domain.Remark, error) {

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf(
			"Google gateway is not initialized",
		)
	}

	rawGateway, err := s.gatewayFactory.Create("result")
	if err != nil {
		return nil, err
	}

	gateway, ok := rawGateway.(*google.ResultGateway)
	if !ok {
		return nil, fmt.Errorf(
			"invalid result gateway",
		)
	}

	remarks, err := gateway.ReadRemarks(filters)
	if err != nil {
		return nil, fmt.Errorf(
			"read remarks from Google: %w",
			err,
		)
	}

	return remarks, nil
}

func (s *ResultService) GetMockResults(filters repositories.MockResultFilters) ([]domain.MockResult, error) {

	// settings := s.store.GetSettings()

	// if filters.MockNumber == settings.CurrentMockNumber || filters.AcademicYear == settings.CurrentAcademicYear {
	// 	return s.repository.GetMock(filters)
	// }

	// else  get results from Google and upsert to local database
	// if s.gatewayFactory == nil {
	// 	return nil, fmt.Errorf(
	// 		"Google gateway is not initialized",
	// 	)
	// }

	// rawGateway, err := s.gatewayFactory.Create("result")
	// if err != nil {
	// 	return nil, err
	// }

	// gateway, ok := rawGateway.(*google.ResultGateway)
	// if !ok {
	// 	return nil, fmt.Errorf(
	// 		"invalid result gateway",
	// 	)
	// }

	// results, err := gateway.ReadSubjectResults(filters)
	// if err != nil {
	// 	return nil, fmt.Errorf(
	// 		"read results from Google: %w",
	// 		err,
	// 	)
	// }

	return []domain.MockResult{}, nil
}

func (s *ResultService) GetStudentMockResults(studentId string) ([]domain.MockResult, error) {

	results, err := s.repository.FindMockById(studentId)
	if err != nil {
		return nil, fmt.Errorf(
			"get mock results from local database: %w",
			err,
		)
	}

	return results, nil
}

func (s *ResultService) getClassSBASpreadsheetID(className string) (string, error) {

	if className == "" {
		return "", fmt.Errorf("class name is required")
	}

	sheetFiles := s.store.GetDBFiles().SheetFiles

	for _, file := range sheetFiles {

		if strings.EqualFold(strings.TrimSpace(file.Name), strings.TrimSpace(className)) {

			if file.ID == "" {
				return "", fmt.Errorf(
					"SBA spreadsheet ID is empty for class %s",
					className,
				)
			}

			return file.ID, nil
		}
	}

	return "", fmt.Errorf(
		"no SBA spreadsheet found for class %s",
		className,
	)
}

func groupResultsByStudent(results []domain.Result) []domain.StudentResults {
	students := make([]domain.StudentResults, 0)
	studentIndexes := make(map[string]int)

	for _, result := range results {
		index, exists := studentIndexes[result.StudentID]

		if !exists {
			index = len(students)

			studentIndexes[result.StudentID] = index

			students = append(students, domain.StudentResults{
				StudentID: result.StudentID,
				FullName:  result.FullName,
				Gender:    result.Gender,
				Results:   make([]domain.Result, 0),
			})
		}

		students[index].Results = append(
			students[index].Results,
			result,
		)
	}

	return students
}
