package google

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"assess/internal/domain"
	"assess/internal/store"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type ResultGateway struct {
	ctx   context.Context
	store *store.Store
	svc   *sheets.Service
}

type ResultFilters struct {
	Term         string
	AcademicYear string
	Class        string
}

func NewResultGateway(ctx context.Context, client *http.Client, appStore *store.Store) (*ResultGateway, error) {

	if client == nil {
		return nil, fmt.Errorf("Google authentication client is nil")
	}

	svc, err := sheets.NewService(
		ctx,
		option.WithHTTPClient(client),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create Google Sheets result service: %w",
			err,
		)
	}

	return &ResultGateway{
		ctx:   ctx,
		store: appStore,
		svc:   svc,
	}, nil
}

func (g *ResultGateway) ReadRange(spreadsheetID string, rangeName string) ([][]interface{}, error) {

	if spreadsheetID == "" {
		return nil, fmt.Errorf("spreadsheet ID is empty")
	}

	response, err := g.svc.Spreadsheets.Values.
		Get(spreadsheetID, rangeName).
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"read range %q: %w",
			rangeName,
			err,
		)
	}

	return response.Values, nil
}

func (g *ResultGateway) spreadsheetID() (string, error) {

	id := g.store.GetDBFiles().ResultsSpreadsheet

	if id == "" {
		return "", fmt.Errorf(
			"results spreadsheet is not configured",
		)
	}

	return id, nil
}

func (g *ResultGateway) GetSheetNames() ([]string, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return nil, err
	}

	response, err := g.svc.Spreadsheets.Get(
		spreadsheetID,
	).Fields(
		"sheets.properties",
	).Do()

	if err != nil {
		return nil, fmt.Errorf(
			"get spreadsheet sheets: %w",
			err,
		)
	}

	names := make([]string, 0)

	for _, sheet := range response.Sheets {

		if sheet.Properties == nil {
			continue
		}

		names = append(
			names,
			sheet.Properties.Title,
		)
	}

	return names, nil
}

func (g *ResultGateway) ReadSubjectResults(filters ResultFilters) ([]domain.Result, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return nil, err
	}

	sheetNames, err := g.GetSheetNames()
	if err != nil {
		return nil, err
	}

	studentRows, err := g.ReadRange(
		spreadsheetID,
		"Students!A2:D200",
	)
	if err != nil {
		return nil, err
	}

	// student ID -> gender
	genderMap := make(map[string]string)

	for _, row := range studentRows {

		if len(row) == 0 {
			continue
		}

		studentID := fmt.Sprint(row[0])

		if studentID == "" {
			continue
		}

		gender := ""

		if len(row) > 3 {
			gender = fmt.Sprint(row[3])
		}

		genderMap[studentID] = gender
	}

	results := make([]domain.Result, 0)

	for _, subject := range sheetNames {

		// These are not subject sheets.
		switch subject {
		case "Students", "Summary", "Results", "Remarks":
			continue
		}

		rows, err := g.ReadRange(
			spreadsheetID,
			fmt.Sprintf(
				"%s!A2:N110",
				subject,
			),
		)

		if err != nil {
			return nil, fmt.Errorf(
				"read subject %s: %w",
				subject,
				err,
			)
		}

		for _, row := range rows {

			if len(row) == 0 {
				continue
			}

			if fmt.Sprint(row[0]) == "" {
				continue
			}

			result := domain.Result{
				StudentID: filtersValue(row, 0),
				Subject:   subject,
				FullName:  filtersValue(row, 1),

				Term:         filters.Term,
				Class:        filters.Class,
				AcademicYear: filters.AcademicYear,

				Test1:      numberValue(row, 2),
				GroupWork:  numberValue(row, 3),
				Test2:      numberValue(row, 4),
				Project:    numberValue(row, 5),
				SubTotal:   numberValue(row, 6),
				ClassScore: numberValue(row, 7),
				Exam:       numberValue(row, 8),
				ExamScore:  numberValue(row, 9),
				Total:      numberValue(row, 10),

				Grade:    filtersValue(row, 11),
				Position: filtersValue(row, 12),
				Remarks:  filtersValue(row, 13),

				Gender: genderMap[filtersValue(row, 0)],
			}

			results = append(
				results,
				result,
			)
		}
	}

	return results, nil
}

