package store

import (
	"assess/internal/domain"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Type definitions

type School struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	LogoPath       string `json:"logoPath"`
	Email          string `json:"email"`
	PrimaryPhone   string `json:"primaryPhone"`
	SecondaryPhone string `json:"secondaryPhone"`
	Category       string `json:"category"`
	Stream         int    `json:"stream"`
	Password       string `json:"password"`
	IsActivated    bool   `json:"isActivated"`
}

type Settings struct {
	CurrentTerm         string  `json:"currentTerm"`
	CurrentAcademicYear string  `json:"currentAcademicYear"`
	TotalAttendance     int     `json:"totalAttendance"`
	VacationDate        string  `json:"vacationDate"`
	NextTermBegins      string  `json:"nextTermBegins"`
	Tuition             float64 `json:"tuition"`
	Feeding             float64 `json:"feeding"`
}

type DBFiles struct {
	BackendFolderID  string `json:"backendFolderId"`
	StudentsFolderID string `json:"studentsFolderId"`
	ResultsFolderID  string `json:"resultsFolderId"`
	SBAFolderID      string `json:"sbaFolderId"`
	MockFolderID     string `json:"mockFolderId"`

	StudentsSpreadsheet string `json:"studentsSpreadsheet"`
	ResultsSpreadsheet  string `json:"resultsSpreadSheet"`

	MasterSBASpreadsheet string             `json:"masterSbaSpreadsheet"`
	MasterMockResult     string             `json:"masterMockResult"`
	MockScoreSheet       string             `json:"mockScoreSheet"`
	SheetFiles           []domain.SheetFile `json:"sheetFiles"`
}

type TeacherAssignment struct {
	ClassName    string `json:"className"`
	TeacherName  string `json:"teacherName"`
	TeacherEmail string `json:"teacherEmail"`
	Subject      string `json:"subject,omitempty"`
}

type StoreData struct {
	School              School              `json:"school"`
	Settings            Settings            `json:"settings"`
	AcademicYears       []string            `json:"academicYears"`
	DBFiles             DBFiles             `json:"dbFiles"`
	DriveStartPageToken string              `json:"driveStartPageToken"`
	TeacherAssignments  []TeacherAssignment `json:"teacherAssignments"`
}

type Store struct {
	path string
	mu   sync.RWMutex
	data StoreData
}

type DBFilesPatch struct {
	BackendFolderID  *string `json:"backendFolderId,omitempty"`
	StudentsFolderID *string `json:"studentsFolderId,omitempty"`
	ResultsFolderID  *string `json:"resultsFolderId,omitempty"`
	SBAFolderID      *string `json:"sbaFolderId,omitempty"`
	MockFolderID     *string `json:"mockFolderId,omitempty"`

	StudentsSpreadsheet *string `json:"studentsSpreadsheet,omitempty"`
	ResultsSpreadsheet  *string `json:"resultsSpreadSheet,omitempty"`

	MasterSBASpreadsheet *string             `json:"masterSbaSpreadsheet,omitempty"`
	MasterMockResult     *string             `json:"masterMockResult,omitempty"`
	MockScoreSheet       *string             `json:"mockScoreSheet,omitempty"`
	SheetFiles           *[]domain.SheetFile `json:"sheetFiles,omitempty"`
}

type SchoolPatch struct {
	Name           *string `json:"name,omitempty"`
	Address        *string `json:"address,omitempty"`
	LogoPath       *string `json:"logoPath,omitempty"`
	Email          *string `json:"email,omitempty"`
	PrimaryPhone   *string `json:"primaryPhone,omitempty"`
	SecondaryPhone *string `json:"secondaryPhone,omitempty"`
	Category       *string `json:"category,omitempty"`
	Stream         *int    `json:"stream,omitempty"`
	Password       *string `json:"password,omitempty"`
	IsActivated    *bool   `json:"isActivated,omitempty"`
}

type SettingsPatch struct {
	CurrentTerm         *string  `json:"currentTerm,omitempty"`
	CurrentAcademicYear *string  `json:"currentAcademicYear,omitempty"`
	TotalAttendance     *int     `json:"totalAttendance,omitempty"`
	VacationDate        *string  `json:"vacationDate,omitempty"`
	NextTermBegins      *string  `json:"nextTermBegins,omitempty"`
	Tuition             *float64 `json:"tuition,omitempty"`
	Feeding             *float64 `json:"feeding,omitempty"`
}

