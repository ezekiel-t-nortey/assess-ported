package repositories

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"assess/internal/domain"
)

type SchoolStore interface {
	GetSchoolName() string
}

type StudentRepository struct {
	db        *sql.DB
	syncQueue *SyncQueueRepository
	store     SchoolStore
}

func NewStudentRepository(db *sql.DB, syncQueue *SyncQueueRepository, store SchoolStore) *StudentRepository {

	return &StudentRepository{
		db:        db,
		syncQueue: syncQueue,
		store:     store,
	}
}

func (r *StudentRepository) schoolInitials() string {

	name := r.store.GetSchoolName()

	if strings.TrimSpace(name) == "" {
		return "SCH"
	}

	// Same basic behavior as the JS version:
	// remove punctuation and generate initials.
	re := regexp.MustCompile(`[^A-Za-z\s]+`)
	name = re.ReplaceAllString(name, "")
	name = strings.TrimSpace(name)

	if name == "" {
		return "SCH"
	}

	words := strings.Fields(name)

	var initials strings.Builder

	for _, word := range words {
		initials.WriteString(
			strings.ToUpper(string(word[0])),
		)
	}

	if initials.Len() == 0 {
		return "SCH"
	}

	return initials.String()
}

func (r *StudentRepository) GenerateStudentID() (string, error) {
	initials := r.schoolInitials()

	var maxID sql.NullInt64

	err := r.db.QueryRow(`
		SELECT MAX(
			CAST(SUBSTR(student_id, LENGTH(?) + 2) AS INTEGER)
		)
		FROM students
		WHERE student_id GLOB ?
	`,
		initials,
		initials+"-[0-9]*",
	).Scan(&maxID)

	if err != nil {
		return "", fmt.Errorf("find highest student ID: %w", err)
	}

	next := int64(1)
	if maxID.Valid {
		next = maxID.Int64 + 1
	}

	return fmt.Sprintf("%s-%04d", initials, next), nil
}

func (r *StudentRepository) GetAll() ([]domain.Student, error) {

	rows, err := r.db.Query(`
        SELECT
            student_id,
            full_name,
            class,
            gender,
            created_at,
            updated_at
        FROM students
        ORDER BY full_name ASC
    `)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var students []domain.Student

	for rows.Next() {

		var s domain.Student

		if err := rows.Scan(
			&s.StudentID,
			&s.FullName,
			&s.Class,
			&s.Gender,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}

		students = append(students, s)
	}

	// fmt.Println("Retrieved students:", students)

	return students, rows.Err()
}

