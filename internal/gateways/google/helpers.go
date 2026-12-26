package google

import (
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/api/sheets/v4"
)

func stringValue(value string) *sheets.ExtendedValue {
	v := value

	return &sheets.ExtendedValue{
		StringValue: &v,
	}
}

func int64Value(row []interface{}, index int) int64 {

	if index >= len(row) {
		return 0
	}

	switch value := row[index].(type) {

	case float64:
		return int64(value)

	case int:
		return int64(value)

	case int64:
		return value

	case string:
		result, err := strconv.ParseInt(
			value,
			10,
			64,
		)

		if err == nil {
			return result
		}
	}

	return 0
}

// Students sheet builder
func buildSBAStudentsSheet(studentSheetID string, className string, headers []string) *sheets.Sheet {

	values := make([]*sheets.CellData, 0, len(headers))

	for _, header := range headers {
		headerCopy := header
		values = append(values, &sheets.CellData{
			UserEnteredValue: &sheets.ExtendedValue{
				StringValue: &headerCopy,
			},
			UserEnteredFormat: &sheets.CellFormat{
				BackgroundColor: &sheets.Color{
					Red:   0.82,
					Green: 0.89,
					Blue:  0.99,
				},
				WrapStrategy: "WRAP",
				TextFormat: &sheets.TextFormat{
					FontFamily: "Roboto Serif",
					Bold:       true,
				},
			},
		})
	}

	// Same formula as JS:
	//
	// =QUERY(
	//   IMPORTRANGE(studentSheetId,"Students!A2:D"),
	//   "select Col1, Col2, Col3, Col4 where Col3 = 'Basic 1'",
	//   0
	// )

	query := fmt.Sprintf(
		`=QUERY(IMPORTRANGE("%s","Students!A2:D"),"select Col1, Col2, Col3, Col4 where Col3 = '%s'",0)`,
		studentSheetID,
		escapeGoogleFormulaString(className),
	)

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: "Students",
		},
		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,
				RowData: []*sheets.RowData{
					{
						Values: values,
					},
					{
						Values: []*sheets.CellData{
							{
								UserEnteredValue: &sheets.ExtendedValue{
									FormulaValue: &query,
								},
							},
						},
					},
				},
			},
		},
	}
}

func escapeGoogleFormulaString(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

// Subject sheet builder
func buildSBASubjectSheet(subject string, headers []string) *sheets.Sheet {
	headerCells := make([]*sheets.CellData, 0, len(headers))

	for _, header := range headers {
		headerCopy := header

		headerCells = append(headerCells, &sheets.CellData{
			UserEnteredValue: &sheets.ExtendedValue{
				StringValue: &headerCopy,
			},
			UserEnteredFormat: &sheets.CellFormat{
				BackgroundColor: &sheets.Color{
					Red:   0.82,
					Green: 0.89,
					Blue:  0.99,
				},
				WrapStrategy: "WRAP",
				TextFormat: &sheets.TextFormat{
					Bold: true,
				},
			},
		})
	}

	formulas := []string{
		`=ARRAYFORMULA(Students!A2:C)`, // A - Student Id
		"",                             // B - Full Name
		"",                             // C Gender
		"",                             // D - Test1
		"",                             // E - Group work
		"",                             // F - Test2
		"",                             // G - Project
		`=ARRAYFORMULA(IF(C2:C="",,D2:D+E2:E+F2:F+G2:G))`, // H - Sub Total
		`=ARRAYFORMULA(IF(H2:H="",,H2:H*0.5))`,            // I - (A) 50%
		"",                                                // J - Exams
		`=ARRAYFORMULA(IF(J2:J="",,J2:J*0.5))`,            // K - (B) 50%
		`=ARRAYFORMULA(IF(I2:I="",,I2:I+K2:K))`,           // L - Total
		gradeFormula(),                                    // M - Grade
		positionFormula(),                                 // N - Position
		remarkFormula(),                                   // O - Remarks
	}

	formulaCells := make([]*sheets.CellData, 0, len(formulas))

	for _, formula := range formulas {
		cell := &sheets.CellData{}

		if formula != "" {
			formulaCopy := formula

			cell.UserEnteredValue = &sheets.ExtendedValue{
				FormulaValue: &formulaCopy,
			}
		}

		formulaCells = append(formulaCells, cell)
	}

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: subject,
		},
		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,
				RowData: []*sheets.RowData{
					{
						Values: headerCells,
					},
					{
						Values: formulaCells,
					},
				},
			},
		},
	}
}

func buildSBASummarySheet(headers []string, formulas []string) *sheets.Sheet {

	headerCells := make([]*sheets.CellData, 0, len(headers))

	for _, header := range headers {
		headerCopy := header
		headerCells = append(headerCells, &sheets.CellData{
			UserEnteredValue: &sheets.ExtendedValue{
				StringValue: &headerCopy,
			},
			UserEnteredFormat: &sheets.CellFormat{
				BackgroundColor: &sheets.Color{
					Red:   0.82,
					Green: 0.89,
					Blue:  0.99,
				},
				WrapStrategy: "WRAP",
				TextFormat: &sheets.TextFormat{
					FontFamily: "Roboto Serif",
					Bold:       true,
				},
			},
		})
	}

	formulaCells := make([]*sheets.CellData, 0, len(formulas))

	for _, formula := range formulas {
		formulaCopy := formula
		formulaCells = append(
			formulaCells,
			&sheets.CellData{
				UserEnteredValue: &sheets.ExtendedValue{
					FormulaValue: &formulaCopy,
				},
			},
		)
	}

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: "Summary",
		},
		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,
				RowData: []*sheets.RowData{
					{
						Values: headerCells,
					},
					{
						Values: formulaCells,
					},
				},
			},
		},
	}
}

