package services

import (
	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/store"
	"context"
	"fmt"
	"strings"
)

type OnboardingService struct {
	gatewayFactory *google.GatewayFactory
	store          *store.Store
}

type GoogleResources struct {
	BackendFolderID string `json:"backendFolderId"`

	StudentsFolderID string `json:"studentsFolderId"`
	ResultsFolderID  string `json:"resultsFolderId"`
	SBAFolderID      string `json:"sbaFolderId"`
	MockFolderID     string `json:"mockFolderId"`

	StudentsSpreadsheet string `json:"studentsSpreadsheet"`
	ResultsSpreadsheet  string `json:"resultsSpreadsheet"`

	MasterSBASpreadsheet string `json:"masterSbaSpreadsheet"`

	MasterMockResult string `json:"masterMockResult"`
	MockScoreSheet   string `json:"mockScoreSheet"`

	SBAFiles []domain.SheetFile `json:"sbaFiles"`

	IsRecovering bool `json:"isRecovering"`
}

type OnboardingProgressCallback func(domain.OnboardingProgress)

type SBAResource struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

func NewOnboardingService(
	gatewayFactory *google.GatewayFactory,
	appStore *store.Store,
) *OnboardingService {

	return &OnboardingService{
		gatewayFactory: gatewayFactory,
		store:          appStore,
	}
}

// Methods

func (s *OnboardingService) OnboardSchool(
	// ctx context.Context,
	progress OnboardingProgressCallback,
) (*domain.OnboardingResult, error) {

	if progress == nil {
		progress = func(domain.OnboardingProgress) {}
	}

	progress(domain.OnboardingProgress{
		Step:    "validation",
		Message: "Validating school information...",
		Percent: 5,
	})

	// if err := validateOnboardSchoolInput(input); err != nil {
	// 	return nil, err
	// }

	// if ctx == nil {
	// 	ctx = context.Background()
	// }

	ctx := context.Background()

	// --------------------------------------------------
	// 1. Build school object
	// --------------------------------------------------

	// school := store.School{
	// 	Name:           strings.TrimSpace(input.Name),
	// 	Address:        strings.TrimSpace(input.Address),
	// 	LogoPath:       strings.TrimSpace(input.LogoPath),
	// 	Email:          strings.TrimSpace(input.Email),
	// 	PrimaryPhone:   strings.TrimSpace(input.PrimaryPhone),
	// 	SecondaryPhone: strings.TrimSpace(input.SecondaryPhone),
	// 	Category:       strings.TrimSpace(input.Category),
	// 	Stream:         input.Stream,
	// 	Password:       input.Password,
	// 	IsActivated:    false,
	// }

	progress(domain.OnboardingProgress{
		Step:    "provisioning",
		Message: "Creating Google resources...",
		Percent: 15,
	})

	// --------------------------------------------------
	// 2. Provision Google resources
	// --------------------------------------------------

	resource, err := s.provisionGoogleResources(
		ctx,
		func(p domain.OnboardingProgress) {
			// Keep provisioning progress inside the
			// onboarding progress stream.
			progress(p)
		},
	)

	if err != nil {
		progress(domain.OnboardingProgress{
			Step:    "error",
			Message: "Google resource provisioning failed.",
			Percent: 0,
		})

		return nil, fmt.Errorf(
			"provision Google resources: %w",
			err,
		)
	}

	progress(domain.OnboardingProgress{
		Step:    "persisting",
		Message: "Saving Google resource configuration...",
		Percent: 95,
	})

	// --------------------------------------------------
	// 3. Persist DBFiles
	// --------------------------------------------------

	patch := store.DBFilesPatch{
		BackendFolderID:  store.String(resource.DatabaseFiles.BackendFolderID),
		StudentsFolderID: store.String(resource.DatabaseFiles.StudentsFolderID),
		ResultsFolderID:  store.String(resource.DatabaseFiles.ResultsFolderID),
		SBAFolderID:      store.String(resource.DatabaseFiles.SBAFolderID),
		MockFolderID:     store.String(resource.DatabaseFiles.MockFolderID),

		StudentsSpreadsheet: store.String(resource.DatabaseFiles.StudentsSpreadsheet),
		ResultsSpreadsheet:  store.String(resource.DatabaseFiles.ResultsSpreadsheet),

		MasterSBASpreadsheet: store.String(resource.DatabaseFiles.MasterSBASpreadsheet),
		MasterMockResult:     store.String(resource.DatabaseFiles.MasterMockResult),
		MockScoreSheet:       store.String(resource.DatabaseFiles.MockScoreSheet),

		SheetFiles: &resource.DatabaseFiles.SheetFiles,
	}

	if err := s.store.SetDBFiles(patch); err != nil {
		return nil, fmt.Errorf(
			"save Google resource configuration: %w",
			err,
		)
	}

	progress(domain.OnboardingProgress{
		Step:    "completed",
		Message: "School onboarding completed successfully.",
		Percent: 100,
	})

	return resource, nil
}

