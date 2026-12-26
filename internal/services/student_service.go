package services

import (
	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2" // Add this line to import the excelize package
)

type StudentService struct {
	repository     *repositories.StudentRepository
	gatewayFactory *google.GatewayFactory
}
type ImportStudentsResult struct {
	Imported int `json:"imported"`
}

func NewStudentService(
	repository *repositories.StudentRepository,
	gatewayFactory *google.GatewayFactory,

) *StudentService {
	return &StudentService{
		repository:     repository,
		gatewayFactory: gatewayFactory,
	}
}

func (s *StudentService) CreateStudent(input domain.StudentInput) (string, error) {
	// fmt.Println("Creating student:", input)
	return s.repository.AddOne(input)
}

func (s *StudentService) GetStudents() ([]domain.Student, error) {
	return s.repository.GetAll()
}

func (s *StudentService) UpdateStudent(input domain.StudentInput) (string, error) {
	return s.repository.UpdateOne(input)
}

func (s *StudentService) UpdateStudents(input []domain.StudentInput) (string, error) {
	return s.repository.UpdateMany(input)
}

func (s *StudentService) DeleteStudent(student domain.StudentInput) (string, error) {
	return s.repository.DeleteOne(student)
}

func (s *StudentService) DeleteStudents(students []domain.StudentInput) (string, error) {
	return s.repository.DeleteMany(students)
}

// func (s *StudentService) ImportStudents() error {

// 	if s.gatewayFactory == nil {
// 		return fmt.Errorf(
// 			"Google gateway is not initialized",
// 		)
// 	}

// 	rawGateway, err := s.gatewayFactory.Create("student")
// 	if err != nil {
// 		return err
// 	}

// 	gateway, ok := rawGateway.(*google.StudentGateway)
// 	if !ok {
// 		return fmt.Errorf("invalid student gateway")
// 	}

// 	students, err := gateway.ReadStudents()
// 	if err != nil {
// 		return fmt.Errorf(
// 			"read students from Google: %w",
// 			err,
// 		)
// 	}

// 	for _, student := range students {

// 		_, err := s.repository.AddOne(
// 			domain.StudentInput{
// 				StudentID: student.StudentID,
// 				FullName:  student.FullName,
// 				Class:     student.Class,
// 			},
// 		)

// 		if err != nil {
// 			return fmt.Errorf(
// 				"save student %s: %w",
// 				student.StudentID,
// 				err,
// 			)
// 		}
// 	}

// 	return nil
// }

func (s *StudentService) ImportStudentsFromGoogle() error {

	if s.gatewayFactory == nil {
		return fmt.Errorf(
			"Google gateway is not initialized",
		)
	}

	rawGateway, err := s.gatewayFactory.Create("student")
	if err != nil {
		return err
	}

	gateway, ok := rawGateway.(*google.StudentGateway)
	if !ok {
		return fmt.Errorf(
			"invalid student gateway",
		)
	}

	students, err := gateway.ReadStudents()
	if err != nil {
		return fmt.Errorf(
			"read students from Google: %w",
			err,
		)
	}

	for _, student := range students {

		existing, err := s.repository.FindByID(
			student.StudentID,
		)

		if err != nil {
			return fmt.Errorf(
				"check student %s: %w",
				student.StudentID,
				err,
			)
		}

		input := domain.StudentInput{
			StudentID: student.StudentID,
			FullName:  student.FullName,
			Class:     student.Class,
			Gender:    student.Gender,
		}

		if existing == nil {
			_, err = s.repository.AddOne(input)
		} else {
			_, err = s.repository.UpdateOne(input)
		}

		if err != nil {
			return fmt.Errorf(
				"save student %s: %w",
				student.StudentID,
				err,
			)
		}
	}

	return nil
}