func buildSBASummaryFormulas(subjects []string, sbaType string) []string {

	formulas := make([]string, 0, len(subjects)+5)

	// C onwards: each subject's Total(A+B)
	for _, subject := range subjects {
		safe := escapeGoogleFormulaString(subject)

		formulas = append(
			formulas,
			fmt.Sprintf(
				`=ARRAYFORMULA(IF($A2:$A="","",'%s'!K2:K))`,
				safe,
			),
		)
	}

	// C is column 3 in the JS implementation.
	subjectStartCol := 3

	// Total
	formulas = append(
		formulas,
		buildOverallTotal(
			subjectStartCol,
			len(subjects),
		),
	)

	// Average
	formulas = append(
		formulas,
		buildAverage(
			subjectStartCol,
			len(subjects),
		),
	)

	// Raw score
	formulas = append(
		formulas,
		buildRawScore(
			subjectStartCol,
			len(subjects),
		),
	)

	// Aggregate
	formulas = append(
		formulas,
		buildAggregate(
			subjectStartCol,
			len(subjects),
			sbaType,
		),
	)

	// Position
	aggregateCol := subjectStartCol + len(subjects) + 2

	formulas = append(
		formulas,
		buildPosition(aggregateCol),
	)

	return append(
		[]string{
			`=ARRAYFORMULA(Students!A2:A)`,
			`=ARRAYFORMULA(Students!B2:B)`,
		},
		formulas...,
	)
}

func columnToLetter(col int) string {
	if col <= 0 {
		return ""
	}

	result := ""

	for col > 0 {
		temp := (col - 1) % 26
		result = string(rune(temp+'A')) + result
		col = (col - temp - 1) / 26
	}

	return result
}

func buildOverallTotal(startCol int, subjectCount int) string {

	start := columnToLetter(startCol)
	end := columnToLetter(
		startCol + subjectCount - 1,
	)

	return fmt.Sprintf(
		`=ARRAYFORMULA(IF(A2:A="","",BYROW(%s2:%s,LAMBDA(r,SUM(r)))))`,
		start,
		end,
	)
}

func buildAverage(startCol int, subjectCount int) string {

	start := columnToLetter(startCol)
	end := columnToLetter(
		startCol + subjectCount - 1,
	)

	return fmt.Sprintf(
		`=IFERROR(ARRAYFORMULA(IF(A2:A="","",BYROW(%s2:%s,LAMBDA(r,AVERAGE(r))))),0)`,
		start,
		end,
	)
}

func buildRawScore(startCol int, subjectCount int) string {

	start := columnToLetter(startCol)
	end := columnToLetter(
		startCol + subjectCount - 1,
	)

	return fmt.Sprintf(
		`=ARRAYFORMULA(IF(A2:A="","",BYROW(%s2:%s,LAMBDA(r,SUM(IFERROR(LARGE(r,{1,2,3,4,5,6}),0))))))`,
		start,
		end,
	)
}

func buildAggregate(startCol int, subjectCount int, sbaType string) string {

	start := columnToLetter(startCol)
	end := columnToLetter(
		startCol + subjectCount - 1,
	)

	grade := func(index string) string {
		return fmt.Sprintf(
			`IF(INDEX(r,%s)>=90,1,IF(INDEX(r,%s)>=80,2,IF(INDEX(r,%s)>=70,3,IF(INDEX(r,%s)>=60,4,IF(INDEX(r,%s)>=55,5,IF(INDEX(r,%s)>=50,6,IF(INDEX(r,%s)>=45,7,IF(INDEX(r,%s)>=40,8,9))))))))`,
			index,
			index,
			index,
			index,
			index,
			index,
			index,
			index,
		)
	}

	if sbaType == "jhs" {
		return fmt.Sprintf(
			`=ARRAYFORMULA(
IF(A2:A="","",
BYROW(%s2:%s,
LAMBDA(r,
SUM(
%s,
%s,
%s,
%s,
SMALL(
MAP(
INDEX(r,5):INDEX(r,COLUMNS(r)),
LAMBDA(x,
IF(x>=90,1,
IF(x>=80,2,
IF(x>=70,3,
IF(x>=60,4,
IF(x>=55,5,
IF(x>=50,6,
IF(x>=45,7,
IF(x>=40,8,9))))))))
)),
{1,2}
)
)
)
))`,
			start,
			end,
			grade("1"),
			grade("2"),
			grade("3"),
			grade("4"),
		)
	}

	return fmt.Sprintf(
		`=ARRAYFORMULA(
IF(A2:A="","",
BYROW(%s2:%s,
LAMBDA(r,
SUM(
%s,
%s,
%s,
SMALL(
MAP(
INDEX(r,4):INDEX(r,COLUMNS(r)),
LAMBDA(x,
IF(x>=90,1,
IF(x>=80,2,
IF(x>=70,3,
IF(x>=60,4,
IF(x>=55,5,
IF(x>=50,6,
IF(x>=45,7,
IF(x>=40,8,9))))))))
)),
{1,2,3}
)
)
)
))`,
		start,
		end,
		grade("1"),
		grade("2"),
		grade("3"),
	)
}

