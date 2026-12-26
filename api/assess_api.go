package api

import (
	"assess/internal/container"
	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
	"assess/internal/services"
	"assess/internal/store"
	"errors"
	"fmt"
	"sync"
)

const OnboardingProgressEvent = "onboarding:progress"

type EventEmitter func(
	event string,
	data ...interface{},
)

type AssessAPI struct {
	container *container.Container
	emit      EventEmitter
	// Protects authentication state during concurrent access.
	authMu sync.RWMutex

	// Tracks authentication for the current application session.
	authenticated bool
}
type ImportStudentsResult struct {
	Imported int `json:"imported"`
}

func NewAssessAPI(c *container.Container, emit EventEmitter) *AssessAPI {

	return &AssessAPI{
		container: c,
		emit:      emit,
	}
}

func (a *AssessAPI) Test() string {
	response := "Assess api test successful."
	fmt.Println(response)
	return response
}
func (a *AssessAPI) IsOnline() bool {
	networkService := services.NewNetworkService()
	return networkService.IsOnline()
}

// =========================Reinstalling the app=========================
func (a *AssessAPI) VerifySBAResultsBackup(
	className string,
	term string,
	academicYear string,
) (*domain.SBABackupVerification, error) {

	return a.container.SBAService.VerifySBAResultsBackup(
		className,
		term,
		academicYear,
	)
}

func (a *AssessAPI) RestoreSBAResultsBackup(
	className string,
	term string,
	academicYear string,
) (*domain.SBAResultsResponse, error) {

	return a.container.SBAService.RestoreSBAResultsBackup(
		className,
		term,
		academicYear,
	)
}

// ===================appStore========================

func (a *AssessAPI) GetAppSheetFiles() store.DBFiles {

	return a.container.Store.GetDBFiles()

}

func (a *AssessAPI) GetAppSettings() store.Settings {

	return a.container.Store.GetSettings()

}
func (a *AssessAPI) GetAppAcademicYears() []string {

	return a.container.Store.GetAcademicYears()

}
func (a *AssessAPI) GetAppStore() (store.StoreData, error) {

	if a.container == nil || a.container.Store == nil {
		return store.StoreData{}, fmt.Errorf("store service is not initialized")
	}

	return a.container.Store.Get(), nil

}

// =========================================================Onboarding========================================
// func (a *AssessAPI) OnboardSchool() (*domain.OnboardingResult, error) {
// 	if a.container == nil || a.container.OnboardingService == nil {
// 		return nil, fmt.Errorf("onboarding service is not initialized")
// 	}
// 	return a.container.OnboardingService.OnboardSchool(nil)
// }

