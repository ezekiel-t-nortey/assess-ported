package google

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"strings"
	"time"

	"assess/internal/domain"
	"assess/internal/store"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type SBABackupGateway struct {
	ctx   context.Context
	store *store.Store
	svc   *sheets.Service
}

const SBABackupChunkSize = 40000

func NewSBABackupGateway(ctx context.Context, client *http.Client, appStore *store.Store) (*SBABackupGateway, error) {

	if client == nil {
		return nil, fmt.Errorf("Google authentication client is nil")
	}

	svc, err := sheets.NewService(
		ctx,
		option.WithHTTPClient(client),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"create Google Sheets service for SBA backup: %w",
			err,
		)
	}

	return &SBABackupGateway{
		ctx:   ctx,
		store: appStore,
		svc:   svc,
	}, nil
}

func (g *SBABackupGateway) spreadsheetID() (string, error) {

	id := strings.TrimSpace(
		g.store.GetDBFiles().MasterSBASpreadsheet,
	)

	if id == "" {
		return "", fmt.Errorf(
			"Master SBA spreadsheet is not configured",
		)
	}

	return id, nil
}

func getSBABackupSheetName(academicYear string, term string) string {

	academicYear = strings.TrimSpace(academicYear)
	term = strings.TrimSpace(term)

	academicYear = strings.ReplaceAll(
		academicYear,
		"/",
		"-",
	)

	term = strings.ReplaceAll(
		term,
		"/",
		"-",
	)

	return fmt.Sprintf(
		"%s-%s",
		academicYear,
		term,
	)
}

func (g *SBABackupGateway) ensureBackupSheet(sheetName string) error {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	resp, err := g.svc.Spreadsheets.Get(
		spreadsheetID,
	).
		Fields("sheets.properties").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"get Master SBA spreadsheet metadata: %w",
			err,
		)
	}

	for _, sheet := range resp.Sheets {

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
	).
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"create SBA backup worksheet %q: %w",
			sheetName,
			err,
		)
	}

	return nil
}

func (g *SBABackupGateway) ensureBackupHeaders(sheetName string) error {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	rangeName := fmt.Sprintf(
		"'%s'!A1:H1",
		sheetName,
	)

	resp, err := g.svc.Spreadsheets.Values.Get(spreadsheetID, rangeName).Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"read SBA backup headers: %w",
			err,
		)
	}

	if len(resp.Values) > 0 &&
		len(resp.Values[0]) > 0 {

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

	_, err = g.svc.Spreadsheets.Values.
		Update(
			spreadsheetID,
			rangeName,
			&sheets.ValueRange{
				Values: headers,
			},
		).ValueInputOption("RAW").Context(g.ctx).Do()

	if err != nil {
		return fmt.Errorf(
			"write SBA backup headers: %w",
			err,
		)
	}

	return nil
}

func (g *SBABackupGateway) readBackupSheetData(sheetName string) ([][]interface{}, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return nil, err
	}

	rangeName := fmt.Sprintf(
		"'%s'!A2:H",
		sheetName,
	)

	resp, err := g.svc.Spreadsheets.Values.Get(
		spreadsheetID,
		rangeName,
	).ValueRenderOption("UNFORMATTED_VALUE").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"read SBA backup sheet data: %w",
			err,
		)
	}

	data := make([][]interface{}, 0)

	for _, row := range resp.Values {
		data = append(data, row)
	}

	return data, nil
}

