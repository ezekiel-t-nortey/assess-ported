// package google

// import (
// 	"context"
// 	"fmt"
// 	"net/http"

// 	"assess/internal/domain"
// 	"assess/internal/store"

// 	"google.golang.org/api/option"
// 	"google.golang.org/api/sheets/v4"
// )

// type StudentGateway struct {
// 	ctx   context.Context
// 	store *store.Store
// 	svc   *sheets.Service
// }

// func NewStudentGateway(
// 	ctx context.Context,
// 	client *http.Client,
// 	appStore *store.Store,
// ) (*StudentGateway, error) {

// 	svc, err := sheets.NewService(
// 		ctx,
// 		option.WithHTTPClient(client),
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf(
// 			"create Google Sheets service: %w",
// 			err,
// 		)
// 	}

// 	return &StudentGateway{
// 		ctx:   ctx,
// 		store: appStore,
// 		svc:   svc,
// 	}, nil
// }

// func (g *StudentGateway) ReadStudents() ([]domain.Student, error) {

// 	spreadsheetID := NewSheetRegistry(g.store).Student()

// 	if spreadsheetID == "" {
// 		return nil, fmt.Errorf("students spreadsheet is not configured")
// 	}

// 	resp, err := g.svc.Spreadsheets.Values.Get(
// 		spreadsheetID,
// 		"Students!A2:F",
// 	).Do()

// 	if err != nil {
// 		return nil, fmt.Errorf(
// 			"read students sheet: %w",
// 			err,
// 		)
// 	}

// 	students := make([]domain.Student, 0)

// 	for _, row := range resp.Values {

// 		if len(row) == 0 {
// 			continue
// 		}

// 		student := domain.Student{}

// 		if len(row) > 0 {
// 			student.StudentID = fmt.Sprint(row[0])
// 		}

// 		if len(row) > 1 {
// 			student.FullName = fmt.Sprint(row[1])
// 		}

// 		if len(row) > 2 {
// 			student.Class = fmt.Sprint(row[2])
// 		}

// 		if len(row) > 3 {
// 			student.Gender = fmt.Sprint(row[3])
// 		}

// 		students = append(students, student)
// 	}

// 	return students, nil
// }

package google

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"assess/internal/domain"
	"assess/internal/store"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type StudentGateway struct {
	ctx   context.Context
	store *store.Store
	svc   *sheets.Service
}

func NewStudentGateway(
	ctx context.Context,
	client *http.Client,
	appStore *store.Store,
) (*StudentGateway, error) {

	if client == nil {
		return nil, fmt.Errorf("Google authentication client is nil")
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

	return &StudentGateway{
		ctx:   ctx,
		store: appStore,
		svc:   svc,
	}, nil
}

func (g *StudentGateway) spreadsheetID() (string, error) {
	id := NewSheetRegistry(g.store).Student()

	if id == "" {
		return "", fmt.Errorf(
			"students spreadsheet is not configured",
		)
	}

	return id, nil
}

func (g *StudentGateway) ReadStudents() ([]domain.Student, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return nil, err
	}

	resp, err := g.svc.Spreadsheets.Values.
		Get(spreadsheetID, "Students!A2:F").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"read students sheet: %w",
			err,
		)
	}

	students := make([]domain.Student, 0, len(resp.Values))

	for _, row := range resp.Values {

		if len(row) == 0 {
			continue
		}

		student := domain.Student{}

		if len(row) > 0 {
			student.StudentID = fmt.Sprint(row[0])
		}

		if len(row) > 1 {
			student.FullName = fmt.Sprint(row[1])
		}

		if len(row) > 2 {
			student.Class = fmt.Sprint(row[2])
		}

		if len(row) > 3 {
			student.Gender = fmt.Sprint(row[3])
		}

		if len(row) > 4 {
			student.CreatedAt = intValue(row[4])
		}

		if len(row) > 5 {
			student.UpdatedAt = intValue(row[5])
		}

		if student.StudentID == "" {
			continue
		}

		students = append(students, student)
	}

	return students, nil
}