func buildPosition(aggregateColumn int) string {

	col := columnToLetter(aggregateColumn)

	return fmt.Sprintf(
		`=MAP(%s2:%s200,
LAMBDA(x,
IF(x="","",
LET(
rank,COUNTIF(%s2:%s200,">"&x)+1,
suffix,
IF(
OR(
MOD(rank,100)=11,
MOD(rank,100)=12,
MOD(rank,100)=13
),
"th",
CHOOSE(
MOD(rank,10)+1,
"th","st","nd","rd","th","th","th","th","th","th"
)
),
rank&suffix
)
)
))`,
		col,
		col,
		col,
		col,
	)
}

func buildSBARemarksSheet(headers []string) *sheets.Sheet {

	headerCells := make([]*sheets.CellData, 0, len(headers))

	for _, header := range headers {
		headerCopy := header
		headerCells = append(headerCells, &sheets.CellData{
			UserEnteredValue: &sheets.ExtendedValue{
				StringValue: &headerCopy,
			},
			UserEnteredFormat: &sheets.CellFormat{
				BackgroundColor: &sheets.Color{
					Red:   0.82,
					Green: 0.89,
					Blue:  0.99,
				},
				WrapStrategy: "WRAP",
				TextFormat: &sheets.TextFormat{
					FontFamily: "Roboto Serif",
					Bold:       true,
				},
			},
		})
	}

	studentIDFormula := `=ARRAYFORMULA(Students!A2:A)`
	fullNameFormula := `=ARRAYFORMULA(Students!B2:B)`

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: "Remarks",
		},
		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,
				RowData: []*sheets.RowData{
					{
						Values: headerCells,
					},
					{
						Values: []*sheets.CellData{
							{
								UserEnteredValue: &sheets.ExtendedValue{
									FormulaValue: &studentIDFormula,
								},
							},
							{
								UserEnteredValue: &sheets.ExtendedValue{
									FormulaValue: &fullNameFormula,
								},
							},
						},
					},
				},
			},
		},
	}
}

func addSBAStudentRequests(requests *[]*sheets.Request, sheetID int64) {

	*requests = append(
		*requests,

		// Delete columns E:Z
		&sheets.Request{
			DeleteDimension: &sheets.DeleteDimensionRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 4,
					EndIndex:   26,
				},
			},
		},

		// Freeze first row and column
		&sheets.Request{
			UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{
				Properties: &sheets.SheetProperties{
					SheetId: sheetID,
					GridProperties: &sheets.GridProperties{
						FrozenRowCount:    1,
						FrozenColumnCount: 1,
					},
				},
				Fields: "gridProperties.frozenRowCount,gridProperties.frozenColumnCount",
			},
		},

		// Full sheet protection
		&sheets.Request{
			AddProtectedRange: &sheets.AddProtectedRangeRequest{
				ProtectedRange: &sheets.ProtectedRange{
					Range: &sheets.GridRange{
						SheetId: sheetID,
					},
					Description: "Protect formulas",
					WarningOnly: false,
					Editors: &sheets.Editors{
						DomainUsersCanEdit: false,
					},
				},
			},
		},

		// Full Name width
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 1,
					EndIndex:   2,
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 260,
				},
				Fields: "pixelSize",
			},
		},
	)
}

func addSBASubjectRequests(requests *[]*sheets.Request, sheetID int64, headerCount int) {

	// Delete O:Z
	*requests = append(
		*requests,
		&sheets.Request{
			DeleteDimension: &sheets.DeleteDimensionRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 14,
					EndIndex:   26,
				},
			},
		},

		// Freeze first row and first column
		&sheets.Request{
			UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{
				Properties: &sheets.SheetProperties{
					SheetId: sheetID,
					GridProperties: &sheets.GridProperties{
						FrozenRowCount:    1,
						FrozenColumnCount: 1,
					},
				},
				Fields: "gridProperties.frozenRowCount,gridProperties.frozenColumnCount",
			},
		},

		// Number format C:K
		&sheets.Request{
			RepeatCell: &sheets.RepeatCellRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 2,
					EndColumnIndex:   11,
				},
				Cell: &sheets.CellData{
					UserEnteredFormat: &sheets.CellFormat{
						NumberFormat: &sheets.NumberFormat{
							Type:    "NUMBER",
							Pattern: "0.00",
						},
					},
				},
				Fields: "userEnteredFormat.numberFormat",
			},
		},

		// Auto resize A:N
		&sheets.Request{
			AutoResizeDimensions: &sheets.AutoResizeDimensionsRequest{
				Dimensions: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 0,
					EndIndex:   int64(headerCount),
				},
			},
		},

		// Student ID width
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 0,
					EndIndex:   1,
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 100,
				},
				Fields: "pixelSize",
			},
		},

		// Full Name width
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 1,
					EndIndex:   2,
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 200,
				},
				Fields: "pixelSize",
			},
		},

		// C:M width
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 2,
					EndIndex:   int64(headerCount - 1),
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 60,
				},
				Fields: "pixelSize",
			},
		},

		// Remarks width
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: int64(headerCount - 1),
					EndIndex:   int64(headerCount),
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 200,
				},
				Fields: "pixelSize",
			},
		},

		// Subtotal <= 100
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 6,
					EndColumnIndex:   7,
				},
				Rule: &sheets.DataValidationRule{
					Condition: &sheets.BooleanCondition{
						Type: "NUMBER_LESS_THAN_EQ",
						Values: []*sheets.ConditionValue{
							{
								UserEnteredValue: "100",
							},
						},
					},
					InputMessage: "Subtotal cannot exceed 100",
					Strict:       true,
					ShowCustomUi: true,
				},
			},
		},

		// Exam <= 100
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 8,
					EndColumnIndex:   9,
				},
				Rule: &sheets.DataValidationRule{
					Condition: &sheets.BooleanCondition{
						Type: "NUMBER_LESS_THAN_EQ",
						Values: []*sheets.ConditionValue{
							{
								UserEnteredValue: "100",
							},
						},
					},
					InputMessage: "Exam score cannot exceed 100",
					Strict:       true,
					ShowCustomUi: true,
				},
			},
		},

		// Protect formula columns.
		&sheets.Request{
			AddProtectedRange: &sheets.AddProtectedRangeRequest{
				ProtectedRange: &sheets.ProtectedRange{
					Range: &sheets.GridRange{
						SheetId: sheetID,
					},
					Description: "Protect formulas",
					WarningOnly: false,
					Editors: &sheets.Editors{
						DomainUsersCanEdit: false,
					},
					UnprotectedRanges: []*sheets.GridRange{
						{
							SheetId:          sheetID,
							StartColumnIndex: 2,
							EndColumnIndex:   6,
						},
						{
							SheetId:          sheetID,
							StartColumnIndex: 8,
							EndColumnIndex:   9,
						},
					},
				},
			},
		},
	)
}