func isSBAClassBackupRow(row []interface{}, className string) bool {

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

func (g *SBABackupGateway) BackupSBAResults(backup domain.SBAResultBackup) error {

	// --------------------------------------------------
	// 1. Validate and normalize backup input
	// --------------------------------------------------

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

	// --------------------------------------------------
	// 2. Resolve spreadsheet and worksheet
	// --------------------------------------------------

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return err
	}

	sheetName := getSBABackupSheetName(
		backup.AcademicYear,
		backup.Term,
	)

	if err := g.ensureBackupSheet(sheetName); err != nil {
		return err
	}

	if err := g.ensureBackupHeaders(sheetName); err != nil {
		return err
	}

	// --------------------------------------------------
	// 3. Split serialized JSON into chunks
	// --------------------------------------------------

	chunks := splitIntoChunks(
		backup.Data,
		SBABackupChunkSize,
	)

	if len(chunks) == 0 {
		return fmt.Errorf("no SBA backup chunks generated")
	}

	if backup.BackedUpAt == 0 {
		backup.BackedUpAt = time.Now().Unix()
	}

	// --------------------------------------------------
	// 4. Calculate checksum for the complete JSON payload
	// --------------------------------------------------

	checksum := calculateSBAChecksum(backup.Data)

	// --------------------------------------------------
	// 5. Read existing worksheet data
	// --------------------------------------------------

	existingData, err := g.readBackupSheetData(sheetName)
	if err != nil {
		return err
	}

	// --------------------------------------------------
	// 6. Preserve backups belonging to other classes
	// --------------------------------------------------

	preservedRows := make([][]interface{}, 0)

	for _, row := range existingData {

		if isSBAClassBackupRow(
			row,
			backup.ClassName,
		) {
			continue
		}

		preservedRows = append(
			preservedRows,
			row,
		)
	}

	// --------------------------------------------------
	// 7. Build the new backup chunk rows
	// --------------------------------------------------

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

	// --------------------------------------------------
	// 8. Combine preserved data with new backup data
	// --------------------------------------------------

	finalData := make([][]interface{}, 0)

	finalData = append(
		finalData,
		preservedRows...,
	)

	finalData = append(
		finalData,
		newRows...,
	)

	// --------------------------------------------------
	// 9. Determine the write size
	// --------------------------------------------------

	oldRowCount := len(existingData)
	newRowCount := len(finalData)

	writeRowCount := oldRowCount

	if newRowCount > writeRowCount {
		writeRowCount = newRowCount
	}

	// --------------------------------------------------
	// 10. Prepare complete replacement dataset
	// --------------------------------------------------

	writeData := make([][]interface{}, writeRowCount)

	for i := 0; i < writeRowCount; i++ {

		if i < newRowCount {
			writeData[i] = finalData[i]
			continue
		}

		// Explicitly overwrite obsolete rows.
		writeData[i] = []interface{}{
			"",
			"",
			"",
			"",
			"",
			"",
			"",
			"",
		}
	}

	// --------------------------------------------------
	// 11. Atomically clear and rewrite worksheet data
	// --------------------------------------------------

	sheetID, err := g.getSheetID(sheetName)
	if err != nil {
		return err
	}

	// Build the rows to write.
	// rowsToWrite := make([][]interface{}, len(finalData))

	// for i, row := range finalData {
	// 	rowsToWrite[i] = row
	// }
	rowsToWrite := finalData

	// Convert interface{} rows into CellData.
	rowData := make([]*sheets.RowData, len(rowsToWrite))

	for i, row := range rowsToWrite {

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

	// Clear existing data and write the new dataset
	// in a single batch request.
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
			"atomically replace SBA backup data: %w",
			err,
		)
	}

	return nil
}

func (g *SBABackupGateway) RestoreSBAResultsBackup(
	className string,
	term string,
	academicYear string,
) (*domain.SBAResultsResponse, error) {

	reconstructedJSON, verification, err := g.reconstructSBABackup(
		className,
		term,
		academicYear,
	)

	if err != nil {
		return nil, err
	}

	if !verification.Valid {
		return nil, fmt.Errorf(
			"cannot restore SBA backup: %s",
			verification.Message,
		)
	}

	var response domain.SBAResultsResponse

	if err := json.Unmarshal(
		[]byte(reconstructedJSON),
		&response,
	); err != nil {
		return nil, fmt.Errorf(
			"decode reconstructed SBA backup: %w",
			err,
		)
	}

	return &response, nil
}

func (g *SBABackupGateway) VerifySBAResultsBackup(
	className string,
	term string,
	academicYear string,
) (*domain.SBABackupVerification, error) {

	_, verification, err := g.reconstructSBABackup(
		className,
		term,
		academicYear,
	)

	if err != nil {
		return nil, err
	}

	return verification, nil
}

// splitIntoChunks divides a string into smaller pieces.
// Each chunk is limited to maxSize characters.
func splitIntoChunks(data string, maxSize int) []string {
	if maxSize <= 0 {
		return nil
	}

	runes := []rune(data)
	var chunks []string

	for start := 0; start < len(runes); start += maxSize {
		end := start + maxSize

		if end > len(runes) {
			end = len(runes)
		}

		chunks = append(
			chunks,
			string(runes[start:end]),
		)
	}

	return chunks
}