func (g *StudentGateway) AppendStudent(student domain.Student) error {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	values := [][]any{
		{
			student.StudentID,
			student.FullName,
			student.Class,
			student.Gender,
			student.CreatedAt,
			student.UpdatedAt,
		},
	}

	_, err = g.svc.Spreadsheets.Values.Append(
		spreadsheetID,
		"Students!A:F",
		&sheets.ValueRange{
			Values: values,
		},
	).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"append student %s to Google Sheets: %w",
			student.StudentID,
			err,
		)
	}

	return nil
}

func (g *StudentGateway) AppendStudents(students []domain.Student) error {
	if len(students) == 0 {
		return nil
	}

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	// Prepare all student rows for a single API request.
	values := make([][]any, 0, len(students))

	for _, student := range students {
		if student.StudentID == "" {
			return fmt.Errorf("cannot append student with empty ID")
		}

		values = append(values, []any{
			student.StudentID,
			student.FullName,
			student.Class,
			student.Gender,
			student.CreatedAt,
			student.UpdatedAt,
		})
	}

	// Append all students in one Google Sheets API request.
	_, err = g.svc.Spreadsheets.Values.Append(
		spreadsheetID,
		"Students!A:F",
		&sheets.ValueRange{
			Values: values,
		},
	).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"append %d students to Google Sheets: %w",
			len(students),
			err,
		)
	}

	return nil
}

func (g *StudentGateway) UpdateStudent(student domain.Student) error {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	resp, err := g.svc.Spreadsheets.Values.
		Get(spreadsheetID, "Students!A2:F").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"find student in Google Sheets: %w",
			err,
		)
	}

	for i, row := range resp.Values {

		if len(row) == 0 {
			continue
		}

		id := fmt.Sprint(row[0])

		if id != student.StudentID {
			continue
		}

		// A2 is row 2, therefore i+2.
		rowNumber := i + 2

		rangeName := fmt.Sprintf(
			"Students!A%d:F%d",
			rowNumber,
			rowNumber,
		)

		values := [][]any{
			{
				student.StudentID,
				student.FullName,
				student.Class,
				student.Gender,
				student.CreatedAt,
				student.UpdatedAt,
			},
		}

		_, err = g.svc.Spreadsheets.Values.
			Update(
				spreadsheetID,
				rangeName,
				&sheets.ValueRange{
					Values: values,
				},
			).
			ValueInputOption("USER_ENTERED").
			Context(g.ctx).
			Do()

		if err != nil {
			return fmt.Errorf(
				"update student %s in Google Sheets: %w",
				student.StudentID,
				err,
			)
		}

		return nil
	}

	return fmt.Errorf(
		"student %s not found in Google Sheets",
		student.StudentID,
	)
}

func (g *StudentGateway) DeleteStudent(studentID string) error {

	if studentID == "" {
		return fmt.Errorf("student ID is empty")
	}

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	resp, err := g.svc.Spreadsheets.Values.
		Get(spreadsheetID, "Students!A2:F").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"find student in Google Sheets: %w",
			err,
		)
	}

	for i, row := range resp.Values {

		if len(row) == 0 {
			continue
		}

		if fmt.Sprint(row[0]) != studentID {
			continue
		}

		rowNumber := i + 2

		metadata, err := g.svc.Spreadsheets.Get(
			spreadsheetID,
		).
			Fields("sheets.properties").
			Context(g.ctx).
			Do()

		if err != nil {
			return fmt.Errorf(
				"get Students sheet metadata: %w",
				err,
			)
		}

		var sheetID int64

		for _, sheet := range metadata.Sheets {
			if sheet.Properties != nil &&
				sheet.Properties.Title == "Students" {

				sheetID = sheet.Properties.SheetId
				break
			}
		}

		if sheetID == 0 {
			return fmt.Errorf(
				"Students sheet tab not found",
			)
		}

		_, err = g.svc.Spreadsheets.BatchUpdate(
			spreadsheetID,
			&sheets.BatchUpdateSpreadsheetRequest{
				Requests: []*sheets.Request{
					{
						DeleteDimension: &sheets.DeleteDimensionRequest{
							Range: &sheets.DimensionRange{
								SheetId:    sheetID,
								Dimension:  "ROWS",
								StartIndex: int64(rowNumber - 1),
								EndIndex:   int64(rowNumber),
							},
						},
					},
				},
			},
		).
			Context(g.ctx).
			Do()

		if err != nil {
			return fmt.Errorf(
				"delete student %s from Google Sheets: %w",
				studentID,
				err,
			)
		}

		return nil
	}

	return fmt.Errorf(
		"student %s not found in Google Sheets",
		studentID,
	)
}

