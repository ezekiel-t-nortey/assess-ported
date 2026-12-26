package google

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"assess/internal/store"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type SheetsGateway struct {
	ctx   context.Context
	store *store.Store
	svc   *sheets.Service
}

var mockSubjects = []string{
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

var mockRemarksHeaders = []string{
	"Student Id",
	"Full Name",
	"Conduct",
	"Interest",
	"Attendance",
	"Promotion",
	"Remarks",
}

var mockSubjectHeaders = []string{
	"Student Id",
	"Full Name",
	"Score",
	"Grade",
	"Position",
	"Remarks",
}

func NewSheetsGateway(ctx context.Context, client *http.Client, appStore *store.Store) (*SheetsGateway, error) {

	if client == nil {
		return nil, fmt.Errorf(
			"Google authentication client is nil",
		)
	}

	svc, err := sheets.NewService(
		ctx,
		option.WithHTTPClient(client),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create Google Sheets service: %w",
			err,
		)
	}

	return &SheetsGateway{
		ctx:   ctx,
		store: appStore,
		svc:   svc,
	}, nil
}

func (g *SheetsGateway) ReadRange(spreadsheetID string, rangeName string) ([][]interface{}, error) {

	resp, err := g.svc.Spreadsheets.Values.
		Get(spreadsheetID, rangeName).
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"read range %s: %w",
			rangeName,
			err,
		)
	}

	return resp.Values, nil
}

func (g *SheetsGateway) WriteRange(spreadsheetID string, rangeName string, values [][]interface{}) error {

	vr := &sheets.ValueRange{
		Values: values,
	}

	_, err := g.svc.Spreadsheets.Values.
		Update(spreadsheetID, rangeName, vr).
		ValueInputOption("USER_ENTERED").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"write range %s: %w",
			rangeName,
			err,
		)
	}

	return nil
}

func (g *SheetsGateway) GetSheetNames(spreadsheetID string) ([]string, error) {

	resp, err := g.svc.Spreadsheets.
		Get(spreadsheetID).
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"get spreadsheet: %w",
			err,
		)
	}

	names := make([]string, 0)

	for _, sheet := range resp.Sheets {
		if sheet.Properties != nil {
			names = append(
				names,
				sheet.Properties.Title,
			)
		}
	}

	return names, nil
}

func (g *SheetsGateway) CreateSpreadsheet(title string, sheetNames []string) (*sheets.Spreadsheet, error) {

	if title == "" {
		return nil, fmt.Errorf(
			"spreadsheet title is required",
		)
	}

	spreadsheet := &sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{
			Title: title,
		},
	}

	for _, name := range sheetNames {

		if name == "" {
			continue
		}

		spreadsheet.Sheets = append(
			spreadsheet.Sheets,
			&sheets.Sheet{
				Properties: &sheets.SheetProperties{
					Title: name,
				},
			},
		)
	}

	result, err := g.svc.Spreadsheets.Create(
		spreadsheet,
	).Context(g.ctx).Do()

	if err != nil {
		return nil, fmt.Errorf(
			"create spreadsheet %q: %w",
			title,
			err,
		)
	}

	return result, nil
}

func (g *SheetsGateway) CreateEmptySpreadsheet(title string) (*sheets.Spreadsheet, error) {

	var spreadsheet *sheets.Spreadsheet

	err := withGoogleRetry(
		g.ctx,
		fmt.Sprintf(`create spreadsheet "%s"`, title),
		func() error {

			var err error

			spreadsheet, err = g.svc.Spreadsheets.Create(
				&sheets.Spreadsheet{
					Properties: &sheets.SpreadsheetProperties{
						Title: title,
					},
				},
			).Context(g.ctx).Do()

			return err
		},
	)

	if err != nil {
		return nil, err
	}

	return spreadsheet, nil
}

func (g *SheetsGateway) WriteHeaders(spreadsheetID string, sheetName string, headers []string) error {

	if spreadsheetID == "" {
		return fmt.Errorf(
			"spreadsheet ID is required",
		)
	}

	if sheetName == "" {
		return fmt.Errorf(
			"sheet name is required",
		)
	}

	values := [][]interface{}{
		make([]interface{}, len(headers)),
	}

	for i, header := range headers {
		values[0][i] = header
	}

	return g.WriteRange(
		spreadsheetID,
		sheetName+"!A1",
		values,
	)
}