func addSBASummaryRequests(requests *[]*sheets.Request, sheetID int64, headerCount int, decimalRange int) {

	*requests = append(
		*requests,

		// Delete unused columns.
		&sheets.Request{
			DeleteDimension: &sheets.DeleteDimensionRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: int64(headerCount),
					EndIndex:   26,
				},
			},
		},

		// Freeze header + first column.
		&sheets.Request{
			UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{
				Properties: &sheets.SheetProperties{
					SheetId: sheetID,
					GridProperties: &sheets.GridProperties{
						FrozenRowCount:    1,
						FrozenColumnCount: 1,
					},
				},
				Fields: "gridProperties.frozenRowCount,gridProperties.frozenColumnCount",
			},
		},

		// Number format.
		&sheets.Request{
			RepeatCell: &sheets.RepeatCellRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 2,
					EndColumnIndex:   int64(decimalRange),
				},
				Cell: &sheets.CellData{
					UserEnteredFormat: &sheets.CellFormat{
						NumberFormat: &sheets.NumberFormat{
							Type:    "NUMBER",
							Pattern: "0.00",
						},
					},
				},
				Fields: "userEnteredFormat.numberFormat",
			},
		},

		// Full Name width.
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 1,
					EndIndex:   2,
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 260,
				},
				Fields: "pixelSize",
			},
		},
	)
}

func addSBARemarksRequests(requests *[]*sheets.Request, sheetID int64, headerCount int) {

	*requests = append(
		*requests,

		// Delete unused columns.
		&sheets.Request{
			DeleteDimension: &sheets.DeleteDimensionRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: int64(headerCount),
					EndIndex:   26,
				},
			},
		},

		// Freeze header + first column.
		&sheets.Request{
			UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{
				Properties: &sheets.SheetProperties{
					SheetId: sheetID,
					GridProperties: &sheets.GridProperties{
						FrozenRowCount:    1,
						FrozenColumnCount: 1,
					},
				},
				Fields: "gridProperties.frozenRowCount,gridProperties.frozenColumnCount",
			},
		},

		// Full Name width.
		&sheets.Request{
			UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{
				Range: &sheets.DimensionRange{
					SheetId:    sheetID,
					Dimension:  "COLUMNS",
					StartIndex: 1,
					EndIndex:   2,
				},
				Properties: &sheets.DimensionProperties{
					PixelSize: 260,
				},
				Fields: "pixelSize",
			},
		},
	)

	addRemarksValidation(
		requests,
		sheetID,
	)
}

func addRemarksValidation(requests *[]*sheets.Request, sheetID int64) {

	oneOfList := func(values ...string) *sheets.DataValidationRule {
		conditions := make([]*sheets.ConditionValue, 0, len(values))

		for _, value := range values {
			conditions = append(
				conditions,
				&sheets.ConditionValue{
					UserEnteredValue: value,
				},
			)
		}

		return &sheets.DataValidationRule{
			Condition: &sheets.BooleanCondition{
				Type:   "ONE_OF_LIST",
				Values: conditions,
			},
			Strict:       true,
			ShowCustomUi: true,
		}
	}

	// Conduct — column C
	*requests = append(
		*requests,
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 2,
					EndColumnIndex:   3,
				},
				Rule: oneOfList(
					"Respectful",
					"Well-behaved",
					"Trustworthy",
					"Calm",
					"Reliable",
					"Humble",
					"Dependable",
					"Satisfactory",
				),
			},
		},

		// Interest — column D
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 3,
					EndColumnIndex:   4,
				},
				Rule: oneOfList(
					"Games/Sports",
					"Reading",
					"Drawing",
					"Dancing",
					"Singing",
					"Class work",
					"Learning new things",
					"Leadership roles",
					"Computing",
					"Social studies",
					"English",
					"Mathematics",
					"Science",
					"Career technology",
					"Creative Arts",
					"Dangme",
					"RME",
				),
			},
		},

		// Promotion — column F
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 5,
					EndColumnIndex:   6,
				},
				Rule: oneOfList(
					"Promoted",
					"On probation",
					"Repeated",
				),
			},
		},

		// Remarks — column G
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					StartColumnIndex: 6,
					EndColumnIndex:   7,
				},
				Rule: oneOfList(
					"More room for improvement",
					"Could do better",
					"Should be helped at home",
					"Good work done, keep it up",
					"Must sit up and learn",
					"Needs remediation",
				),
			},
		},
	)
}