func (s *OnboardingService) gateway() (*google.OnboardingGateway, error) {

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf(
			"Google gateway is not initialized",
		)
	}

	rawGateway, err := s.gatewayFactory.Create(
		"onboarding",
	)
	if err != nil {
		return nil, err
	}

	gateway, ok := rawGateway.(*google.OnboardingGateway)
	if !ok {
		return nil, fmt.Errorf(
			"invalid onboarding gateway",
		)
	}

	return gateway, nil
}

func (s *OnboardingService) CreateMasterResultsSheet(name string) (*domain.SheetFile, error) {

	gateway, err := s.gateway()
	if err != nil {
		return nil, err
	}

	result, err := gateway.CreateMasterResultsSheet(
		name,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create master results sheet: %w",
			err,
		)
	}

	if result.ID == "" {
		return nil, fmt.Errorf(
			"Google returned an empty master results spreadsheet ID",
		)
	}

	// if err := s.store.SetDBFiles(
	// 	store.DBFilesPatch{
	// 		ResultsSpreadsheet: store.String(result.ID),
	// 	},
	// ); err != nil {
	// 	return nil, fmt.Errorf(
	// 		"save master results spreadsheet: %w",
	// 		err,
	// 	)
	// }

	return result, nil
}

// Add this later
func (s *OnboardingService) CreateMasterMockResultSheet() (*domain.SheetFile, error) {
	return nil, nil
}

func (s *OnboardingService) CreateMockScoreSheet() (*domain.SheetFile, error) {

	gateway, err := s.gateway()
	if err != nil {
		return nil, err
	}

	result, err := gateway.CreateMockScoreSheet("MOCK_SCORE_SHEET")
	if err != nil {
		return nil, fmt.Errorf(
			"create mock score sheet: %w",
			err,
		)
	}

	if err := gateway.ConfigureMockScoreSheet(
		result.ID,
	); err != nil {
		return nil, fmt.Errorf(
			"configure mock score sheet: %w",
			err,
		)
	}

	return result, nil
}

