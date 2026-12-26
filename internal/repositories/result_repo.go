package repositories

import (
	"assess/internal/domain"
	// "assess/internal/services"
	"database/sql"
	"fmt"
)

type ResultRepository struct {
	db        *sql.DB
	syncQueue *SyncQueueRepository
}

type ResultFilters struct {
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`
	Class        string `json:"_class"`
}

type MockResultFilters struct {
	MockNumber   int    `json:"mockNumber"`
	AcademicYear string `json:"academicYear"`
}

type ResultResonseData struct {
	Results []domain.Result `json:"results,omitempty"`
	Remarks []domain.Remark `json:"remarks,omitempty"`
}

func NewResultRepository(db *sql.DB, syncQueue *SyncQueueRepository) *ResultRepository {
	return &ResultRepository{
		db:        db,
		syncQueue: syncQueue,
	}
}

// Insert Operations-----------------------------------
func (r *ResultRepository) UpsertMany(results []domain.Result) error {

	if len(results) == 0 {
		return nil
	}

	tx, err := r.db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	stmt, err := tx.Prepare(`
        INSERT INTO results
        (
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
        )
        VALUES
        (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

        ON CONFLICT(
            studentId,
            subject,
            term,
            academicYear
        )
        DO UPDATE SET

            fullName = excluded.fullName,
            gender = excluded.gender,

            _class = excluded._class,

            test1 = excluded.test1,
            groupWork = excluded.groupWork,
            test2 = excluded.test2,
            project = excluded.project,

            subTotal = excluded.subTotal,
            classScore = excluded.classScore,

            exam = excluded.exam,
            examScore = excluded.examScore,

            total = excluded.total,

            grade = excluded.grade,
            position = excluded.position,
            remarks = excluded.remarks
    `)

	if err != nil {
		return err
	}

	defer stmt.Close()

	for _, result := range results {

		_, err := stmt.Exec(
			result.StudentID,
			result.FullName,
			result.Gender,
			result.Subject,
			result.Class,
			result.Term,
			result.AcademicYear,

			result.Test1,
			result.GroupWork,
			result.Test2,
			result.Project,

			result.SubTotal,
			result.ClassScore,

			result.Exam,
			result.ExamScore,

			result.Total,

			result.Grade,
			result.Position,
			result.Remarks,
		)

		if err != nil {
			return fmt.Errorf(
				"upsert result %s/%s: %w",
				result.StudentID,
				result.Subject,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// Queue only after successful DB transaction.
	for _, result := range results {

		err := r.syncQueue.Enqueue(
			domain.SyncJob{
				Entity: "result",

				EntityID: fmt.Sprintf(
					"%s|%s|%s",
					result.StudentID,
					result.Subject,
					result.Term,
				),

				Action: "sync",
			},
			result,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func (r *ResultRepository) UpsertRemarks(remarks []domain.Remark) error {

	if len(remarks) == 0 {
		return nil
	}

	tx, err := r.db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	stmt, err := tx.Prepare(`
        INSERT INTO remarks
        (
            studentId,
            fullName,
            _class,
            year,
            term,
            vacationDate,
            reopeningDate,
            conduct,
            interest,
            attendance,
            remarks,
            promoted,
            tution,
            feeding
        )
        VALUES
        (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

        ON CONFLICT(
            studentId,
            _class,
            year,
            term
        )
        DO UPDATE SET

            conduct = excluded.conduct,
            interest = excluded.interest,
            attendance = excluded.attendance,
            remarks = excluded.remarks,
            promoted = excluded.promoted,
            tution = excluded.tution,
            feeding = excluded.feeding
    `)

	if err != nil {
		return err
	}

	defer stmt.Close()

	for _, remark := range remarks {

		_, err := stmt.Exec(
			remark.StudentID,
			remark.FullName,
			remark.Class,
			remark.Year,
			remark.Term,
			remark.VacationDate,
			remark.ReopeningDate,
			remark.Conduct,
			remark.Interest,
			remark.Attendance,
			remark.Remarks,
			remark.Promoted,
			remark.Tution,
			remark.Feeding,
		)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ResultRepository) UpsertMockMany(results []domain.MockResult) error {

	tx, err := r.db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	stmt, err := tx.Prepare(`
        INSERT INTO mock_results
        (
            studentId,
            fullName,
            mockNumber,
			academicYear,
            subject,
            score,
            grade,
            position,
            remarks,
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)

        ON CONFLICT(
            studentId,
            mockNumber,
            subject,
            academicYear
        )
        DO UPDATE SET

            score = excluded.score,
            grade = excluded.grade,
            position = excluded.position,
            remarks = excluded.remarks
    `)

	if err != nil {
		return err
	}

	defer stmt.Close()

	for _, result := range results {

		if _, err := stmt.Exec(
			result.StudentID,
			result.FullName,
			result.MockNumber,
			result.AcademicYear,
			result.Subject,
			result.Score,
			result.Grade,
			result.Position,
			result.Remarks,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SyncClassResults replaces the cached results for a specific
// class, term, and academic year with the latest Google Sheets data.
func (r *ResultRepository) SyncClassResults(filters ResultFilters, results []domain.Result) error {

	// Validate filters to prevent accidentally deleting
	// results belonging to other classes or academic periods.
	if filters.Class == "" {
		return fmt.Errorf("class is required for result synchronization")
	}

	if filters.Term == "" {
		return fmt.Errorf("term is required for result synchronization")
	}

	if filters.AcademicYear == "" {
		return fmt.Errorf("academic year is required for result synchronization")
	}

	// Do not delete existing results when Google Sheets
	// unexpectedly returns an empty dataset.
	if len(results) == 0 {
		return fmt.Errorf(
			"no results returned for %s, %s, %s; existing results were not modified",
			filters.Class,
			filters.Term,
			filters.AcademicYear,
		)
	}

	// Validate that every result belongs to the requested dataset.
	for _, result := range results {

		if result.StudentID == "" {
			return fmt.Errorf("result contains an empty student ID")
		}

		if result.Subject == "" {
			return fmt.Errorf(
				"result for student %s has an empty subject",
				result.StudentID,
			)
		}

		if result.Class != filters.Class ||
			result.Term != filters.Term ||
			result.AcademicYear != filters.AcademicYear {

			return fmt.Errorf(
				"result for student %s does not match the requested class, term, and academic year",
				result.StudentID,
			)
		}
	}

	// Begin transaction.
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin result synchronization: %w", err)
	}

	defer tx.Rollback()

	// Verify that all students exist locally before deleting
	// the existing results. This is necessary because the results
	// table has a foreign key referencing the students table.
	for _, result := range results {

		var exists int

		err := tx.QueryRow(
			`SELECT 1 FROM students WHERE student_id = ?`,
			result.StudentID,
		).Scan(&exists)

		if err != nil {

			if err == sql.ErrNoRows {
				return fmt.Errorf(
					"student %s (%s) does not exist in the local students table; synchronize students first",
					result.StudentID,
					result.FullName,
				)
			}

			return fmt.Errorf(
				"verify student %s: %w",
				result.StudentID,
				err,
			)
		}
	}

	// Remove the previously cached results for this specific
	// class, term, and academic year.
	_, err = tx.Exec(`
		DELETE FROM results
		WHERE _class = ?
		AND term = ?
		AND academicYear = ?
	`,
		filters.Class,
		filters.Term,
		filters.AcademicYear,
	)

	if err != nil {
		return fmt.Errorf("delete previous class results: %w", err)
	}

	// Insert the newly fetched results.
	// The ON CONFLICT clause matches your existing database
	// uniqueness constraint.
	stmt, err := tx.Prepare(`
		INSERT INTO results
		(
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
		)
		VALUES
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

		ON CONFLICT(
			studentId,
			subject,
			term,
			academicYear
		)
		DO UPDATE SET

			fullName = excluded.fullName,
			gender = excluded.gender,
			_class = excluded._class,

			test1 = excluded.test1,
			groupWork = excluded.groupWork,
			test2 = excluded.test2,
			project = excluded.project,

			subTotal = excluded.subTotal,
			classScore = excluded.classScore,

			exam = excluded.exam,
			examScore = excluded.examScore,

			total = excluded.total,

			grade = excluded.grade,
			position = excluded.position,
			remarks = excluded.remarks
	`)

	if err != nil {
		return fmt.Errorf("prepare result insert statement: %w", err)
	}

	defer stmt.Close()

	for _, result := range results {

		_, err := stmt.Exec(
			result.StudentID,
			result.FullName,
			result.Gender,
			result.Subject,
			result.Class,
			result.Term,
			result.AcademicYear,

			result.Test1,
			result.GroupWork,
			result.Test2,
			result.Project,

			result.SubTotal,
			result.ClassScore,

			result.Exam,
			result.ExamScore,

			result.Total,

			result.Grade,
			result.Position,
			result.Remarks,
		)

		if err != nil {
			return fmt.Errorf(
				"save result for student %s, subject %s: %w",
				result.StudentID,
				result.Subject,
				err,
			)
		}
	}

	// Commit the transaction only after every result is saved.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit result synchronization: %w", err)
	}

	return nil
}

// Get Operations-----------------------------------

func (r *ResultRepository) Find(filters ResultFilters) ([]domain.Result, error) {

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

        WHERE 1 = 1
    `

	args := make([]any, 0)

	if filters.Term != "" {
		query += ` AND term = ?`
		args = append(args, filters.Term)
	}

	if filters.AcademicYear != "" {
		query += ` AND academicYear = ?`
		args = append(args, filters.AcademicYear)
	}

	if filters.Class != "" {
		query += ` AND _class = ?`
		args = append(args, filters.Class)
	}

	query += `
        ORDER BY fullName ASC, subject ASC
    `

	rows, err := r.db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []domain.Result

	for rows.Next() {

		var result domain.Result

		if err := rows.Scan(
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
		); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, rows.Err()
}

func (r *ResultRepository) FindMock(filters MockResultFilters) ([]domain.MockResult, error) {

	query := `
        SELECT
            studentId,
            fullName,
            mockNumber,
            subject,
            score,
            grade,
            position,
            remarks,
            academicYear
        FROM mock_results
        WHERE 1 = 1
    `

	args := []any{}

	if filters.MockNumber > 0 {
		query += ` AND mockNumber = ?`
		args = append(args, filters.MockNumber)
	}

	if filters.AcademicYear != "" {
		query += ` AND academicYear = ?`
		args = append(args, filters.AcademicYear)
	}

	query += ` ORDER BY fullName ASC`

	rows, err := r.db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []domain.MockResult

	for rows.Next() {

		var result domain.MockResult

		if err := rows.Scan(
			&result.StudentID,
			&result.FullName,
			&result.MockNumber,
			&result.Subject,
			&result.Score,
			&result.Grade,
			&result.Position,
			&result.Remarks,
			&result.AcademicYear,
		); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, rows.Err()
}
func (r *ResultRepository) FIndClassResults(filters ResultFilters) (ResultResonseData, error) {
	results, err := r.Find(filters)
	if err != nil {
		return ResultResonseData{}, err
	}

	remarks, err := r.FindRemarks(filters)
	if err != nil {
		return ResultResonseData{}, err
	}

	return ResultResonseData{
		Results: results,
		Remarks: remarks,
	}, nil

}

func (r *ResultRepository) FindResultById(studentId string) ([]domain.Result, error) {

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
			WHERE studentId = ?
			ORDER BY subject ASC
	`

	rows, err := r.db.Query(query, studentId)

	if err != nil {

		return nil, err
	}

	defer rows.Close()

	var results []domain.Result

	for rows.Next() {

		var result domain.Result

		if err := rows.Scan(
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
		); err != nil {

			return nil, err
		}

		results = append(results, result)
	}

	return results, rows.Err()

}

func (r *ResultRepository) FindMockById(studentId string) ([]domain.MockResult, error) {

	query := `
		SELECT
			studentId,
			fullName,
			mockNumber,
			subject,
			score,
			grade,
			position,
			remarks,
			academicYear
		FROM mock_results
		WHERE studentId = ?
		ORDER BY mockNumber ASC, subject ASC
	`

	rows, err := r.db.Query(query, studentId)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []domain.MockResult

	for rows.Next() {

		var result domain.MockResult

		if err := rows.Scan(
			&result.StudentID,
			&result.FullName,
			&result.MockNumber,
			&result.Subject,
			&result.Score,
			&result.Grade,
			&result.Position,
			&result.Remarks,
			&result.AcademicYear,
		); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, rows.Err()
}

func (r *ResultRepository) FindRemarks(filters ResultFilters) ([]domain.Remark, error) {

	query := `
		SELECT
			studentId,
			fullName,
			_class,
			year,
			term,
			vacationDate,
			reopeningDate,
			conduct,
			interest,
			attendance,
			remarks,
			promoted,
			tution,
			feeding
		FROM remarks
		WHERE 1 = 1
	`

	args := []any{}

	if filters.Term != "" {
		query += ` AND term = ?`
		args = append(args, filters.Term)
	}

	if filters.AcademicYear != "" {
		query += ` AND year = ?`
		args = append(args, filters.AcademicYear)
	}

	if filters.Class != "" {
		query += ` AND _class = ?`
		args = append(args, filters.Class)
	}

	query += ` ORDER BY fullName ASC`

	rows, err := r.db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var remarks []domain.Remark

	for rows.Next() {

		var remark domain.Remark

		if err := rows.Scan(
			&remark.StudentID,
			&remark.FullName,
			&remark.Class,
			&remark.Year,
			&remark.Term,
			&remark.VacationDate,
			&remark.ReopeningDate,
			&remark.Conduct,
			&remark.Interest,
			&remark.Attendance,
			&remark.Remarks,
			&remark.Promoted,
			&remark.Tution,
			&remark.Feeding,
		); err != nil {
			return nil, err
		}

		remarks = append(remarks, remark)
	}

	return remarks, rows.Err()
}

func (r *ResultRepository) FindRemarksByStudentID(studentID string) ([]domain.Remark, error) {

	query := `
		SELECT
			studentId,
			fullName,
			_class,
			year,
			term,
			vacationDate,
			reopeningDate,
			conduct,
			interest,
			attendance,
			remarks,
			promoted,
			tution,
			feeding
		FROM remarks
		WHERE studentId = ?
		ORDER BY year ASC, term ASC
	`

	rows, err := r.db.Query(query, studentID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var remarks []domain.Remark

	for rows.Next() {
		var remark domain.Remark

		if err := rows.Scan(
			&remark.StudentID,
			&remark.FullName,
			&remark.Class,
			&remark.Year,
			&remark.Term,
			&remark.VacationDate,
			&remark.ReopeningDate,
			&remark.Conduct,
			&remark.Interest,
			&remark.Attendance,
			&remark.Remarks,
			&remark.Promoted,
			&remark.Tution,
			&remark.Feeding,
		); err != nil {
			return nil, err
		}

		remarks = append(remarks, remark)
	}

	return remarks, rows.Err()
}