func buildMockStudentsSheet(studentSheetID string) *sheets.Sheet {

	headers := []string{
		"Student Id",
		"Full Name",
		"Class",
		"Gender",
	}

	headerCells := makeHeaderCells(headers)

	query := fmt.Sprintf(
		`=QUERY(IMPORTRANGE("%s","Students!A2:D"),"select Col1, Col2, Col3, Col4 where Col3 = '%s'",0)`,
		studentSheetID,
		escapeGoogleFormulaString("Basic 9"),
	)

	// studentIDFormula := fmt.Sprintf(
	// 	`=ARRAYFORMULA(IMPORTRANGE("%s","Students!A2:A"))`,
	// 	studentSheetID,
	// )

	// fullNameFormula := fmt.Sprintf(
	// 	`=ARRAYFORMULA(IMPORTRANGE("%s","Students!B2:B"))`,
	// 	studentSheetID,
	// )

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: "Students",
		},

		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,

				RowData: []*sheets.RowData{
					{
						Values: headerCells,
					},

					{
						Values: []*sheets.CellData{
							{
								UserEnteredValue: formulaValue(
									query,
								),
							},
							// {
							// 	UserEnteredValue: formulaValue(
							// 		fullNameFormula,
							// 	),
							// },
						},
					},
				},
			},
		},
	}
}

//
// ============================================================
// SUBJECT SHEET
// ============================================================
//

func buildMockSubjectSheet(subject string) *sheets.Sheet {

	headers := mockSubjectHeaders

	headerCells := makeHeaderCells(headers)

	//
	// A = Student ID
	//

	studentIDFormula := `=ARRAYFORMULA(Students!A2:A)`

	//
	// B = Full Name
	//

	fullNameFormula := `=ARRAYFORMULA(Students!B2:B)`

	//
	// D = Grade
	//

	gradeFormula := `=ARRAYFORMULA(IF(C2:C="","",IF(C2:C>89,1,IF(C2:C>79,2,IF(C2:C>69,3,IF(C2:C>=59,4,IF(C2:C>54,5,IF(C2:C>49,6,IF(C2:C>39,7,IF(C2:C>35,8,9))))))))))`

	//
	// E = Position
	//

	positionFormula := `=ARRAYFORMULA(IF(C2:C="","",LET(rank,COUNTIF(C2:C,">"&C2:C)+1,suffix,IF((MOD(rank,100)=11)+(MOD(rank,100)=12)+(MOD(rank,100)=13),"th",CHOOSE(MOD(rank,10)+1,"th","st","nd","rd","th","th","th","th","th","th")),rank&suffix)))`

	//
	// F = Remarks
	//

	remarkFormula := `=ARRAYFORMULA(IF(C2:C="","",IF(C2:C>79,"Highly proficient",IF(C2:C>67,"Proficient",IF(C2:C>53,"Approaching proficiency",IF(C2:C>39,"Developing","Lowest"))))))`

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: subject,
		},

		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,

				RowData: []*sheets.RowData{

					// Header
					{
						Values: headerCells,
					},

					// Formulas
					{
						Values: []*sheets.CellData{

							// A
							{
								UserEnteredValue: formulaValue(
									studentIDFormula,
								),
							},

							// B
							{
								UserEnteredValue: formulaValue(
									fullNameFormula,
								),
							},

							// C = Score
							{
								UserEnteredValue: &sheets.ExtendedValue{},
							},

							// D = Grade
							{
								UserEnteredValue: formulaValue(
									gradeFormula,
								),
							},

							// E = Position
							{
								UserEnteredValue: formulaValue(
									positionFormula,
								),
							},

							// F = Remarks
							{
								UserEnteredValue: formulaValue(
									remarkFormula,
								),
							},
						},
					},
				},
			},
		},
	}
}

//
// ============================================================
// SUMMARY SHEET
// ============================================================
//