func (s *StudentService) ImportStudentsFromExcel(filePath string) (*ImportStudentsResult, error) {

	// 1. Check internet connection first.
	// if !s.network.IsOnline() {
	// 	return nil, fmt.Errorf(
	// 		"batch import cannot be performed while offline",
	// 	)
	// }

	// 2. Open Excel workbook.
	file, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to open Excel file: %w",
			err,
		)
	}
	defer file.Close()

	// 3. Get the first worksheet.
	sheets := file.GetSheetList()

	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel file contains no worksheets")
	}

	sheetName := sheets[0]

	// 4. Read all rows.
	rows, err := file.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to read worksheet: %w",
			err,
		)
	}

	if len(rows) < 2 {
		return &ImportStudentsResult{
			Imported: 0,
		}, nil
	}

	// 5. Convert Excel rows to students.
	students := make([]domain.StudentInput, 0, len(rows)-1)

	headers := rows[0]

	headerIndex := make(map[string]int)

	for i, header := range headers {
		headerIndex[normalizeHeader(header)] = i
	}

	for _, row := range rows[1:] {
		student := domain.StudentInput{
			FullName: getExcelValue(
				row,
				headerIndex,
				"fullname",
				"full_name",
				"fullname",
				"name",
			),
			Class: getExcelValue(
				row,
				headerIndex,
				"class",
			),
			Gender: getExcelValue(
				row,
				headerIndex,
				"gender",
			),
		}

		// Ignore completely empty rows.
		if student.FullName == "" &&
			student.Class == "" &&
			student.Gender == "" {
			continue
		}

		students = append(students, student)
	}

	// 6. Import into local repository.
	count, err := s.PushToRepo(students)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to import students: %w",
			err,
		)
	}

	// res, err := s.repository.

	// 7. Try to synchronize imported records.
	// if err := s.syncService.TrySync(); err != nil {
	// 	// The import itself succeeded. Therefore, don't
	// 	// report the whole operation as failed just because
	// 	// synchronization failed.
	// 	return &ImportStudentsResult{
	// 		Imported: count,
	// 	}, fmt.Errorf(
	// 		"students imported successfully, but synchronization failed: %w",
	// 		err,
	// 	)
	// }

	return &ImportStudentsResult{
		Imported: count,
	}, nil
}

func (s *StudentService) PushToRepo(input []domain.StudentInput) (int, error) {
	if len(input) == 0 {
		return 0, nil
	}

	var newStudents []domain.StudentInput
	var existingStudents []domain.StudentInput

	// Separate new students from existing students.
	for _, student := range input {
		if strings.TrimSpace(student.FullName) == "" {
			continue
		}

		if student.StudentID == "" {
			newStudents = append(newStudents, student)
			continue
		}

		existing, err := s.repository.FindByID(student.StudentID)
		if err != nil {
			return 0, fmt.Errorf(
				"check student %s: %w",
				student.StudentID,
				err,
			)
		}

		if existing == nil {
			newStudents = append(newStudents, student)
		} else {
			existingStudents = append(existingStudents, student)
		}
	}

	count := 0

	// Insert all new students in bulk.
	if len(newStudents) > 0 {
		_, err := s.repository.AddMany(newStudents)
		if err != nil {
			return count, fmt.Errorf(
				"add imported students: %w",
				err,
			)
		}

		count += len(newStudents)
	}

	// Update all existing students in bulk.
	if len(existingStudents) > 0 {
		_, err := s.repository.UpdateMany(existingStudents)
		if err != nil {
			return count, fmt.Errorf(
				"update imported students: %w",
				err,
			)
		}

		count += len(existingStudents)
	}

	return count, nil
}

func normalizeHeader(header string) string {
	return strings.ToLower(
		strings.TrimSpace(header),
	)
}

func getExcelValue(row []string, headers map[string]int, names ...string) string {

	for _, name := range names {
		index, exists := headers[name]

		if !exists {
			continue
		}

		if index >= len(row) {
			continue
		}

		value := strings.TrimSpace(row[index])

		if value != "" {
			return value
		}
	}

	return ""
}