func (s *OnboardingService) provisionGoogleResources(
	ctx context.Context,
	progress OnboardingProgressCallback,
) (*domain.OnboardingResult, error) {

	if s.gatewayFactory == nil {
		return nil, fmt.Errorf(
			"Google gateway factory is not initialized",
		)
	}

	rawDrive, err := s.gatewayFactory.Create("drive")
	if err != nil {
		return nil, fmt.Errorf(
			"create Drive gateway: %w",
			err,
		)
	}

	driveGateway, ok := rawDrive.(*google.DriveGateway)
	if !ok {
		return nil, fmt.Errorf(
			"invalid Drive gateway",
		)
	}

	rawSheets, err := s.gatewayFactory.Create("sheets")
	if err != nil {
		return nil, fmt.Errorf(
			"create Sheets gateway: %w",
			err,
		)
	}

	sheetsGateway, ok := rawSheets.(*google.SheetsGateway)
	if !ok {
		return nil, fmt.Errorf(
			"invalid Sheets gateway",
		)
	}

	resources := &domain.OnboardingResult{}

	// --------------------------------------------------
	// 1. Backend folder
	// --------------------------------------------------

	backendName := "Assess Backend"

	progress(domain.OnboardingProgress{
		Step:    "provisioning",
		Message: fmt.Sprintf("Provisioning backend folder %q...", backendName),
		Percent: 20,
	})

	backendFolder, err := driveGateway.FindOrCreateFolder(
		backendName,
		"",
	)

	if err != nil {
		return nil, fmt.Errorf(
			"provision backend folder: %w",
			err,
		)
	}

	resources.DatabaseFiles.BackendFolderID = backendFolder.Id
	// resources.IsRecovering = true

	// --------------------------------------------------
	// 2. Results folder
	// --------------------------------------------------

	resultsFolder, err := driveGateway.FindOrCreateFolder(
		"Results",
		resources.DatabaseFiles.BackendFolderID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"provision Results folder: %w",
			err,
		)
	}

	resources.DatabaseFiles.ResultsFolderID = resultsFolder.Id

	// --------------------------------------------------
	// 3. Students folder
	// --------------------------------------------------

	studentsFolder, err := driveGateway.FindOrCreateFolder(
		"Students",
		resources.DatabaseFiles.BackendFolderID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"provision Students folder: %w",
			err,
		)
	}

	resources.DatabaseFiles.StudentsFolderID = studentsFolder.Id

	// --------------------------------------------------
	// 4. SBA folder
	// --------------------------------------------------

	sbaFolder, err := driveGateway.FindOrCreateFolder(
		"SBAs",
		resources.DatabaseFiles.BackendFolderID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"provision SBAs folder: %w",
			err,
		)
	}

	resources.DatabaseFiles.SBAFolderID = sbaFolder.Id

	// --------------------------------------------------
	// 5. Mock folder
	// --------------------------------------------------

	mockFolder, err := driveGateway.FindOrCreateFolder(
		"Mock",
		resources.DatabaseFiles.BackendFolderID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"provision Mock folder: %w",
			err,
		)
	}

	resources.DatabaseFiles.MockFolderID = mockFolder.Id

	// --------------------------------------------------
	// 6. Students spreadsheet
	// --------------------------------------------------
	progress(domain.OnboardingProgress{
		Step:    "provisioning",
		Message: "Provisioning Students spreadsheet...",
		Percent: 40,
	})

	studentsSheet, err := driveGateway.FindFile(
		"Students",
		resources.DatabaseFiles.StudentsFolderID,
		"application/vnd.google-apps.spreadsheet",
	)

	if err != nil {
		return nil, fmt.Errorf(
			"find Students spreadsheet: %w",
			err,
		)
	}

	if studentsSheet == nil {

		spreadsheet, err :=
			sheetsGateway.CreateSpreadsheet("Students", []string{
				"Students",
			}) // or CreateEmptySpreadsheet to create file  without tab

		if err != nil {
			return nil, fmt.Errorf(
				"create Students spreadsheet: %w",
				err,
			)
		}

		resources.DatabaseFiles.StudentsSpreadsheet = spreadsheet.SpreadsheetId

		if err := driveGateway.MoveFile(
			spreadsheet.SpreadsheetId,
			resources.DatabaseFiles.StudentsFolderID,
		); err != nil {
			return nil, err
		}

		if err := s.initializeStudentsSheet(sheetsGateway, spreadsheet.SpreadsheetId); err != nil {
			return nil, err
		}

	} else {
		resources.DatabaseFiles.StudentsSpreadsheet = studentsSheet.Id
	}

	// --------------------------------------------------
	// 7. Master Results
	// --------------------------------------------------

	masterResults, err := driveGateway.FindFile(
		"MASTER_RESULTS_TEMPLATE",
		resources.DatabaseFiles.ResultsFolderID,
		"application/vnd.google-apps.spreadsheet",
	)

	if err != nil {
		return nil, fmt.Errorf(
			"find master results spreadsheet: %w",
			err,
		)
	}

	if masterResults == nil {

		spreadsheet, err := sheetsGateway.CreateEmptySpreadsheet(
			"MASTER_RESULTS_TEMPLATE",
		)

		if err != nil {
			return nil, fmt.Errorf("create master results: %w", err)
		}

		resources.DatabaseFiles.ResultsSpreadsheet = spreadsheet.SpreadsheetId

		if err := driveGateway.MoveFile(
			spreadsheet.SpreadsheetId,
			resources.DatabaseFiles.ResultsFolderID,
		); err != nil {
			return nil, err
		}

	} else {
		resources.DatabaseFiles.ResultsSpreadsheet = masterResults.Id
	}

	// --------------------------------------------------
	// 8. MASTER_SBA
	// --------------------------------------------------

	masterSBA, err := driveGateway.FindFile(
		"MASTER_SBA",
		resources.DatabaseFiles.ResultsFolderID,
		"application/vnd.google-apps.spreadsheet",
	)

	if err != nil {
		return nil, fmt.Errorf("find MASTER_SBA: %w", err)
	}

	if masterSBA == nil {

		spreadsheet, err :=
			sheetsGateway.CreateEmptySpreadsheet("MASTER_SBA")

		if err != nil {
			return nil, fmt.Errorf(
				"create MASTER_SBA: %w",
				err,
			)
		}

		resources.DatabaseFiles.MasterSBASpreadsheet = spreadsheet.SpreadsheetId

		if err := driveGateway.MoveFile(spreadsheet.SpreadsheetId, resources.DatabaseFiles.ResultsFolderID); err != nil {
			return nil, err
		}

	} else {
		resources.DatabaseFiles.MasterSBASpreadsheet = masterSBA.Id
	}

	// --------------------------------------------------
	// 9. MASTER_MOCK_RESULT
	// --------------------------------------------------

	masterMock, err := driveGateway.FindFile(
		"MASTER_MOCK_RESULT",
		resources.DatabaseFiles.MockFolderID,
		"application/vnd.google-apps.spreadsheet",
	)

	if err != nil {
		return nil, fmt.Errorf("find MASTER_MOCK_RESULT: %w", err)
	}

	if masterMock == nil {

		spreadsheet, err :=
			sheetsGateway.CreateEmptySpreadsheet("MASTER_MOCK_RESULT")

		if err != nil {
			return nil, fmt.Errorf("create MASTER_MOCK_RESULT: %w", err)
		}

		resources.DatabaseFiles.MasterMockResult = spreadsheet.SpreadsheetId

		if err := driveGateway.MoveFile(spreadsheet.SpreadsheetId, resources.DatabaseFiles.MockFolderID); err != nil {
			return nil, err
		}

	} else {
		resources.DatabaseFiles.MasterMockResult = masterMock.Id
	}

	// --------------------------------------------------
	// 10. Mock score sheet
	// --------------------------------------------------

	mockSheet, err := driveGateway.FindFile(
		"Mock_score_sheet",
		resources.DatabaseFiles.MockFolderID,
		"application/vnd.google-apps.spreadsheet",
	)

	if err != nil {
		return nil, fmt.Errorf("find Mock_score_sheet: %w", err)
	}

	if mockSheet != nil {
		resources.DatabaseFiles.MockScoreSheet = mockSheet.Id
	} else {

		mockSheet, err := sheetsGateway.CreateMockSheet(
			"Mock_score_sheet",
			resources.DatabaseFiles.StudentsSpreadsheet,
		)

		if err != nil {
			return nil, fmt.Errorf("create Mock_score_sheet: %w", err)
		}

		resources.DatabaseFiles.MockScoreSheet = mockSheet.SpreadsheetId

		if err := driveGateway.MoveFile(
			mockSheet.SpreadsheetId,
			resources.DatabaseFiles.MockFolderID,
		); err != nil {
			return nil, err
		}
	}

	// --------------------------------------------------
	// 11. SBA class spreadsheets
	// --------------------------------------------------

	sbaFiles, err := s.provisionSBASheets(
		driveGateway,
		sheetsGateway,
		resources.DatabaseFiles.SBAFolderID,
		resources.DatabaseFiles.StudentsSpreadsheet,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"provision SBA spreadsheets: %w",
			err,
		)
	}

	resources.DatabaseFiles.SheetFiles = sbaFiles

	return resources, nil
}