func (r *StudentRepository) FindByID(studentID string) (*domain.Student, error) {

	var s domain.Student

	err := r.db.QueryRow(`
        SELECT
            student_id,
            full_name,
            class,
            gender,
            created_at,
            updated_at
        FROM students
        WHERE student_id = ?
    `,
		studentID,
	).Scan(
		&s.StudentID,
		&s.FullName,
		&s.Class,
		&s.Gender,
		&s.CreatedAt,
		&s.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *StudentRepository) FindByClass(className string) ([]domain.Student, error) {

	rows, err := r.db.Query(`
        SELECT
            student_id,
            full_name,
            class,
            gender,
            created_at,
            updated_at
        FROM students
        WHERE class = ?
        ORDER BY full_name ASC
    `,
		className,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var students []domain.Student

	for rows.Next() {

		var s domain.Student

		if err := rows.Scan(
			&s.StudentID,
			&s.FullName,
			&s.Class,
			&s.Gender,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}

		students = append(students, s)
	}

	return students, rows.Err()
}

func (r *StudentRepository) AddOne(input domain.StudentInput) (string, error) {

	studentID := input.StudentID

	if studentID == "" {
		var err error

		studentID, err = r.GenerateStudentID()
		if err != nil {
			return "", err
		}
	}

	now := time.Now().UnixMilli()

	student := domain.Student{
		StudentID: studentID,
		FullName:  input.FullName,
		Class:     input.Class,
		Gender:    input.Gender,
		CreatedAt: now,
		UpdatedAt: now,
	}

	tx, err := r.db.Begin()

	if err != nil {
		return "", err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
        INSERT INTO students
        (
            student_id,
            full_name,
            class,
            gender,
            created_at,
            updated_at
        )
        VALUES (?, ?, ?, ?, ?, ?)
    `,
		student.StudentID,
		student.FullName,
		student.Class,
		student.Gender,
		student.CreatedAt,
		student.UpdatedAt,
	)

	if err != nil {
		return "", err
	}

	// if err := tx.Commit(); err != nil {
	// 	return "", err
	// }

	// // Queue only after successful database commit.
	// if err := r.syncQueue.Enqueue(
	// 	domain.SyncJob{
	// 		Entity:   "student",
	// 		EntityID: student.StudentID,
	// 		Action:   "create",
	// 	},
	// 	student,
	// ); err != nil {
	// 	return "", err
	// }

	response := fmt.Sprintf(
		"Student %s with ID %s added successfully",
		student.FullName,
		student.StudentID,
	)

	// return response, nil

	if err := r.syncQueue.EnqueueTx(
		tx,
		domain.SyncJob{
			Entity:   "student",
			EntityID: student.StudentID,
			Action:   "create",
		},
		student,
	); err != nil {
		return "", fmt.Errorf(
			"queue student creation: %w",
			err,
		)
	}

	// Commit only after both operations succeed.
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf(
			"commit student creation: %w",
			err,
		)
	}

	return response, nil
}

func (r *StudentRepository) AddMany(inputs []domain.StudentInput) (string, error) {
	if len(inputs) == 0 {
		return "No students to add", nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return "Could not add students", err
	}
	defer tx.Rollback()

	now := time.Now().UnixMilli()
	initials := r.schoolInitials()

	// Find the largest existing numeric ID suffix.
	var maxID sql.NullInt64

	err = tx.QueryRow(`
		SELECT MAX(
			CAST(SUBSTR(student_id, LENGTH(?) + 2) AS INTEGER)
		)
		FROM students
		WHERE student_id GLOB ?
	`,
		initials,
		initials+"-[0-9]*",
	).Scan(&maxID)

	if err != nil {
		return "Could not add students", fmt.Errorf(
			"find highest student ID: %w", err,
		)
	}

	nextID := int64(1)
	if maxID.Valid {
		nextID = maxID.Int64 + 1
	}

	students := make([]domain.Student, 0, len(inputs))
	seenIDs := make(map[string]struct{}, len(inputs))

	for _, input := range inputs {
		studentID := strings.TrimSpace(input.StudentID)

		if studentID == "" {
			studentID = fmt.Sprintf("%s-%04d", initials, nextID)
			nextID++
		}

		if _, exists := seenIDs[studentID]; exists {
			return "Could not add students", fmt.Errorf(
				"duplicate student ID %q in import batch",
				studentID,
			)
		}
		seenIDs[studentID] = struct{}{}

		student := domain.Student{
			StudentID: studentID,
			FullName:  strings.TrimSpace(input.FullName),
			Class:     input.Class,
			Gender:    input.Gender,
			CreatedAt: now,
			UpdatedAt: now,
		}

		// Insert the student.
		_, err = tx.Exec(`
			INSERT INTO students (
				student_id,
				full_name,
				class,
				gender,
				created_at,
				updated_at
			)
			VALUES (?, ?, ?, ?, ?, ?)
		`,
			student.StudentID,
			student.FullName,
			student.Class,
			student.Gender,
			student.CreatedAt,
			student.UpdatedAt,
		)
		if err != nil {
			return "Could not add students", fmt.Errorf(
				"insert student %s: %w",
				student.StudentID,
				err,
			)
		}

		// Queue the job in the SAME transaction.
		err = r.syncQueue.EnqueueTx(
			tx,
			domain.SyncJob{
				Entity:   "student",
				EntityID: student.StudentID,
				Action:   "create",
			},
			student,
		)
		if err != nil {
			return "Could not queue student synchronization", fmt.Errorf(
				"queue student %s: %w",
				student.StudentID,
				err,
			)
		}

		students = append(students, student)
	}

	// Students and sync jobs are committed together.
	if err := tx.Commit(); err != nil {
		return "Could not commit imported students", fmt.Errorf(
			"commit student import: %w", err,
		)
	}

	return fmt.Sprintf(
		"%d students added successfully",
		len(students),
	), nil
}

func (r *StudentRepository) UpdateOne(input domain.StudentInput) (string, error) {
	studentID := strings.TrimSpace(input.StudentID)
	if studentID == "" {
		return "Could not update student", fmt.Errorf(
			"student ID is required",
		)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return "Could not update student", err
	}
	defer tx.Rollback()

	var student domain.Student

	err = tx.QueryRow(`
		SELECT
			student_id,
			full_name,
			class,
			gender,
			created_at,
			updated_at
		FROM students
		WHERE student_id = ?
	`, studentID).Scan(
		&student.StudentID,
		&student.FullName,
		&student.Class,
		&student.Gender,
		&student.CreatedAt,
		&student.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return "Could not update student", fmt.Errorf(
				"student %s not found",
				studentID,
			)
		}
		return "Could not update student", err
	}

	// Preserve existing values when the supplied field is empty.
	if strings.TrimSpace(input.FullName) != "" {
		student.FullName = strings.TrimSpace(input.FullName)
	}
	if strings.TrimSpace(input.Class) != "" {
		student.Class = input.Class
	}
	if strings.TrimSpace(input.Gender) != "" {
		student.Gender = input.Gender
	}

	student.UpdatedAt = time.Now().UnixMilli()

	_, err = tx.Exec(`
		UPDATE students
		SET
			full_name = ?,
			class = ?,
			gender = ?,
			updated_at = ?
		WHERE student_id = ?
	`,
		student.FullName,
		student.Class,
		student.Gender,
		student.UpdatedAt,
		student.StudentID,
	)
	if err != nil {
		return "Could not update student", fmt.Errorf(
			"update student %s: %w",
			studentID,
			err,
		)
	}

	// Insert the sync job inside the same transaction.
	err = r.syncQueue.EnqueueTx(
		tx,
		domain.SyncJob{
			Entity:   "student",
			EntityID: student.StudentID,
			Action:   "update",
		},
		student,
	)
	if err != nil {
		return "Could not queue student update", fmt.Errorf(
			"queue update for student %s: %w",
			studentID,
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return "Could not commit student update", err
	}

	return "Student updated successfully", nil
}

func (r *StudentRepository) UpdateMany(inputs []domain.StudentInput) (string, error) {
	if len(inputs) == 0 {
		return "No students to update", nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return "Could not update students", err
	}
	defer tx.Rollback()

	now := time.Now().UnixMilli()
	students := make([]domain.Student, 0, len(inputs))
	seenIDs := make(map[string]struct{}, len(inputs))

	for _, input := range inputs {
		studentID := strings.TrimSpace(input.StudentID)

		if studentID == "" {
			return "Could not update students", fmt.Errorf(
				"student ID is required",
			)
		}

		if _, exists := seenIDs[studentID]; exists {
			return "Could not update students", fmt.Errorf(
				"duplicate student ID %s in update batch",
				studentID,
			)
		}
		seenIDs[studentID] = struct{}{}

		var student domain.Student

		err := tx.QueryRow(`
			SELECT
				student_id,
				full_name,
				class,
				gender,
				created_at,
				updated_at
			FROM students
			WHERE student_id = ?
		`, studentID).Scan(
			&student.StudentID,
			&student.FullName,
			&student.Class,
			&student.Gender,
			&student.CreatedAt,
			&student.UpdatedAt,
		)

		if err != nil {
			if err == sql.ErrNoRows {
				return "Could not update students", fmt.Errorf(
					"student %s not found",
					studentID,
				)
			}
			return "Could not update students", err
		}

		if strings.TrimSpace(input.FullName) != "" {
			student.FullName = strings.TrimSpace(input.FullName)
		}
		if strings.TrimSpace(input.Class) != "" {
			student.Class = input.Class
		}
		if strings.TrimSpace(input.Gender) != "" {
			student.Gender = input.Gender
		}

		student.UpdatedAt = now

		_, err = tx.Exec(`
			UPDATE students
			SET
				full_name = ?,
				class = ?,
				gender = ?,
				updated_at = ?
			WHERE student_id = ?
		`,
			student.FullName,
			student.Class,
			student.Gender,
			student.UpdatedAt,
			student.StudentID,
		)
		if err != nil {
			return "Could not update students", fmt.Errorf(
				"update student %s: %w",
				studentID,
				err,
			)
		}

		students = append(students, student)
	}

	// All update jobs are inserted before committing.
	for _, student := range students {
		err := r.syncQueue.EnqueueTx(
			tx,
			domain.SyncJob{
				Entity:   "student",
				EntityID: student.StudentID,
				Action:   "update",
			},
			student,
		)
		if err != nil {
			return "Could not queue student updates", fmt.Errorf(
				"queue update for student %s: %w",
				student.StudentID,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return "Could not commit student updates", err
	}

	return fmt.Sprintf(
		"%d students updated successfully",
		len(students),
	), nil
}

func (r *StudentRepository) DeleteOne(input domain.StudentInput) (string, error) {
	studentID := strings.TrimSpace(input.StudentID)

	if studentID == "" {
		return "Could not delete student", fmt.Errorf(
			"student ID is required",
		)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return "Could not delete student", err
	}
	defer tx.Rollback()

	// Retrieve the student before deleting the record.
	var student domain.Student

	err = tx.QueryRow(`
		SELECT
			student_id,
			full_name,
			class,
			gender,
			created_at,
			updated_at
		FROM students
		WHERE student_id = ?
	`, studentID).Scan(
		&student.StudentID,
		&student.FullName,
		&student.Class,
		&student.Gender,
		&student.CreatedAt,
		&student.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return "Could not delete student", fmt.Errorf(
				"student %s not found",
				studentID,
			)
		}
		return "Could not delete student", err
	}

	// Delete locally.
	_, err = tx.Exec(`
		DELETE FROM students
		WHERE student_id = ?
	`, studentID)

	if err != nil {
		return "Could not delete student", fmt.Errorf(
			"delete student %s: %w",
			studentID,
			err,
		)
	}

	// Retain the student ID in the queue payload.
	err = r.syncQueue.EnqueueTx(
		tx,
		domain.SyncJob{
			Entity:   "student",
			EntityID: student.StudentID,
			Action:   "delete",
		},
		student,
	)

	if err != nil {
		return "Could not queue student deletion", fmt.Errorf(
			"queue deletion for student %s: %w",
			studentID,
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return "Could not commit student deletion", err
	}

	return "Student deleted successfully", nil
}

func (r *StudentRepository) DeleteMany(students []domain.StudentInput) (string, error) {
	if len(students) == 0 {
		return "", nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return "", fmt.Errorf("begin delete transaction: %w", err)
	}
	defer tx.Rollback()

	for _, stu := range students {
		studentID := strings.TrimSpace(stu.StudentID)
		if studentID == "" {
			continue
		}

		// Retrieve the student before deleting the local record.
		var student domain.Student

		err := tx.QueryRow(`
			SELECT student_id, full_name, class, gender,
			       created_at, updated_at
			FROM students
			WHERE student_id = ?
		`, studentID).Scan(
			&student.StudentID,
			&student.FullName,
			&student.Class,
			&student.Gender,
			&student.CreatedAt,
			&student.UpdatedAt,
		)

		if err != nil {
			if err == sql.ErrNoRows {
				// The student is already absent locally.
				continue
			}

			return "", fmt.Errorf(
				"retrieve student %q before deletion: %w",
				studentID,
				err,
			)
		}

		// Delete the student from the local database.
		result, err := tx.Exec(`
			DELETE FROM students
			WHERE student_id = ?
		`, studentID)

		if err != nil {
			return "", fmt.Errorf(
				"delete student %q: %w",
				studentID,
				err,
			)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return "", fmt.Errorf(
				"check deletion of student %q: %w",
				studentID,
				err,
			)
		}

		if rowsAffected == 0 {
			continue
		}

		// Enqueue the remote deletion in the same transaction.
		job := domain.SyncJob{
			Entity:   "student",
			EntityID: student.StudentID,
			Action:   "delete",
		}

		if err := r.syncQueue.EnqueueTx(tx, job, student); err != nil {
			return "", fmt.Errorf(
				"enqueue deletion for student %q: %w",
				studentID,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit student deletions: %w", err)
	}

	return fmt.Sprintf(
		"%d students deleted successfully",
		len(students),
	), nil
}