func (g *ResultGateway) ReadRemarks(filters ResultFilters) ([]domain.Remark, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return nil, err
	}

	sheetNames, err := g.GetSheetNames()
	if err != nil {
		return nil, err
	}

	hasRemarks := false

	for _, name := range sheetNames {
		if name == "Remarks" {
			hasRemarks = true
			break
		}
	}

	if !hasRemarks {
		return []domain.Remark{}, nil
	}

	rows, err := g.ReadRange(
		spreadsheetID,
		"Remarks!A2:I200",
	)
	if err != nil {
		return nil, err
	}

	settings := g.store.GetSettings()

	remarks := make(
		[]domain.Remark,
		0,
		len(rows),
	)

	for _, row := range rows {

		if len(row) == 0 {
			continue
		}

		studentID := filtersValue(row, 0)

		if studentID == "" {
			continue
		}

		remarks = append(
			remarks,
			domain.Remark{
				StudentID: studentID,
				FullName:  filtersValue(row, 1),

				Term:  filters.Term,
				Class: filters.Class,
				Year:  filters.AcademicYear,

				VacationDate:  settings.VacationDate,
				ReopeningDate: settings.NextTermBegins,

				Conduct:    filtersValue(row, 2),
				Interest:   filtersValue(row, 3),
				Attendance: filtersValue(row, 4),
				Promoted:   filtersValue(row, 5),
				Remarks:    filtersValue(row, 6),

				// Tuition: numberValue(row, 7),
				// Feeding: numberValue(row, 8),
			},
		)
	}

	return remarks, nil
}

// Helpers to extract values from a row of data.

func filtersValue(row []interface{}, index int) string {

	if index >= len(row) {
		return ""
	}

	if row[index] == nil {
		return ""
	}

	return fmt.Sprint(row[index])
}

func numberValue(row []interface{}, index int) float64 {

	if index >= len(row) {
		return 0
	}

	if row[index] == nil {
		return 0
	}

	switch value := row[index].(type) {

	case float64:
		return value

	case int:
		return float64(value)

	case int64:
		return float64(value)

	case string:
		var number float64

		_, err := fmt.Sscanf(
			value,
			"%f",
			&number,
		)

		if err == nil {
			return number
		}
	}

	return 0
}

func (g *ResultGateway) GetSheetNamesForSpreadsheet(spreadsheetID string) ([]string, error) {

	response, err := g.svc.Spreadsheets.
		Get(spreadsheetID).
		Fields("sheets.properties").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to get sheet names: %w", err)
	}

	sheetNames := make([]string, 0)

	for _, sheet := range response.Sheets {
		if sheet.Properties != nil {
			sheetNames = append(
				sheetNames,
				sheet.Properties.Title,
			)
		}
	}

	return sheetNames, nil
}