// DeleteStudents removes multiple students from the Students sheet
// using one Google Sheets BatchUpdate request.
func (g *StudentGateway) DeleteStudents(studentIDs []string) error {
	if len(studentIDs) == 0 {
		return nil
	}

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	// Remove empty IDs and duplicates.
	targetIDs := make(map[string]struct{}, len(studentIDs))

	for _, studentID := range studentIDs {
		studentID = strings.TrimSpace(studentID)
		if studentID == "" {
			continue
		}

		targetIDs[studentID] = struct{}{}
	}

	if len(targetIDs) == 0 {
		return nil
	}

	// Read the student rows once.
	resp, err := g.svc.Spreadsheets.Values.
		Get(spreadsheetID, "Students!A2:A").
		Context(g.ctx).
		Do()
	if err != nil {
		return fmt.Errorf(
			"read student IDs before batch deletion: %w",
			err,
		)
	}

	// Locate the Students worksheet once.
	metadata, err := g.svc.Spreadsheets.Get(spreadsheetID).
		Fields("sheets.properties").
		Context(g.ctx).
		Do()
	if err != nil {
		return fmt.Errorf(
			"get Students sheet metadata: %w",
			err,
		)
	}

	var sheetID int64
	foundSheet := false

	for _, sheet := range metadata.Sheets {
		if sheet.Properties != nil &&
			sheet.Properties.Title == "Students" {

			sheetID = sheet.Properties.SheetId
			foundSheet = true
			break
		}
	}

	if !foundSheet {
		return fmt.Errorf("Students sheet tab not found")
	}

	// Convert matching spreadsheet rows into zero-based indexes.
	// Values begin at A2, so index 0 in resp.Values means row 2,
	// which corresponds to zero-based sheet row index 1.
	rowIndexes := make([]int, 0, len(targetIDs))
	foundIDs := make(map[string]struct{}, len(targetIDs))

	for i, row := range resp.Values {
		if len(row) == 0 {
			continue
		}

		studentID := strings.TrimSpace(fmt.Sprint(row[0]))
		if _, wanted := targetIDs[studentID]; !wanted {
			continue
		}

		rowIndexes = append(rowIndexes, i+1)
		foundIDs[studentID] = struct{}{}
	}

	// If none of the requested students exist remotely, the desired
	// state has already been reached.
	if len(rowIndexes) == 0 {
		return nil
	}

	// Delete rows from bottom to top so earlier row indexes remain valid.
	sort.Sort(sort.Reverse(sort.IntSlice(rowIndexes)))

	requests := make([]*sheets.Request, 0, len(rowIndexes))

	for _, rowIndex := range rowIndexes {
		requests = append(requests, &sheets.Request{
			DeleteDimension: &sheets.DeleteDimensionRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "ROWS",
					StartIndex: int64(rowIndex),
					EndIndex:   int64(rowIndex + 1),
				},
			},
		})
	}

	// Submit all row deletions in one API request.
	_, err = g.svc.Spreadsheets.BatchUpdate(
		spreadsheetID,
		&sheets.BatchUpdateSpreadsheetRequest{
			Requests: requests,
		},
	).
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"batch delete %d student rows from Google Sheets: %w",
			len(requests),
			err,
		)
	}

	return nil
}

func (g *StudentGateway) FindStudent(
	studentID string,
) (*domain.Student, error) {

	students, err := g.ReadStudents()
	if err != nil {
		return nil, err
	}

	for _, student := range students {
		if student.StudentID == studentID {
			return &student, nil
		}
	}

	return nil, nil
}

func intValue(value interface{}) int64 {
	switch v := value.(type) {
	case int64:
		return v

	case float64:
		return int64(v)

	case string:
		var n int64
		if _, err := fmt.Sscanf(v, "%f", &n); err == nil {
			return n
		}
	}

	return 0
}
