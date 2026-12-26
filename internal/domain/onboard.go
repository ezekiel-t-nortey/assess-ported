package domain

type OnboardingProgress struct {
	Step    string `json:"step"`
	Percent int    `json:"percent"`
	Message string `json:"message"`
}

type OnboardingRequest struct {
	SchoolName     string `json:"schoolName"`
	NumberOfStream int    `json:"numberOfStream"`
}

type OnboardingResult struct {
	DatabaseFiles DBFiles `json:"databaseFiles"`
	IsRecovering  bool    `json:"isRecovering"`
}

type DBFiles struct {
	BackendFolderID  string `json:"backendFolderId"`
	StudentsFolderID string `json:"studentsFolderId"`
	ResultsFolderID  string `json:"resultsFolderId"`
	SBAFolderID      string `json:"sbaFolderId"`
	MockFolderID     string `json:"mockFolderId"`

	StudentsSpreadsheet string `json:"studentsSpreadsheet"`
	ResultsSpreadsheet  string `json:"resultsSpreadSheet"`

	MasterSBASpreadsheet string      `json:"masterSbaSpreadsheet"`
	MasterMockResult     string      `json:"masterMockResult"`
	MockScoreSheet       string      `json:"mockScoreSheet"`
	SheetFiles           []SheetFile `json:"sheetFiles"`
}

type SheetFile struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

type BackendFiles struct {
	BackendFolderID  string
	ResultsFolderID  string
	StudentsFolderID string
	SBAFolderID      string
	MockFolderID     string

	MasterResultsSheetID string
	MasterSBASheetID     string

	StudentsSpreadsheetID string

	MasterMockResultSheetID string
	MockScoreSheetID        string

	SBAFiles []SheetFile
}

type OnboardingInput struct {
	School       SchoolOnboardingInput `json:"school"`
	Settings     SettingsInput         `json:"settings"`
	AcademicYear string                `json:"academicYear"`
}

type SchoolOnboardingInput struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	LogoPath       string `json:"logoPath"`
	Email          string `json:"email"`
	PrimaryPhone   string `json:"primaryPhone"`
	SecondaryPhone string `json:"secondaryPhone"`
	Category       string `json:"category"`
	Stream         int    `json:"stream"`
	Password       string `json:"password"`
}

type SettingsInput struct {
	CurrentTerm     string  `json:"currentTerm"`
	TotalAttendance int     `json:"totalAttendance"`
	VacationDate    string  `json:"vacationDate"`
	NextTermBegins  string  `json:"nextTermBegins"`
	Tuition         float64 `json:"tuition"`
	Feeding         float64 `json:"feeding"`
}

type OnboardingStatus struct {
	Complete        bool   `json:"complete"`
	SchoolName      string `json:"schoolName"`
	AcademicYear    string `json:"academicYear"`
	CurrentTerm     string `json:"currentTerm"`
	IsActivated     bool   `json:"isActivated"`
	GoogleConnected bool   `json:"googleConnected"`
}