func (g *ResultGateway) ReadSubjectResultsFromSpreadsheet(
	spreadsheetID string,
	filters ResultFilters,
) ([]domain.Result, error) {

	if spreadsheetID == "" {
		return nil, fmt.Errorf("spreadsheet ID is empty")
	}

	sheetNames, err := g.GetSheetNamesForSpreadsheet(spreadsheetID)
	if err != nil {
		return nil, fmt.Errorf(
			"get subject sheet names: %w",
			err,
		)
	}

	results := make([]domain.Result, 0)

	excludedSheets := map[string]bool{
		"students": true,
		"summary":  true,
		"results":  true,
		"remarks":  true,
	}

	for _, subject := range sheetNames {

		normalizedSubject := strings.ToLower(
			strings.TrimSpace(subject),
		)

		if excludedSheets[normalizedSubject] {
			continue
		}

		// Escape single quotes in worksheet names.
		escapedSubject := strings.ReplaceAll(
			subject,
			"'",
			"''",
		)

		rangeName := fmt.Sprintf(
			"'%s'!A2:O110",
			escapedSubject,
		)

		rows, err := g.ReadRange(
			spreadsheetID,
			rangeName,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"read results for subject %q: %w",
				subject,
				err,
			)
		}

		for _, row := range rows {

			studentID := strings.TrimSpace(
				filtersValue(row, 0),
			)

			if studentID == "" {
				continue
			}

			result := domain.Result{
				StudentID: studentID,
				FullName:  filtersValue(row, 1),
				Gender:    filtersValue(row, 2),

				Subject: subject,

				Class:        filters.Class,
				Term:         filters.Term,
				AcademicYear: filters.AcademicYear,

				Test1:     numberValue(row, 3),
				GroupWork: numberValue(row, 4),
				Test2:     numberValue(row, 5),
				Project:   numberValue(row, 6),

				SubTotal:   numberValue(row, 7),
				ClassScore: numberValue(row, 8),

				Exam:      numberValue(row, 9),
				ExamScore: numberValue(row, 10),

				Total: numberValue(row, 11),

				Grade:    filtersValue(row, 12),
				Position: filtersValue(row, 13),
				Remarks:  filtersValue(row, 14),
			}

			results = append(results, result)
		}
	}

	return results, nil
}

