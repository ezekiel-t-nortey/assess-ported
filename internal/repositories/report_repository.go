package repositories

import (
	"database/sql"
	"fmt"

	"assess/internal/domain"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{
		db: db,
	}
}

// GetResults retrieves result records using the supplied filters.
func (r *ReportRepository) GetResults(filters domain.ReportFilters) ([]domain.Result, error) {

	query := `
		SELECT
			studentId,
			fullName,
			gender,
			subject,
			_class,
			term,
			academicYear,
			test1,
			groupWork,
			test2,
			project,
			subTotal,
			classScore,
			exam,
			examScore,
			total,
			grade,
			position,
			remarks
		FROM results
		WHERE term = ?
		AND academicYear = ?
	`

	args := []interface{}{
		filters.Term,
		filters.AcademicYear,
	}

	if filters.Class != "" {
		query += ` AND _class = ?`
		args = append(args, filters.Class)
	}

	if filters.Subject != "" {
		query += ` AND subject = ?`
		args = append(args, filters.Subject)
	}

	query += ` ORDER BY _class, subject, total DESC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query report results: %w", err)
	}
	defer rows.Close()

	var results []domain.Result

	for rows.Next() {
		var result domain.Result

		err := rows.Scan(
			&result.StudentID,
			&result.FullName,
			&result.Gender,
			&result.Subject,
			&result.Class,
			&result.Term,
			&result.AcademicYear,
			&result.Test1,
			&result.GroupWork,
			&result.Test2,
			&result.Project,
			&result.SubTotal,
			&result.ClassScore,
			&result.Exam,
			&result.ExamScore,
			&result.Total,
			&result.Grade,
			&result.Position,
			&result.Remarks,
		)

		if err != nil {
			return nil, fmt.Errorf("scan report result: %w", err)
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate report results: %w", err)
	}

	return results, nil
}

// GetClasses retrieves classes with results for a particular term.
func (r *ReportRepository) GetClasses(term string, academicYear string) ([]string, error) {

	query := `
		SELECT DISTINCT _class
		FROM results
		WHERE term = ?
		AND academicYear = ?
		AND _class != ''
		ORDER BY _class
	`

	rows, err := r.db.Query(query, term, academicYear)
	if err != nil {
		return nil, fmt.Errorf("query report classes: %w", err)
	}
	defer rows.Close()

	var classes []string

	for rows.Next() {
		var class string

		if err := rows.Scan(&class); err != nil {
			return nil, err
		}

		classes = append(classes, class)
	}

	return classes, rows.Err()
}

// GetSubjects retrieves subjects with results for a particular class.
func (r *ReportRepository) GetSubjects(term string, academicYear string, class string) ([]string, error) {

	query := `
		SELECT DISTINCT subject
		FROM results
		WHERE term = ?
		AND academicYear = ?
		AND _class = ?
		AND subject != ''
		ORDER BY subject
	`

	rows, err := r.db.Query(query, term, academicYear, class)
	if err != nil {
		return nil, fmt.Errorf("query report subjects: %w", err)
	}
	defer rows.Close()

	var subjects []string

	for rows.Next() {
		var subject string

		if err := rows.Scan(&subject); err != nil {
			return nil, err
		}

		subjects = append(subjects, subject)
	}

	return subjects, rows.Err()
}