func buildMockSummarySheet(subjects []string) *sheets.Sheet {

	headers := []string{
		"Student Id",
		"Full Name",
	}

	headers = append(headers, subjects...)

	headers = append(
		headers,
		"Total",
		"Average",
		"Raw Score",
		"Aggregate",
		"Position",
	)

	headerCells := makeHeaderCells(headers)

	//
	// A = Student ID
	//

	studentIDFormula := `=ARRAYFORMULA(Students!A2:A)`

	//
	// B = Full Name
	//

	fullNameFormula := `=ARRAYFORMULA(Students!B2:B)`

	//
	// Subject score columns.
	//
	// C = Mathematics
	// D = Science
	// ...
	//

	subjectCells := make([]*sheets.CellData, 0, len(subjects))

	for _, subject := range subjects {

		escapedSubject := escapeSheetName(subject)

		formula := fmt.Sprintf(
			`=ARRAYFORMULA('%s'!C2:C)`,
			escapedSubject,
		)

		subjectCells = append(
			subjectCells,
			&sheets.CellData{
				UserEnteredValue: formulaValue(formula),
			},
		)
	}

	//
	// Subject range = C:L for 10 subjects.
	//

	subjectStart := columnLetter(3)
	subjectEnd := columnLetter(2 + len(subjects))

	//
	// Total
	//

	totalFormula := fmt.Sprintf(
		`=ARRAYFORMULA(IF(B2:B="","",BYROW(%s2:%s,LAMBDA(row,SUM(row)))))`,
		subjectStart,
		subjectEnd,
	)

	//
	// Average
	//

	averageFormula := fmt.Sprintf(
		`=ARRAYFORMULA(IF(B2:B="","",BYROW(%s2:%s,LAMBDA(row,AVERAGE(row)))))`,
		subjectStart,
		subjectEnd,
	)

	//
	// Raw Score
	//
	// The mock subjects are scored out of 100, so the
	// average is the normalized raw score.
	//

	rawScoreFormula := `=ARRAYFORMULA(IF(B2:B="","",BYROW(C2:L,LAMBDA(row,AVERAGE(row)))))`

	//
	// Aggregate
	//
	// Convert each subject score to its grade and add the
	// six lowest grades.
	//

	aggregateFormula := `=ARRAYFORMULA(IF(B2:B="","",BYROW(C2:L,LAMBDA(row,SUM(SMALL(IF(row>89,1,IF(row>79,2,IF(row>69,3,IF(row>=59,4,IF(row>54,5,IF(row>49,6,IF(row>39,7,IF(row>35,8,9)))))))),SEQUENCE(6)))))))`

	//
	// Position
	//
	// Lower aggregate is better.
	//

	positionFormula := `=ARRAYFORMULA(IF(B2:B="","",LET(rank,COUNTIF(N2:N,"<"&N2:N)+1,suffix,IF((MOD(rank,100)=11)+(MOD(rank,100)=12)+(MOD(rank,100)=13),"th",CHOOSE(MOD(rank,10)+1,"th","st","nd","rd","th","th","th","th","th","th")),rank&suffix)))`

	summaryRow := make([]*sheets.CellData, 0)

	summaryRow = append(
		summaryRow,

		&sheets.CellData{
			UserEnteredValue: formulaValue(
				studentIDFormula,
			),
		},

		&sheets.CellData{
			UserEnteredValue: formulaValue(
				fullNameFormula,
			),
		},
	)

	summaryRow = append(
		summaryRow,
		subjectCells...,
	)

	summaryRow = append(
		summaryRow,

		// Total
		&sheets.CellData{
			UserEnteredValue: formulaValue(
				totalFormula,
			),
		},

		// Average
		&sheets.CellData{
			UserEnteredValue: formulaValue(
				averageFormula,
			),
		},

		// Raw Score
		&sheets.CellData{
			UserEnteredValue: formulaValue(
				rawScoreFormula,
			),
		},

		// Aggregate
		&sheets.CellData{
			UserEnteredValue: formulaValue(
				aggregateFormula,
			),
		},

		// Position
		&sheets.CellData{
			UserEnteredValue: formulaValue(
				positionFormula,
			),
		},
	)

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: "Summary",
		},

		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,

				RowData: []*sheets.RowData{
					{
						Values: headerCells,
					},
					{
						Values: summaryRow,
					},
				},
			},
		},
	}
}

//
// ============================================================
// REMARKS SHEET
// ============================================================
//

func buildMockRemarksSheet(headers []string) *sheets.Sheet {

	headerCells := makeHeaderCells(headers)

	studentIDFormula := `=ARRAYFORMULA(Students!A2:A)`

	fullNameFormula := `=ARRAYFORMULA(Students!B2:B)`

	return &sheets.Sheet{
		Properties: &sheets.SheetProperties{
			Title: "Remarks",
		},

		Data: []*sheets.GridData{
			{
				StartRow:    0,
				StartColumn: 0,

				RowData: []*sheets.RowData{

					// Header
					{
						Values: headerCells,
					},

					// Student information
					{
						Values: []*sheets.CellData{

							{
								UserEnteredValue: formulaValue(
									studentIDFormula,
								),
							},

							{
								UserEnteredValue: formulaValue(
									fullNameFormula,
								),
							},
						},
					},
				},
			},
		},
	}
}

//
// ============================================================
// FORMAT: STUDENTS
// ============================================================
//

func addMockStudentsRequests(
	requests *[]*sheets.Request,
	sheetID int64,
) {

	// Freeze header.
	*requests = append(
		*requests,
		freezeRows(sheetID, 1),
		freezeColumns(sheetID, 1),
	)

	// Header formatting.
	*requests = append(
		*requests,
		headerFormatRequest(
			sheetID,
			0,
			2,
		),
	)

	// Column widths.
	*requests = append(
		*requests,
		setColumnWidth(sheetID, 0, 1, 130),
		setColumnWidth(sheetID, 1, 2, 220),
	)
}

//
// ============================================================
// FORMAT: SUBJECT
// ============================================================
//

func addMockSubjectRequests(
	requests *[]*sheets.Request,
	sheetID int64,
) {

	// Freeze header and first two columns.
	*requests = append(
		*requests,
		freezeRows(sheetID, 1),
		freezeColumns(sheetID, 2),
	)

	// Header.
	*requests = append(
		*requests,
		headerFormatRequest(
			sheetID,
			0,
			6,
		),
	)

	// Widths.
	*requests = append(
		*requests,

		setColumnWidth(sheetID, 0, 1, 130),
		setColumnWidth(sheetID, 1, 2, 220),
		setColumnWidth(sheetID, 2, 3, 100),
		setColumnWidth(sheetID, 3, 4, 90),
		setColumnWidth(sheetID, 4, 5, 100),
		setColumnWidth(sheetID, 5, 6, 200),
	)

	//
	// Score validation C2:C
	//

	*requests = append(
		*requests,
		&sheets.Request{
			SetDataValidation: &sheets.SetDataValidationRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					EndRowIndex:      1000,
					StartColumnIndex: 2,
					EndColumnIndex:   3,
				},

				Rule: &sheets.DataValidationRule{
					Condition: &sheets.BooleanCondition{
						Type: "NUMBER_BETWEEN",
						Values: []*sheets.ConditionValue{
							{UserEnteredValue: "0"},
							{UserEnteredValue: "100"},
						},
					},
					ShowCustomUi: true,
					Strict:       true,
				},
			},
		},
	)

	//
	// Center numeric columns.
	//

	*requests = append(
		*requests,
		&sheets.Request{
			RepeatCell: &sheets.RepeatCellRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					EndRowIndex:      1000,
					StartColumnIndex: 2,
					EndColumnIndex:   5,
				},

				Cell: &sheets.CellData{
					UserEnteredFormat: &sheets.CellFormat{
						HorizontalAlignment: "CENTER",
					},
				},

				Fields: "userEnteredFormat.horizontalAlignment",
			},
		},
	)

	//
	// Score number format.
	//

	*requests = append(
		*requests,
		numberFormatRequest(
			sheetID,
			1,
			1000,
			2,
			3,
			"0.00",
		),
	)
}