func (g *ResultGateway) ReadClassSummaryFromSpreadsheet(spreadsheetID string) ([]domain.StudentResults, error) {

	spreadsheetID = strings.TrimSpace(spreadsheetID)

	if spreadsheetID == "" {
		return nil, fmt.Errorf("spreadsheet ID is required")
	}

	resp, err := g.svc.Spreadsheets.Values.Get(
		spreadsheetID,
		"'Summary'!A1:ZZ",
	).ValueRenderOption("FORMATTED_VALUE").Context(g.ctx).Do()

	if err != nil {
		return nil, fmt.Errorf(
			"read class Summary worksheet: %w",
			err,
		)
	}
	// Debuging
	// fmt.Println("\n[DEBUG] Summary worksheet values:")

	// for i, row := range resp.Values {
	// 	fmt.Printf("[DEBUG] Row %d: %+v\n", i+1, row)

	// 	if i >= 2 {
	// 		break
	// 	}
	// }

	if len(resp.Values) < 2 {
		return []domain.StudentResults{}, nil
	}

	// Map column names to their indexes.
	headers := make(map[string]int)

	for i, value := range resp.Values[0] {
		header := strings.ToLower(
			strings.TrimSpace(fmt.Sprint(value)),
		)

		headers[header] = i
	}

	// Required columns.
	requiredHeaders := []string{
		"student id",
		"full name",
		"gender",
		"total",
		"average",
		"raw score",
		"aggregate",
		"position",
	}

	for _, header := range requiredHeaders {
		if _, exists := headers[header]; !exists {
			return nil, fmt.Errorf(
				"required Summary column %q was not found",
				header,
			)
		}
	}

	// Safely retrieve a cell by its header name.
	getCell := func(row []interface{}, header string) interface{} {
		index := headers[header]

		if index >= len(row) {
			return nil
		}

		return row[index]
	}

	var students []domain.StudentResults

	for rowIndex, row := range resp.Values[1:] {

		studentID := strings.TrimSpace(
			fmt.Sprint(getCell(row, "student id")),
		)

		// Ignore completely empty rows.
		if studentID == "" || studentID == "<nil>" {
			continue
		}

		total, err := parseSummaryFloat(
			getCell(row, "total"),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid Total for student %s at row %d: %w",
				studentID,
				rowIndex+2,
				err,
			)
		}

		average, err := parseSummaryFloat(
			getCell(row, "average"),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid Average for student %s at row %d: %w",
				studentID,
				rowIndex+2,
				err,
			)
		}

		rawScore, err := parseSummaryFloat(
			getCell(row, "raw score"),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid Average for student %s at row %d: %w",
				studentID,
				rowIndex+2,
				err,
			)
		}

		aggregate, err := parseSummaryInt(
			getCell(row, "aggregate"),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid Aggregate for student %s at row %d: %w",
				studentID,
				rowIndex+2,
				err,
			)
		}

		student := domain.StudentResults{
			StudentID:    studentID,
			FullName:     strings.TrimSpace(fmt.Sprint(getCell(row, "full name"))),
			Gender:       strings.TrimSpace(fmt.Sprint(getCell(row, "gender"))),
			TotalScore:   total,
			AverageScore: average,
			RawScore:     rawScore,
			Aggregate:    aggregate,
			Position:     strings.TrimSpace(fmt.Sprint(getCell(row, "position"))),
		}

		// fmt.Printf(
		// 	"[DEBUG] Parsed Summary Student: ID=%s Total=%.2f Average=%.2f Aggregate=%d Position=%s\n",
		// 	student.StudentID,
		// 	student.TotalScore,
		// 	student.AverageScore,
		// 	student.Aggregate,
		// 	student.Position,
		// )

		students = append(students, student)
	}

	return students, nil
}
func (g *ResultGateway) ReadRemarksFromSpreadsheet(spreadsheetID string, filters ResultFilters) ([]domain.Remark, error) {

	if strings.TrimSpace(spreadsheetID) == "" {
		return nil, fmt.Errorf("spreadsheet ID is empty")
	}

	sheetNames, err := g.GetSheetNamesForSpreadsheet(spreadsheetID)
	if err != nil {
		return nil, fmt.Errorf(
			"get remarks worksheet names: %w",
			err,
		)
	}

	hasRemarks := false

	for _, name := range sheetNames {
		if strings.EqualFold(strings.TrimSpace(name), "Remarks") {
			hasRemarks = true
			break
		}
	}

	if !hasRemarks {
		return []domain.Remark{}, nil
	}

	rows, err := g.ReadRange(
		spreadsheetID,
		"'Remarks'!A2:I200",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"read remarks worksheet: %w",
			err,
		)
	}

	settings := g.store.GetSettings()

	remarks := make([]domain.Remark, 0, len(rows))

	for _, row := range rows {

		studentID := strings.TrimSpace(filtersValue(row, 0))

		if studentID == "" {
			continue
		}

		remarks = append(remarks, domain.Remark{
			StudentID: studentID,
			FullName:  filtersValue(row, 1),

			Term:  filters.Term,
			Class: filters.Class,
			Year:  filters.AcademicYear,

			VacationDate:  settings.VacationDate,
			ReopeningDate: settings.NextTermBegins,

			Conduct:    filtersValue(row, 2),
			Interest:   filtersValue(row, 3),
			Attendance: filtersValue(row, 4),
			Promoted:   filtersValue(row, 5),
			Remarks:    filtersValue(row, 6),
		})
	}

	return remarks, nil
}

func parseSummaryFloat(value interface{}) (float64, error) {

	if value == nil {
		return 0, nil
	}

	switch v := value.(type) {

	case float64:
		return v, nil

	case int:
		return float64(v), nil

	case string:
		if strings.TrimSpace(v) == "" {
			return 0, nil
		}

		return strconv.ParseFloat(
			strings.TrimSpace(v),
			64,
		)

	default:
		return 0, fmt.Errorf(
			"unsupported numeric value: %T",
			value,
		)
	}
}

func parseSummaryInt(value interface{}) (int, error) {

	number, err := parseSummaryFloat(value)
	if err != nil {
		return 0, err
	}

	return int(number), nil
}