func (a *AssessAPI) OnboardSchool() (*domain.OnboardingResult, error) {

	if a.container == nil {
		return nil, fmt.Errorf("application container is nil")
	}

	if a.container.OnboardingService == nil {
		return nil, fmt.Errorf(
			"onboarding service is not initialized",
		)
	}

	result, err := a.container.OnboardingService.OnboardSchool(
		func(progress domain.OnboardingProgress) {
			if a.emit == nil {
				return
			}

			a.emit(
				OnboardingProgressEvent,
				progress,
			)
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// ==============================Students========================================

func (a *AssessAPI) AddStudent(student domain.StudentInput) (string, error) {
	// call student service to create the student
	if a.container == nil || a.container.StudentService == nil {
		return "", fmt.Errorf("student service is not initialized")
	}

	res, err := a.container.StudentService.CreateStudent(student)

	if err != nil {
		return "", err
	}

	a.container.SyncService.RunPushSync()

	return res, nil

}

func (a *AssessAPI) GetStudents() ([]domain.Student, error) {
	if a.container == nil || a.container.StudentService == nil {
		return nil, fmt.Errorf("student service is not initialized")
	}
	return a.container.StudentService.GetStudents()
}

func (a *AssessAPI) ImportStudentsFromGoogle() error {
	if a.container == nil || a.container.StudentService == nil {
		return fmt.Errorf("student service is not initialized")
	}

	if !a.IsOnline() {
		return errors.New(
			"batch import cannot be performed while offline",
		)
	}

	return a.container.StudentService.ImportStudentsFromGoogle()
}

func (a *AssessAPI) ImportStudentsFromExcel(filePath string) (*ImportStudentsResult, error) {

	if a.container == nil || a.container.StudentService == nil {
		return &ImportStudentsResult{}, fmt.Errorf(
			"student service is not initialized",
		)
	}
	fmt.Println(a.IsOnline())
	if !a.IsOnline() {
		return &ImportStudentsResult{}, errors.New(
			"batch import cannot be performed while offline",
		)
	}

	// const filePath =

	res, err := a.container.StudentService.ImportStudentsFromExcel(filePath)
	if err != nil {
		if res != nil {
			return &ImportStudentsResult{
				Imported: res.Imported,
			}, err
		}

		return &ImportStudentsResult{}, err
	}

	if res == nil {
		return &ImportStudentsResult{}, fmt.Errorf(
			"student import returned no result",
		)
	}

	// Attempt to synchronize imported students.
	if err := a.container.SyncService.RunPushSync(); err != nil {
		return &ImportStudentsResult{
			Imported: res.Imported,
		}, fmt.Errorf(
			"%d students imported locally, but Google Sheets synchronization failed: %w",
			res.Imported,
			err,
		)
	}

	return &ImportStudentsResult{
		Imported: res.Imported,
	}, nil
}
func (a *AssessAPI) UpdateStudent(input domain.StudentInput) (string, error) {

	if a.container == nil || a.container.StudentService == nil {
		return "", fmt.Errorf("student service is not initialized")
	}

	res, err := a.container.StudentService.UpdateStudent(input)
	if err != nil {
		return "", err
	}

	a.container.SyncService.RunUpdate()

	return res, nil
}

func (a *AssessAPI) UpdateStudents(input []domain.StudentInput) (string, error) {

	if a.container == nil || a.container.StudentService == nil {
		return "", fmt.Errorf("student service is not initialized")
	}

	res, err := a.container.StudentService.UpdateStudents(input)
	if err != nil {
		return "", err
	}

	a.container.SyncService.RunPushSync()

	return res, nil
}

func (a *AssessAPI) DeleteStudent(input domain.StudentInput) (string, error) {
	fmt.Println("DeleteStudent called with input:", input)
	if a.container == nil || a.container.StudentService == nil {
		return "", fmt.Errorf("student service is not initialized")
	}

	res, err := a.container.StudentService.DeleteStudent(input)
	if err != nil {
		return "", err
	}

	a.container.SyncService.RunPushSync()

	return res, nil
}

func (a *AssessAPI) DeleteStudents(input []domain.StudentInput) (string, error) {

	if a.container == nil || a.container.StudentService == nil {
		return "", fmt.Errorf("student service is not initialized")
	}

	res, err := a.container.StudentService.DeleteStudents(input)
	if err != nil {
		return "", err
	}

	a.container.SyncService.RunPushSync()

	return res, nil
}

// ========================Results=================================================

func (a *AssessAPI) GetResults(filters google.ResultFilters) (repositories.ResultResonseData, error) {
	if a.container == nil || a.container.ResultService == nil {
		return repositories.ResultResonseData{}, fmt.Errorf("student service is not initialized")
	}

	return a.container.ResultService.GetResults(filters)
}

func (a *AssessAPI) GetStudentResults(studentID string) ([]domain.StudentTermResults, error) {

	if a.container == nil || a.container.ResultService == nil {
		return nil, fmt.Errorf("student service is not initialized")
	}
	return a.container.ResultService.GetStudentResults(studentID)
}

func (a *AssessAPI) GetClassResults(filters google.ResultFilters) (domain.ClassResultsResponse, error) {

	if a.container == nil || a.container.ResultService == nil {
		return domain.ClassResultsResponse{}, fmt.Errorf("student service is not initialized")
	}
	// return a.container.ResultService.GetStudentResults(studentID)
	return a.container.ResultService.GetClassResults(filters)
}

func (a *AssessAPI) GetMockResults(filters repositories.MockResultFilters) ([]domain.MockResult, error) {
	if a.container == nil || a.container.ResultService == nil {
		return nil, fmt.Errorf("student service is not initialized")
	}

	return a.container.ResultService.GetMockResults(filters)
}

func (a *AssessAPI) GetStudentMockResults(studentID string) ([]domain.MockResult, error) {
	if a.container == nil || a.container.ResultService == nil {
		return nil, fmt.Errorf("student service is not initialized")
	}

	return a.container.ResultService.GetStudentMockResults(studentID)
}

// GetResultSlipData retrieves the school information
// and settings required by the result-slip renderer.
func (a *AssessAPI) GetResultSlipData() (domain.ResultSlipData, error) {

	if a.container == nil {
		return domain.ResultSlipData{}, fmt.Errorf(
			"application container is not initialized",
		)
	}

	if a.container.Store == nil {
		return domain.ResultSlipData{}, fmt.Errorf(
			"application store is not initialized",
		)
	}

	school := a.container.Store.GetSchool()
	settings := a.container.Store.GetSettings()

	return domain.ResultSlipData{
		School: domain.ResultSlipSchool{
			Name:           school.Name,
			Address:        school.Address,
			LogoPath:       school.LogoPath,
			Email:          school.Email,
			PrimaryPhone:   school.PrimaryPhone,
			SecondaryPhone: school.SecondaryPhone,
		},
		Settings: domain.ResultSlipSettings{
			TotalAttendance: settings.TotalAttendance,
			VacationDate:    settings.VacationDate,
			NextTermBegins:  settings.NextTermBegins,
			Tuition:         settings.Tuition,
			Feeding:         settings.Feeding,
		},
	}, nil
}

// ===================================SBAs========================================
func (a *AssessAPI) AssignSBATeacher(spreadsheetID string, teacherEmail string) error {

	if a.container == nil {
		return fmt.Errorf("application container is not initialized")
	}

	if a.container.SBAService == nil {
		return fmt.Errorf("SBA service is not initialized")
	}

	if !a.IsOnline() {
		return fmt.Errorf("you must be online to assign a teacher")
	}

	return a.container.SBAService.AssignTeacher(
		spreadsheetID,
		teacherEmail,
	)
}

func (a *AssessAPI) AssignSBAAcademicTeacher(spreadsheetID string, assignment store.TeacherAssignment) error {

	if a.container == nil {
		return fmt.Errorf("application container is not initialized")
	}

	if a.container.SBAService == nil {
		return fmt.Errorf("SBA service is not initialized")
	}

	if !a.IsOnline() {
		return fmt.Errorf("you must be online to assign an SBA teacher")
	}

	return a.container.SBAService.AssignSBAAcademicTeacher(
		spreadsheetID,
		assignment,
	)
}

func (a *AssessAPI) GetSBATeachers(spreadsheetID string) ([]domain.SBATeacher, error) {

	if a.container == nil {
		return nil, fmt.Errorf(
			"application container is not initialized",
		)
	}

	if a.container.SBAService == nil {
		return nil, fmt.Errorf(
			"SBA service is not initialized",
		)
	}

	if !a.IsOnline() {
		return nil, fmt.Errorf(
			"you must be online to retrieve assigned teachers",
		)
	}

	return a.container.SBAService.GetAssignedTeachers(
		spreadsheetID,
	)
}

func (a *AssessAPI) GetTeacherAssignments() ([]store.TeacherAssignment, error) {
	if a.container == nil {
		return nil, fmt.Errorf("application container is not initialized")
	}

	if a.container.SBAService == nil {
		return nil, fmt.Errorf("SBA service is not initialized")
	}

	return a.container.SBAService.GetTeacherAssignments(), nil
}

func (a *AssessAPI) RemoveSBATeacher(spreadsheetID string, teacherEmail string) error {

	if a.container == nil {
		return fmt.Errorf(
			"application container is not initialized",
		)
	}

	if a.container.SBAService == nil {
		return fmt.Errorf(
			"SBA service is not initialized",
		)
	}

	if !a.IsOnline() {
		return fmt.Errorf(
			"you must be online to remove a teacher",
		)
	}

	return a.container.SBAService.RemoveTeacher(
		spreadsheetID,
		teacherEmail,
	)
}

func (a *AssessAPI) RemoveSBAAcademicTeacher(
	spreadsheetID string,
	teacherEmail string,
	className string,
	subject string,
) error {

	if a.container == nil {
		return fmt.Errorf("application container is not initialized")
	}

	if a.container.SBAService == nil {
		return fmt.Errorf("SBA service is not initialized")
	}

	if !a.IsOnline() {
		return fmt.Errorf("you must be online to remove an SBA teacher")
	}

	return a.container.SBAService.RemoveSBAAcademicTeacher(
		spreadsheetID,
		teacherEmail,
		className,
		subject,
	)
}

func (a *AssessAPI) GetSBAClasses() ([]domain.SBAClass, error) {
	if a.container == nil {
		return nil, fmt.Errorf("application container is unavailable")
	}

	if a.container.SBAService == nil {
		return nil, fmt.Errorf("SBA service is unavailable")
	}

	return a.container.SBAService.GetClasses()
}

func (a *AssessAPI) GetSBAClassResults(className string) (*domain.SBAClassResults, error) {
	if a.container == nil {
		return nil, fmt.Errorf("application container is unavailable")
	}

	if a.container.SBAService == nil {
		return nil, fmt.Errorf("SBA service is unavailable")
	}

	return a.container.SBAService.GetClassResults(className)
}

func (a *AssessAPI) GetSBAResults(
	className string,
	term string,
	academicYear string,
) (*domain.SBAResultsResponse, error) {

	if a.container == nil {
		return nil, fmt.Errorf(
			"application container is unavailable",
		)
	}

	if a.container.SBAService == nil {
		return nil, fmt.Errorf(
			"SBA service is unavailable",
		)
	}

	fmt.Println("GetSBAResults called with parameters:", className, term, academicYear)

	return a.container.SBAService.GetSBAResults(
		className,
		term,
		academicYear,
	)
}

// ===================================SBAs========================================

// ====================================================================================================
// Local Auth
// IsPasswordSet reports whether an initial password has been configured.
func (a *AssessAPI) IsPasswordSet() (bool, error) {
	if a.container == nil || a.container.AuthService == nil {
		return false, errors.New(
			"authentication service is not initialized",
		)
	}

	return a.container.AuthService.IsPasswordSet()
}

// SetInitialPassword configures the password during first launch.
func (a *AssessAPI) SetInitialPassword(password string) error {
	if a.container == nil || a.container.AuthService == nil {
		return errors.New(
			"authentication service is not initialized",
		)
	}

	if err := a.container.AuthService.SetInitialPassword(password); err != nil {
		return err
	}

	// Start an authenticated session after successful setup.
	a.authMu.Lock()
	a.authenticated = true
	a.authMu.Unlock()

	return nil
}

// Login verifies the password and starts an authenticated session.
func (a *AssessAPI) Login(password string) error {
	if a.container == nil || a.container.AuthService == nil {
		return errors.New(
			"authentication service is not initialized",
		)
	}

	if err := a.container.AuthService.VerifyPassword(password); err != nil {
		return err
	}

	a.authMu.Lock()
	a.authenticated = true
	a.authMu.Unlock()

	return nil
}

// Logout ends the current authenticated session.
func (a *AssessAPI) Logout() error {
	a.authMu.Lock()
	defer a.authMu.Unlock()

	a.authenticated = false

	return nil
}

// IsAuthenticated reports whether the current session is authenticated.
func (a *AssessAPI) IsAuthenticated() bool {
	a.authMu.RLock()
	defer a.authMu.RUnlock()

	return a.authenticated
}