func (g *SheetsGateway) RenameSheet(spreadsheetID string, oldName string, newName string) error {

	spreadsheet, err := g.svc.Spreadsheets.Get(
		spreadsheetID,
	).
		Fields("sheets.properties").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"get spreadsheet sheets: %w",
			err,
		)
	}

	var sheetID int64

	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties == nil {
			continue
		}

		if sheet.Properties.Title == oldName {
			sheetID = sheet.Properties.SheetId
			break
		}
	}

	if sheetID == 0 {
		return fmt.Errorf(
			"sheet %q not found",
			oldName,
		)
	}

	_, err = g.svc.Spreadsheets.BatchUpdate(
		spreadsheetID,
		&sheets.BatchUpdateSpreadsheetRequest{
			Requests: []*sheets.Request{
				{
					UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{
						Properties: &sheets.SheetProperties{
							SheetId: sheetID,
							Title:   newName,
						},
						Fields: "title",
					},
				},
			},
		},
	).
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"rename sheet %q to %q: %w",
			oldName,
			newName,
			err,
		)
	}

	return nil
}

func (g *SheetsGateway) CreateSBASheet(name string, subjects []string, studentSheetID string, sbaType string,
) (*sheets.Spreadsheet, error) {

	if name == "" {
		return nil, fmt.Errorf("SBA name is required")
	}

	if studentSheetID == "" {
		return nil, fmt.Errorf("student spreadsheet ID is required")
	}

	if len(subjects) == 0 {
		return nil, fmt.Errorf("SBA subjects are required")
	}

	// --------------------------------------------------
	// Headers - same as original JS
	// --------------------------------------------------

	studentsPageHeaders := []string{
		"Student Id",
		"Full Name",
		"Gender",
		"Class",
	}

	subjectPageHeaders := []string{
		"Student Id",
		"Full Name",
		"Gender",
		"Test1",
		"Group work",
		"Test2",
		"Project",
		"Sub Total",
		"(A)  50%",
		"Exams",
		"(B)  50%",
		"Total (A+B)",
		"Grade",
		"Position",
		"Remarks",
	}

	summaryPageHeaders := []string{
		"Student Id",
		"Full Name",
	}

	summaryPageHeaders = append(summaryPageHeaders, subjects...)
	summaryPageHeaders = append(
		summaryPageHeaders,
		"Total",
		"Average",
		"Raw Score",
		"Aggregate",
		"Position",
	)

	remarksPageHeaders := []string{
		"Student Id",
		"Full Name",
		"Conduct",
		"Interest",
		"Attendance",
		"Promotion",
		"Remarks",
	}

	// --------------------------------------------------
	// Build sheets
	// --------------------------------------------------

	studentSheet := buildSBAStudentsSheet(
		studentSheetID,
		name,
		studentsPageHeaders,
	)

	subjectSheets := make([]*sheets.Sheet, 0, len(subjects))

	for _, subject := range subjects {
		if subject == "" {
			continue
		}

		subjectSheets = append(
			subjectSheets,
			buildSBASubjectSheet(
				subject,
				subjectPageHeaders,
			),
		)
	}

	summaryFormulas := buildSBASummaryFormulas(
		subjects,
		sbaType,
	)

	summarySheet := buildSBASummarySheet(
		summaryPageHeaders,
		summaryFormulas,
	)

	remarksSheet := buildSBARemarksSheet(
		remarksPageHeaders,
	)

	// --------------------------------------------------
	// Create complete spreadsheet
	// --------------------------------------------------

	spreadsheet := &sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{
			Title: fmt.Sprintf("%s_SBA", name),
		},
		Sheets: append(
			[]*sheets.Sheet{
				studentSheet,
			},
			append(
				subjectSheets,
				summarySheet,
				remarksSheet,
			)...,
		),
	}

	var result *sheets.Spreadsheet

	err := withGoogleRetry(
		g.ctx,
		fmt.Sprintf(`create SBA spreadsheet "%s"`, name),
		func() error {
			var err error

			result, err = g.svc.Spreadsheets.Create(
				spreadsheet,
			).
				Context(g.ctx).
				Do()

			return err
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"create SBA spreadsheet %q: %w",
			name,
			err,
		)
	}

	if result == nil || result.SpreadsheetId == "" {
		return nil, fmt.Errorf(
			"Google returned an empty SBA spreadsheet ID for %q",
			name,
		)
	}

	// --------------------------------------------------
	// Map sheet names -> sheet IDs
	// --------------------------------------------------

	sheetMap := make(map[string]int64)

	for _, sheet := range result.Sheets {
		if sheet == nil || sheet.Properties == nil {
			continue
		}

		sheetMap[sheet.Properties.Title] =
			sheet.Properties.SheetId
	}

	// --------------------------------------------------
	// Build batch update requests
	// --------------------------------------------------

	requests := make([]*sheets.Request, 0)

	// Students
	addSBAStudentRequests(
		&requests,
		sheetMap["Students"],
	)

	// Subjects
	for _, subject := range subjects {
		sheetID, ok := sheetMap[subject]
		if !ok {
			return nil, fmt.Errorf(
				"created SBA subject sheet %q was not returned by Google",
				subject,
			)
		}

		addSBASubjectRequests(
			&requests,
			sheetID,
			len(subjectPageHeaders),
		)
	}

	// Summary
	addSBASummaryRequests(
		&requests,
		sheetMap["Summary"],
		len(summaryPageHeaders),
		3+len(subjects)+2,
	)

	// Remarks
	addSBARemarksRequests(
		&requests,
		sheetMap["Remarks"],
		len(remarksPageHeaders),
	)

	// --------------------------------------------------
	// Apply formatting / validation / protection
	// --------------------------------------------------

	if len(requests) > 0 {
		_, err = g.svc.Spreadsheets.BatchUpdate(
			result.SpreadsheetId,
			&sheets.BatchUpdateSpreadsheetRequest{
				Requests: requests,
			},
		).
			Context(g.ctx).
			Do()

		if err != nil {
			return nil, fmt.Errorf(
				"configure SBA spreadsheet %q: %w",
				name,
				err,
			)
		}
	}

	return result, nil
}