func calculateSBAChecksum(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (g *SBABackupGateway) getSheetID(sheetName string) (int64, error) {

	spreadsheetID, err := g.spreadsheetID()
	if err != nil {
		return 0, err
	}

	resp, err := g.svc.Spreadsheets.Get(
		spreadsheetID,
	).Fields("sheets.properties").Context(g.ctx).Do()

	if err != nil {
		return 0, fmt.Errorf(
			"get SBA backup spreadsheet sheets: %w",
			err,
		)
	}

	for _, sheet := range resp.Sheets {
		if sheet.Properties.Title == sheetName {
			return sheet.Properties.SheetId, nil
		}
	}

	return 0, fmt.Errorf(
		"worksheet %q not found",
		sheetName,
	)
}

func parseBackupInteger(value interface{}) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		return strconv.Atoi(strings.TrimSpace(v))
	default:
		return 0, fmt.Errorf("unsupported integer value: %T", value)
	}
}

func (g *SBABackupGateway) reconstructSBABackup(
	className string,
	term string,
	academicYear string,
) (string, *domain.SBABackupVerification, error) {

	className = strings.TrimSpace(className)
	term = strings.TrimSpace(term)
	academicYear = strings.TrimSpace(academicYear)

	if className == "" {
		return "", nil, fmt.Errorf("class name is required")
	}

	if term == "" {
		return "", nil, fmt.Errorf("term is required")
	}

	if academicYear == "" {
		return "", nil, fmt.Errorf("academic year is required")
	}

	sheetName := getSBABackupSheetName(academicYear, term)

	data, err := g.readBackupSheetData(sheetName)
	if err != nil {
		return "", nil, fmt.Errorf("read SBA backup data: %w", err)
	}

	verification := &domain.SBABackupVerification{
		ClassName:    className,
		Term:         term,
		AcademicYear: academicYear,
	}

	// Filter rows belonging to this class.
	var matchingRows [][]interface{}

	for _, row := range data {
		if isSBAClassBackupRow(row, className) {
			matchingRows = append(matchingRows, row)
		}
	}

	if len(matchingRows) == 0 {
		verification.Message = "No backup found for this class."
		return "", verification, nil
	}

	type backupChunk struct {
		index    int
		total    int
		data     string
		checksum string
	}

	var chunks []backupChunk

	for _, row := range matchingRows {
		if len(row) < 8 {
			verification.Message = "Backup row contains incomplete data."
			return "", verification, nil
		}

		chunkIndex, err := parseBackupInteger(row[3])
		if err != nil {
			verification.Message = "Invalid chunk index."
			return "", verification, nil
		}

		totalChunks, err := parseBackupInteger(row[4])
		if err != nil {
			verification.Message = "Invalid total chunks value."
			return "", verification, nil
		}

		chunks = append(chunks, backupChunk{
			index:    chunkIndex,
			total:    totalChunks,
			data:     fmt.Sprint(row[5]),
			checksum: strings.TrimSpace(fmt.Sprint(row[7])),
		})
	}

	if len(chunks) == 0 {
		verification.Message = "No chunks found."
		return "", verification, nil
	}

	verification.ReceivedChunks = len(chunks)
	verification.TotalChunks = chunks[0].total
	verification.ExpectedChecksum = chunks[0].checksum

	// Ensure consistent metadata.
	for _, chunk := range chunks {
		if chunk.total != verification.TotalChunks {
			verification.Message = "Inconsistent total chunk count."
			return "", verification, nil
		}

		if chunk.checksum != verification.ExpectedChecksum {
			verification.Message = "Inconsistent checksums across chunks."
			return "", verification, nil
		}
	}

	// Validate chunk completeness.
	if len(chunks) != verification.TotalChunks {
		verification.Message = "Backup is incomplete: missing chunks."
		return "", verification, nil
	}

	// Sort chunks by index.
	sort.Slice(chunks, func(i, j int) bool {
		return chunks[i].index < chunks[j].index
	})

	for i, chunk := range chunks {
		if chunk.index != i+1 {
			verification.Message = "Missing or duplicated chunk indexes."
			return "", verification, nil
		}
	}

	// Reconstruct JSON.
	var builder strings.Builder

	for _, chunk := range chunks {
		builder.WriteString(chunk.data)
	}

	reconstructedJSON := builder.String()

	// Validate JSON.
	if !json.Valid([]byte(reconstructedJSON)) {
		verification.Message = "Reconstructed data is not valid JSON."
		return "", verification, nil
	}

	// Verify SHA-256.
	calculatedChecksum := calculateSBAChecksum(reconstructedJSON)

	verification.CalculatedChecksum = calculatedChecksum

	if calculatedChecksum != verification.ExpectedChecksum {
		verification.Message = "Checksum mismatch."
		return "", verification, nil
	}

	verification.Valid = true
	verification.Message = "Backup verified successfully."

	return reconstructedJSON, verification, nil
}
