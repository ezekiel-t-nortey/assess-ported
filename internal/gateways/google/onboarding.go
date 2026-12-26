package google

import (
	"context"
	"fmt"
	"net/http"

	"assess/internal/domain"
	"assess/internal/store"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type OnboardingGateway struct {
	ctx   context.Context
	store *store.Store

	drive  *drive.Service
	sheets *sheets.Service
}

func NewOnboardingGateway(
	ctx context.Context,
	client *http.Client,
	appStore *store.Store,
) (*OnboardingGateway, error) {

	if client == nil {
		return nil, fmt.Errorf("Google authentication client is nil")
	}

	driveService, err := drive.NewService(
		ctx,
		option.WithHTTPClient(client),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create Google Drive service: %w",
			err,
		)
	}

	sheetsService, err := sheets.NewService(
		ctx,
		option.WithHTTPClient(client),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create Google Sheets service: %w",
			err,
		)
	}

	return &OnboardingGateway{
		ctx:    ctx,
		store:  appStore,
		drive:  driveService,
		sheets: sheetsService,
	}, nil
}

func (g *OnboardingGateway) CreateMasterResultsSheet(name string) (*domain.SheetFile, error) {

	if name == "" {
		return nil, fmt.Errorf(
			"master results spreadsheet name is empty",
		)
	}

	file := &drive.File{
		Name:     name,
		MimeType: "application/vnd.google-apps.spreadsheet",
	}

	created, err := g.drive.Files.Create(file).
		Fields("id,name,webViewLink").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"create master results spreadsheet: %w",
			err,
		)
	}

	return &domain.SheetFile{
		ID:   created.Id,
		Name: created.Name,
	}, nil
}

func (g *OnboardingGateway) CreateMockScoreSheet(name string) (*domain.SheetFile, error) {

	if name == "" {
		return nil, fmt.Errorf(
			"mock score spreadsheet name is empty",
		)
	}

	file := &drive.File{
		Name:     name,
		MimeType: "application/vnd.google-apps.spreadsheet",
	}

	created, err := g.drive.Files.Create(file).
		Fields("id,name,webViewLink").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"create mock score spreadsheet: %w",
			err,
		)
	}

	return &domain.SheetFile{
		ID:   created.Id,
		Name: created.Name,
	}, nil
}

func (g *OnboardingGateway) CreateSheets(spreadsheetID string, sheetNames []string) error {

	if spreadsheetID == "" {
		return fmt.Errorf("spreadsheet ID is empty")
	}

	if len(sheetNames) == 0 {
		return nil
	}

	requests := make([]*sheets.Request, 0, len(sheetNames))

	for _, name := range sheetNames {
		if name == "" {
			continue
		}

		requests = append(
			requests,
			&sheets.Request{
				AddSheet: &sheets.AddSheetRequest{
					Properties: &sheets.SheetProperties{
						Title: name,
					},
				},
			},
		)
	}

	if len(requests) == 0 {
		return nil
	}

	_, err := g.sheets.Spreadsheets.BatchUpdate(
		spreadsheetID,
		&sheets.BatchUpdateSpreadsheetRequest{
			Requests: requests,
		},
	).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"create spreadsheet sheets: %w",
			err,
		)
	}

	return nil
}
func (g *OnboardingGateway) ConfigureMockScoreSheet(spreadsheetID string) error {

	if spreadsheetID == "" {
		return fmt.Errorf("spreadsheet ID is empty")
	}

	sheetNames := []string{
		"Students",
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

	return g.CreateSheets(
		spreadsheetID,
		sheetNames,
	)
}