// ================= ResultsBackup saves a backup of the results data to Google Sheets.===================
func (g *ResultGateway) BackupClassResults(backup domain.ResultsBackup) error {

	// 1. Validate and normalize input.

	backup.ClassName = strings.TrimSpace(backup.ClassName)
	backup.Term = strings.TrimSpace(backup.Term)
	backup.AcademicYear = strings.TrimSpace(backup.AcademicYear)

	if backup.ClassName == "" {
		return fmt.Errorf("class name is required")
	}

	if backup.Term == "" {
		return fmt.Errorf("term is required")
	}

	if backup.AcademicYear == "" {
		return fmt.Errorf("academic year is required")
	}

	if strings.TrimSpace(backup.Data) == "" {
		return fmt.Errorf("backup data is empty")
	}

	// 2. Resolve the ResultsSpreadsheet.

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	sheetName := getResultsBackupSheetName(
		backup.AcademicYear,
		backup.Term,
	)

	if err := g.ensureResultsBackupSheet(sheetName); err != nil {
		return err
	}

	if err := g.ensureResultsBackupHeaders(sheetName); err != nil {
		return err
	}

	// 3. Split serialized JSON into chunks.

	chunks := splitIntoChunks(
		backup.Data,
		SBABackupChunkSize,
	)

	if len(chunks) == 0 {
		return fmt.Errorf("no results backup chunks generated")
	}

	if backup.BackedUpAt == 0 {
		backup.BackedUpAt = time.Now().Unix()
	}

	// 4. Calculate checksum.

	checksum := calculateSBAChecksum(backup.Data)

	// 5. Read existing backup data.

	existingData, err := g.readResultsBackupData(sheetName)
	if err != nil {
		return err
	}

	// 6. Preserve backups belonging to other classes.

	preservedRows := make([][]interface{}, 0)

	for _, row := range existingData {

		if isResultsClassBackupRow(row, backup.ClassName) {
			continue
		}

		preservedRows = append(preservedRows, row)
	}

	// 7. Generate new backup rows.

	newRows := make([][]interface{}, 0, len(chunks))

	for i, chunk := range chunks {

		newRows = append(
			newRows,
			[]interface{}{
				backup.ClassName,
				backup.Term,
				backup.AcademicYear,
				i + 1,
				len(chunks),
				chunk,
				backup.BackedUpAt,
				checksum,
			},
		)
	}

	// 8. Combine preserved and new rows.

	finalData := make([][]interface{}, 0)

	finalData = append(finalData, preservedRows...)
	finalData = append(finalData, newRows...)

	// 9. Convert rows into Google Sheets RowData.

	rowData := make([]*sheets.RowData, len(finalData))

	for i, row := range finalData {

		cells := make([]*sheets.CellData, len(row))

		for j, value := range row {

			cell := &sheets.CellData{}

			switch v := value.(type) {

			case string:
				cell.UserEnteredValue = &sheets.ExtendedValue{
					StringValue: &v,
				}

			case int:
				number := float64(v)

				cell.UserEnteredValue = &sheets.ExtendedValue{
					NumberValue: &number,
				}

			case int64:
				number := float64(v)

				cell.UserEnteredValue = &sheets.ExtendedValue{
					NumberValue: &number,
				}

			case float64:
				cell.UserEnteredValue = &sheets.ExtendedValue{
					NumberValue: &v,
				}

			default:
				stringValue := fmt.Sprint(v)

				cell.UserEnteredValue = &sheets.ExtendedValue{
					StringValue: &stringValue,
				}
			}

			cells[j] = cell
		}

		rowData[i] = &sheets.RowData{
			Values: cells,
		}
	}

	// 10. Get worksheet ID.

	response, err := g.svc.Spreadsheets.Get(
		spreadsheetID,
	).Fields(
		"sheets.properties",
	).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"get results backup worksheet ID: %w",
			err,
		)
	}

	var sheetID int64

	for _, sheet := range response.Sheets {

		if sheet.Properties != nil &&
			sheet.Properties.Title == sheetName {

			sheetID = sheet.Properties.SheetId
			break
		}
	}

	if sheetID == 0 {
		return fmt.Errorf(
			"results backup worksheet %q not found",
			sheetName,
		)
	}

	// 11. Clear existing backup data and write replacement data.

	requests := []*sheets.Request{
		{
			UpdateCells: &sheets.UpdateCellsRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 0,
					EndColumnIndex:   8,
				},
				Fields: "userEnteredValue",
			},
		},
	}

	if len(rowData) > 0 {
		requests = append(
			requests,
			&sheets.Request{
				UpdateCells: &sheets.UpdateCellsRequest{
					Range: &sheets.GridRange{
						SheetId:          sheetID,
						StartRowIndex:    1,
						StartColumnIndex: 0,
						EndColumnIndex:   8,
					},
					Rows:   rowData,
					Fields: "userEnteredValue",
				},
			},
		)
	}

	_, err = g.svc.Spreadsheets.BatchUpdate(
		spreadsheetID,
		&sheets.BatchUpdateSpreadsheetRequest{
			Requests: requests,
		},
	).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"replace results backup data: %w",
			err,
		)
	}

	return nil
}