//
// ============================================================
// FORMAT: SUMMARY
// ============================================================
//

func addMockSummaryRequests(
	requests *[]*sheets.Request,
	sheetID int64,
	subjectCount int64,
) {

	totalColumns := 2 + subjectCount + 5

	//
	// Freeze.
	//

	*requests = append(
		*requests,
		freezeRows(sheetID, 1),
		freezeColumns(sheetID, 2),
	)

	//
	// Header.
	//

	*requests = append(
		*requests,
		headerFormatRequest(
			sheetID,
			0,
			totalColumns,
		),
	)

	//
	// Student ID.
	//

	*requests = append(
		*requests,
		setColumnWidth(sheetID, 0, 1, 130),
	)

	//
	// Full name.
	//

	*requests = append(
		*requests,
		setColumnWidth(sheetID, 1, 2, 220),
	)

	//
	// Subjects.
	//

	for i := int64(0); i < subjectCount; i++ {

		column := 2 + i

		*requests = append(
			*requests,
			setColumnWidth(
				sheetID,
				column,
				column+1,
				110,
			),
		)
	}

	//
	// Total, Average, Raw Score, Aggregate, Position.
	//

	summaryStart := 2 + subjectCount

	for i := int64(0); i < 5; i++ {

		*requests = append(
			*requests,
			setColumnWidth(
				sheetID,
				summaryStart+i,
				summaryStart+i+1,
				110,
			),
		)
	}

	//
	// Center score/summary columns.
	//

	*requests = append(
		*requests,
		&sheets.Request{
			RepeatCell: &sheets.RepeatCellRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    1,
					EndRowIndex:      1000,
					StartColumnIndex: 2,
					EndColumnIndex:   totalColumns,
				},

				Cell: &sheets.CellData{
					UserEnteredFormat: &sheets.CellFormat{
						HorizontalAlignment: "CENTER",
					},
				},

				Fields: "userEnteredFormat.horizontalAlignment",
			},
		},
	)

	//
	// Decimal format.
	//

	*requests = append(
		*requests,
		numberFormatRequest(
			sheetID,
			1,
			1000,
			2,
			2+subjectCount+3,
			"0.00",
		),
	)
}

//
// ============================================================
// FORMAT: REMARKS
// ============================================================
//

func addMockRemarksRequests(
	requests *[]*sheets.Request,
	sheetID int64,
) {

	//
	// Freeze.
	//

	*requests = append(
		*requests,
		freezeRows(sheetID, 1),
		freezeColumns(sheetID, 2),
	)

	//
	// Header.
	//

	*requests = append(
		*requests,
		headerFormatRequest(
			sheetID,
			0,
			7,
		),
	)

	//
	// Widths.
	//

	*requests = append(
		*requests,

		setColumnWidth(sheetID, 0, 1, 130),
		setColumnWidth(sheetID, 1, 2, 220),
		setColumnWidth(sheetID, 2, 3, 150),
		setColumnWidth(sheetID, 3, 4, 180),
		setColumnWidth(sheetID, 4, 5, 120),
		setColumnWidth(sheetID, 5, 6, 130),
		setColumnWidth(sheetID, 6, 7, 260),
	)

	//
	// Conduct dropdown.
	//

	*requests = append(
		*requests,
		mockDropdownRequest(
			sheetID,
			2,
			3,
			[]string{
				"Respectful",
				"Well-behaved",
				"Trustworthy",
				"Calm",
				"Reliable",
				"Humble",
				"Dependable",
				"Satisfactory",
			},
		),
	)

	//
	// Interest dropdown.
	//

	*requests = append(
		*requests,
		mockDropdownRequest(
			sheetID,
			3,
			4,
			[]string{
				"Games/Sports",
				"Reading",
				"Drawing",
				"Dancing",
				"Singing",
				"Class work",
				"Learning new things",
				"Leadership roles",
				"Computing",
				"Social studies",
				"English",
				"Mathematics",
				"Science",
				"Career technology",
				"Creative Arts",
				"Dangme",
				"RME",
			},
		),
	)

	//
	// Promotion dropdown.
	//

	*requests = append(
		*requests,
		mockDropdownRequest(
			sheetID,
			5,
			6,
			[]string{
				"Promoted",
				"On probation",
				"Repeated",
			},
		),
	)

	//
	// Remarks dropdown.
	//

	*requests = append(
		*requests,
		mockDropdownRequest(
			sheetID,
			6,
			7,
			[]string{
				"More room for improvement",
				"Could do better",
				"Should be helped at home",
				"Good work done, keep it up",
				"Must sit up and learn",
				"Needs remediation",
			},
		),
	)
}