// Constructor

func New(dataDir string) (*Store, error) {

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	path := filepath.Join(
		dataDir,
		"store.json",
	)

	s := &Store{
		path: path,
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := s.save(); err != nil {
			return nil, err
		}

		return s, nil
	}

	if err := s.load(); err != nil {
		return nil, err
	}

	return s, nil
}

// Getters

func (s *Store) load() error {

	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)

	if err != nil {
		return err
	}

	return json.Unmarshal(data, &s.data)
}

func (s *Store) save() error {

	data, err := json.MarshalIndent(
		s.data,
		"",
		"  ",
	)

	if err != nil {
		return err
	}

	return os.WriteFile(
		s.path,
		data,
		0600,
	)
}

func (s *Store) Get() StoreData {

	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data
}

func (s *Store) GetDBFiles() DBFiles {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// fmt.Println("Getting DBFiles:", s.data.DBFiles)
	return s.data.DBFiles
}

func (s *Store) GetItem(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	switch key {
	case "school":
		return s.data.School, true
	case "settings":
		return s.data.Settings, true
	case "academicYears":
		return s.data.AcademicYears, true

	case "dbFiles":
		return s.data.DBFiles, true
	default:
		return nil, false
	}
}

func (s *Store) GetDriveStartPageToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data.DriveStartPageToken
}

func (s *Store) GetSettings() Settings {

	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data.Settings
}

func (s *Store) GetAcademicYears() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	years := make([]string, len(s.data.AcademicYears))
	copy(years, s.data.AcademicYears)

	return years
}

func (s *Store) GetSchool() School {

	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data.School
}

func (s *Store) GetSchoolName() string {

	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data.School.Name
}

func (s *Store) GetTeacherAssignments() []TeacherAssignment {
	s.mu.RLock()
	defer s.mu.RUnlock()

	assignments := make([]TeacherAssignment, len(s.data.TeacherAssignments))
	copy(assignments, s.data.TeacherAssignments)

	return assignments
}

func (s *Store) Path() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.path
}

// setters

func (s *Store) SetDBFiles(patch DBFilesPatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if patch.BackendFolderID != nil {
		s.data.DBFiles.BackendFolderID = *patch.BackendFolderID
	}

	if patch.StudentsFolderID != nil {
		s.data.DBFiles.StudentsFolderID = *patch.StudentsFolderID
	}

	if patch.ResultsFolderID != nil {
		s.data.DBFiles.ResultsFolderID = *patch.ResultsFolderID
	}

	if patch.SBAFolderID != nil {
		s.data.DBFiles.SBAFolderID = *patch.SBAFolderID
	}

	if patch.MockFolderID != nil {
		s.data.DBFiles.MockFolderID = *patch.MockFolderID
	}

	if patch.StudentsSpreadsheet != nil {
		s.data.DBFiles.StudentsSpreadsheet = *patch.StudentsSpreadsheet
	}

	if patch.ResultsSpreadsheet != nil {
		s.data.DBFiles.ResultsSpreadsheet = *patch.ResultsSpreadsheet
	}

	if patch.MasterSBASpreadsheet != nil {
		s.data.DBFiles.MasterSBASpreadsheet = *patch.MasterSBASpreadsheet
	}

	if patch.MasterMockResult != nil {
		s.data.DBFiles.MasterMockResult = *patch.MasterMockResult
	}

	if patch.MockScoreSheet != nil {
		s.data.DBFiles.MockScoreSheet = *patch.MockScoreSheet
	}

	if patch.SheetFiles != nil {
		s.data.DBFiles.SheetFiles = *patch.SheetFiles
	}

	return s.save()
}

func (s *Store) SetDriveStartPageToken(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.DriveStartPageToken = token

	return s.save()
}