func getResultsBackupSheetName(academicYear, term string) string {
	academicYear = strings.TrimSpace(academicYear)
	term = strings.TrimSpace(term)

	academicYear = strings.ReplaceAll(academicYear, "/", "-")
	term = strings.ReplaceAll(term, "/", "-")

	return fmt.Sprintf("%s-%s", academicYear, term)
}

func (g *ResultGateway) ensureResultsBackupSheet(sheetName string) error {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	response, err := g.svc.Spreadsheets.Get(
		spreadsheetID,
	).Fields(
		"sheets.properties",
	).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"get results spreadsheet metadata: %w",
			err,
		)
	}

	for _, sheet := range response.Sheets {
		if sheet.Properties != nil &&
			sheet.Properties.Title == sheetName {
			return nil
		}
	}

	_, err = g.svc.Spreadsheets.BatchUpdate(
		spreadsheetID,
		&sheets.BatchUpdateSpreadsheetRequest{
			Requests: []*sheets.Request{
				{
					AddSheet: &sheets.AddSheetRequest{
						Properties: &sheets.SheetProperties{
							Title: sheetName,
						},
					},
				},
			},
		},
	).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"create results backup worksheet %q: %w",
			sheetName,
			err,
		)
	}

	return nil
}

func (g *ResultGateway) ensureResultsBackupHeaders(sheetName string) error {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	rangeName := fmt.Sprintf("'%s'!A1:H1", sheetName)

	response, err := g.svc.Spreadsheets.Values.Get(
		spreadsheetID,
		rangeName,
	).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"read results backup headers: %w",
			err,
		)
	}

	if len(response.Values) > 0 && len(response.Values[0]) > 0 {
		return nil
	}

	headers := [][]any{
		{
			"Class",
			"Term",
			"AcademicYear",
			"ChunkIndex",
			"TotalChunks",
			"Data",
			"BackedUpAt",
			"Checksum",
		},
	}

	_, err = g.svc.Spreadsheets.Values.Update(
		spreadsheetID,
		rangeName,
		&sheets.ValueRange{
			Values: headers,
		},
	).ValueInputOption("RAW").Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"write results backup headers: %w",
			err,
		)
	}

	return nil
}

func (g *ResultGateway) readResultsBackupData(sheetName string) ([][]interface{}, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return nil, err
	}

	rangeName := fmt.Sprintf("'%s'!A2:H", sheetName)

	response, err := g.svc.Spreadsheets.Values.Get(
		spreadsheetID,
		rangeName,
	).ValueRenderOption("UNFORMATTED_VALUE").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"read existing results backup data: %w",
			err,
		)
	}

	return response.Values, nil
}

func isResultsClassBackupRow(row []interface{}, className string) bool {

	if len(row) == 0 {
		return false
	}

	existingClass := strings.TrimSpace(
		fmt.Sprint(row[0]),
	)

	return strings.EqualFold(
		existingClass,
		strings.TrimSpace(className),
	)
}