func (s *OnboardingService) initializeStudentsSheet(sheetsGateway *google.SheetsGateway, spreadsheetID string) error {

	if spreadsheetID == "" {
		return fmt.Errorf(
			"students spreadsheet ID is empty",
		)
	}

	sheetNames, err := sheetsGateway.GetSheetNames(
		spreadsheetID,
	)

	if err != nil {
		return err
	}

	if len(sheetNames) == 0 {
		return fmt.Errorf(
			"Students spreadsheet contains no sheets",
		)
	}

	// The default sheet is normally Sheet1.
	// Rename it to Students.
	if sheetNames[0] != "Students" {
		if err := sheetsGateway.RenameSheet(
			spreadsheetID,
			sheetNames[0],
			"Students",
		); err != nil {
			return fmt.Errorf(
				"rename Students sheet: %w",
				err,
			)
		}
	}

	headers := [][]interface{}{
		{
			"Student_ID",
			"Full_Name",
			"Class",
			"Gender",
			"Created_At",
			"Updated_At",
		},
	}

	if err := sheetsGateway.WriteRange(
		spreadsheetID,
		"Students!A1:F1",
		headers,
	); err != nil {
		return fmt.Errorf(
			"initialize Students headers: %w",
			err,
		)
	}

	return nil
}

func (s *OnboardingService) provisionSBASheets(
	driveGateway *google.DriveGateway,
	sheetsGateway *google.SheetsGateway,
	sbaFolderID string,
	studentsSpreadsheetID string,
) ([]domain.SheetFile, error) {

	// preSchoolSubjects := []string{
	// 	"Numeracy",
	// 	"Language & Literacy",
	// 	"Creative Arts",
	// 	"Bible Knowledge",
	// }

	primarySubjects := []string{
		"Mathematics",
		"Science",
		"English",
		"History",
		"Computing",
		"Creative Arts",
		"RME",
		"Ghanaian Language",
		"French",
	}

	jhsSubjects := []string{
		"Mathematics",
		"Science",
		"English",
		"Social Studies",
		"Computing",
		"Creative Arts",
		"Career Technology",
		"Ghanaian Language",
		"RME",
		"French",
	}

	classes := []string{
		// "Nursery 2",
		// "KG 1",
		// "KG 2",
		"Basic 1",
		"Basic 2",
		"Basic 3",
		"Basic 4",
		"Basic 5",
		"Basic 6",
		"Basic 7",
		"Basic 8",
	}

	var subjects []string
	sbaType := "preschool"

	resources := make([]domain.SheetFile, 0, len(classes))

	for _, className := range classes {

		existing, err := driveGateway.FindFile(
			className,
			sbaFolderID,
			"application/vnd.google-apps.spreadsheet",
		)

		if err != nil {
			return nil, fmt.Errorf(
				"find SBA %q: %w",
				className,
				err,
			)
		}

		if existing != nil {
			resources = append(
				resources,
				domain.SheetFile{
					Name: existing.Name,
					ID:   existing.Id,
				},
			)

			continue
		}

		switch className {
		// case "Nursery 2", "KG 1", "KG 2":
		// 	subjects = preSchoolSubjects
		// 	sbaType = "preschool"

		case "Basic 7", "Basic 8":
			subjects = jhsSubjects
			sbaType = "jhs"

		default:
			subjects = primarySubjects
		}

		spreadsheet, err := sheetsGateway.CreateSBASheet(
			className,
			subjects,
			studentsSpreadsheetID,
			sbaType,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"create SBA %q: %w",
				className,
				err,
			)
		}

		if err := driveGateway.MoveFile(
			spreadsheet.SpreadsheetId,
			sbaFolderID,
		); err != nil {
			return nil, fmt.Errorf(
				"move SBA %q: %w",
				className,
				err,
			)
		}

		resources = append(
			resources,
			domain.SheetFile{
				Name: className,
				ID:   spreadsheet.SpreadsheetId,
			},
		)
	}

	return resources, nil
}

func validateOnboardSchoolInput(input domain.SchoolOnboardingInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("school name is required")
	}

	if strings.TrimSpace(input.Email) == "" {
		return fmt.Errorf("school email is required")
	}

	if strings.TrimSpace(input.PrimaryPhone) == "" {
		return fmt.Errorf("primary phone is required")
	}

	if input.Stream < 0 {
		return fmt.Errorf("stream cannot be negative")
	}

	return nil
}