//
// ============================================================
// GENERIC HELPERS
// ============================================================
//

func formulaValue(formula string) *sheets.ExtendedValue {

	f := formula

	return &sheets.ExtendedValue{
		FormulaValue: &f,
	}
}

func makeHeaderCells(headers []string) []*sheets.CellData {
	cells := make([]*sheets.CellData, 0, len(headers))

	for _, header := range headers {
		cells = append(
			cells,
			&sheets.CellData{
				UserEnteredValue: stringValue(header),

				UserEnteredFormat: &sheets.CellFormat{
					TextFormat: &sheets.TextFormat{
						Bold: true,
					},

					HorizontalAlignment: "CENTER",
					VerticalAlignment:   "MIDDLE",
					WrapStrategy:        "WRAP",
				},
			},
		)
	}

	return cells
}

func headerFormatRequest(
	sheetID int64,
	startColumn int64,
	endColumn int64,
) *sheets.Request {

	return &sheets.Request{
		RepeatCell: &sheets.RepeatCellRequest{

			Range: &sheets.GridRange{
				SheetId:          sheetID,
				StartRowIndex:    0,
				EndRowIndex:      1,
				StartColumnIndex: startColumn,
				EndColumnIndex:   endColumn,
			},

			Cell: &sheets.CellData{
				UserEnteredFormat: &sheets.CellFormat{
					TextFormat: &sheets.TextFormat{
						Bold: true,
					},

					HorizontalAlignment: "CENTER",
					VerticalAlignment:   "MIDDLE",
					WrapStrategy:        "WRAP",
				},
			},

			Fields: "userEnteredFormat",
		},
	}
}

func freezeRows(
	sheetID int64,
	rows int64,
) *sheets.Request {

	return &sheets.Request{
		UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{

			Properties: &sheets.SheetProperties{
				SheetId: sheetID,

				GridProperties: &sheets.GridProperties{
					FrozenRowCount: rows,
				},
			},

			Fields: "gridProperties.frozenRowCount",
		},
	}
}

func freezeColumns(
	sheetID int64,
	columns int64,
) *sheets.Request {

	return &sheets.Request{
		UpdateSheetProperties: &sheets.UpdateSheetPropertiesRequest{

			Properties: &sheets.SheetProperties{
				SheetId: sheetID,

				GridProperties: &sheets.GridProperties{
					FrozenColumnCount: columns,
				},
			},

			Fields: "gridProperties.frozenColumnCount",
		},
	}
}

func setColumnWidth(
	sheetID int64,
	startColumn int64,
	endColumn int64,
	width int64,
) *sheets.Request {

	return &sheets.Request{
		UpdateDimensionProperties: &sheets.UpdateDimensionPropertiesRequest{

			Range: &sheets.DimensionRange{
				SheetId:    sheetID,
				Dimension:  "COLUMNS",
				StartIndex: startColumn,
				EndIndex:   endColumn,
			},

			Properties: &sheets.DimensionProperties{
				PixelSize: width,
			},

			Fields: "pixelSize",
		},
	}
}

func numberFormatRequest(
	sheetID int64,
	startRow int64,
	endRow int64,
	startColumn int64,
	endColumn int64,
	pattern string,
) *sheets.Request {

	return &sheets.Request{
		RepeatCell: &sheets.RepeatCellRequest{

			Range: &sheets.GridRange{
				SheetId:          sheetID,
				StartRowIndex:    startRow,
				EndRowIndex:      endRow,
				StartColumnIndex: startColumn,
				EndColumnIndex:   endColumn,
			},

			Cell: &sheets.CellData{
				UserEnteredFormat: &sheets.CellFormat{
					NumberFormat: &sheets.NumberFormat{
						Type:    "NUMBER",
						Pattern: pattern,
					},
				},
			},

			Fields: "userEnteredFormat.numberFormat",
		},
	}
}

func mockDropdownRequest(
	sheetID int64,
	startColumn int64,
	endColumn int64,
	values []string,
) *sheets.Request {

	conditionValues := make(
		[]*sheets.ConditionValue,
		0,
		len(values),
	)

	for _, value := range values {

		conditionValues = append(
			conditionValues,
			&sheets.ConditionValue{
				UserEnteredValue: value,
			},
		)
	}

	return &sheets.Request{
		SetDataValidation: &sheets.SetDataValidationRequest{

			Range: &sheets.GridRange{
				SheetId:          sheetID,
				StartRowIndex:    1,
				EndRowIndex:      1000,
				StartColumnIndex: startColumn,
				EndColumnIndex:   endColumn,
			},

			Rule: &sheets.DataValidationRule{
				Condition: &sheets.BooleanCondition{
					Type:   "ONE_OF_LIST",
					Values: conditionValues,
				},

				ShowCustomUi: true,
				Strict:       false,
			},
		},
	}
}

func containsMockSubject(
	name string,
) bool {

	for _, subject := range mockSubjects {

		if subject == name {
			return true
		}
	}

	return false
}

func escapeSheetName(
	name string,
) string {

	return strings.ReplaceAll(
		name,
		"'",
		"''",
	)
}

//
// ============================================================
// COLUMN LETTER
// ============================================================
//

func columnLetter(column int) string {

	if column <= 0 {
		return ""
	}

	result := ""

	for column > 0 {

		column--

		result = string(
			rune('A'+(column%26)),
		) + result

		column /= 26
	}

	return result
}