func (s *Store) SetSchool(patch SchoolPatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if patch.Name != nil {
		s.data.School.Name = *patch.Name
	}

	if patch.Address != nil {
		s.data.School.Address = *patch.Address
	}

	if patch.LogoPath != nil {
		s.data.School.LogoPath = *patch.LogoPath
	}

	if patch.Email != nil {
		s.data.School.Email = *patch.Email
	}

	if patch.PrimaryPhone != nil {
		s.data.School.PrimaryPhone = *patch.PrimaryPhone
	}

	if patch.SecondaryPhone != nil {
		s.data.School.SecondaryPhone = *patch.SecondaryPhone
	}

	if patch.Category != nil {
		s.data.School.Category = *patch.Category
	}

	if patch.Stream != nil {
		s.data.School.Stream = *patch.Stream
	}

	if patch.Password != nil {
		s.data.School.Password = *patch.Password
	}

	if patch.IsActivated != nil {
		s.data.School.IsActivated = *patch.IsActivated
	}

	return s.save()
}

func (s *Store) SetSettings(patch SettingsPatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if patch.CurrentTerm != nil {
		s.data.Settings.CurrentTerm = *patch.CurrentTerm
	}

	if patch.CurrentAcademicYear != nil {
		s.data.Settings.CurrentAcademicYear = *patch.CurrentAcademicYear
	}

	if patch.TotalAttendance != nil {
		s.data.Settings.TotalAttendance = *patch.TotalAttendance
	}

	if patch.VacationDate != nil {
		s.data.Settings.VacationDate = *patch.VacationDate
	}

	if patch.NextTermBegins != nil {
		s.data.Settings.NextTermBegins = *patch.NextTermBegins
	}

	if patch.Tuition != nil {
		s.data.Settings.Tuition = *patch.Tuition
	}

	if patch.Feeding != nil {
		s.data.Settings.Feeding = *patch.Feeding
	}

	return s.save()
}

func (s *Store) SetAcademicYears(academicYears []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.AcademicYears = academicYears

	return s.save()
}

func (s *Store) AddAcademicYear(year string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.data.AcademicYears {
		if existing == year {
			return nil
		}
	}

	s.data.AcademicYears = append(
		s.data.AcademicYears,
		year,
	)

	return s.save()
}

func (s *Store) RemoveAcademicYear(year string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.data.AcademicYears {
		if existing == year {
			s.data.AcademicYears = append(
				s.data.AcademicYears[:i],
				s.data.AcademicYears[i+1:]...,
			)
			break
		}
	}

	return s.save()
}

func (s *Store) SetTeacherAssignments(assignments []TeacherAssignment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.TeacherAssignments = make([]TeacherAssignment, len(assignments))
	copy(s.data.TeacherAssignments, assignments)

	return s.save()
}

func (s *Store) set(key string, value any) error {
	switch key {

	case "school":
		patch, ok := value.(SchoolPatch)
		if !ok {
			return nil
		}

		return s.SetSchool(patch)

	case "settings":
		patch, ok := value.(SettingsPatch)
		if !ok {
			return nil
		}

		return s.SetSettings(patch)

	case "academicYears":
		academicYears, ok := value.([]string)
		if !ok {
			return nil
		}

		return s.SetAcademicYears(academicYears)

	default:
		return nil
	}
}

// Helpers

func (s *Store) AssignTeacher(assignment TeacherAssignment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.data.TeacherAssignments {
		if existing.ClassName == assignment.ClassName &&
			existing.Subject == assignment.Subject {

			s.data.TeacherAssignments[i] = assignment
			return s.save()
		}
	}

	s.data.TeacherAssignments = append(
		s.data.TeacherAssignments,
		assignment,
	)

	return s.save()
}

func (s *Store) RemoveTeacherAssignment(className, subject string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, assignment := range s.data.TeacherAssignments {
		if assignment.ClassName == className &&
			assignment.Subject == subject {

			s.data.TeacherAssignments = append(
				s.data.TeacherAssignments[:i],
				s.data.TeacherAssignments[i+1:]...,
			)

			return s.save()
		}
	}

	return fmt.Errorf(
		"teacher assignment for class %q and subject %q not found",
		className,
		subject,
	)
}

func String(v string) *string {
	return &v
}

func Int(v int) *int {
	return &v
}

func Bool(v bool) *bool {
	return &v
}

func Float64(v float64) *float64 {
	return &v
}