//
// ============================================================
// CREATE MOCK SHEET
// ============================================================
//

func (g *SheetsGateway) CreateMockSheet(name string, studentSheetID string) (*sheets.Spreadsheet, error) {

	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("mock spreadsheet name is required")
	}

	if strings.TrimSpace(studentSheetID) == "" {
		return nil, fmt.Errorf("student spreadsheet ID is required")
	}

	//
	// Build all tabs before creating the spreadsheet.
	//

	tabs := make([]*sheets.Sheet, 0, len(mockSubjects)+3)

	// Students
	tabs = append(tabs, buildMockStudentsSheet(studentSheetID))

	// Subjects
	for _, subject := range mockSubjects {
		tabs = append(tabs, buildMockSubjectSheet(subject))
	}

	// Summary
	tabs = append(tabs, buildMockSummarySheet(mockSubjects))

	// Remarks
	// tabs = append(tabs, buildMockRemarksSheet(mockRemarksHeaders))

	//
	// Create spreadsheet.
	//

	var spreadsheet *sheets.Spreadsheet

	err := withGoogleRetry(
		g.ctx,
		fmt.Sprintf(`create mock spreadsheet "%s"`, name),
		func() error {

			var err error

			spreadsheet, err = g.svc.Spreadsheets.Create(
				&sheets.Spreadsheet{
					Properties: &sheets.SpreadsheetProperties{
						Title: name,
					},
					Sheets: tabs,
				},
			).
				Context(g.ctx).
				Do()

			return err
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"create mock spreadsheet %q: %w",
			name,
			err,
		)
	}

	if spreadsheet == nil {
		return nil, fmt.Errorf(
			"create mock spreadsheet %q returned nil spreadsheet",
			name,
		)
	}

	//
	// Apply formatting and validation.
	//

	requests := make([]*sheets.Request, 0, 100)

	for _, sheet := range spreadsheet.Sheets {

		if sheet == nil || sheet.Properties == nil {
			continue
		}

		sheetID := sheet.Properties.SheetId
		title := sheet.Properties.Title

		switch title {

		case "Students":
			addMockStudentsRequests(
				&requests,
				sheetID,
			)

		case "Summary":
			addMockSummaryRequests(
				&requests,
				sheetID,
				int64(len(mockSubjects)),
			)

		// case "Remarks":
		// 	addMockRemarksRequests(
		// 		&requests,
		// 		sheetID,
		// 	)

		default:
			if containsMockSubject(title) {
				addMockSubjectRequests(
					&requests,
					sheetID,
				)
			}
		}
	}

	//
	// Execute formatting in one batch.
	//

	if len(requests) > 0 {

		_, err = g.svc.Spreadsheets.BatchUpdate(
			spreadsheet.SpreadsheetId,
			&sheets.BatchUpdateSpreadsheetRequest{
				Requests: requests,
			},
		).
			Context(g.ctx).
			Do()

		if err != nil {
			return nil, fmt.Errorf(
				"format mock spreadsheet %q: %w",
				name,
				err,
			)
		}
	}

	return spreadsheet, nil
}

//
// ============================================================
// STUDENTS SHEET
// ============================================================
//
