package database

import (
	"database/sql"
	"fmt"
)

func RunMigrations(db *sql.DB) error {

	// `DROP TABLE IF EXISTS students;`,
	// `DROP TABLE IF EXISTS sync_queue;`,

	migrations := []string{

		// Drop tables if they exist

		// Drop dependent tables first
		// `DROP TABLE IF EXISTS sba_results_cache;`,
		// `DROP TABLE IF EXISTS mock_results;`,
		// `DROP TABLE IF EXISTS remarks;`,
		// `DROP TABLE IF EXISTS results;`,
		// `DROP TABLE IF EXISTS promotions;`,
		// `DROP TABLE IF EXISTS sync_queue;`,

		// Drop students last
		// `DROP TABLE IF EXISTS students;`,

		// --------------------------------------------------
		// Students
		// --------------------------------------------------

		`
        CREATE TABLE IF NOT EXISTS students (
            student_id TEXT PRIMARY KEY,
            full_name TEXT NOT NULL,
            class TEXT NOT NULL DEFAULT '',
            gender TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL
        );
        `,

		`
        CREATE INDEX IF NOT EXISTS idx_students_class
        ON students(class);
        `,

		// --------------------------------------------------
		// Results
		// --------------------------------------------------

		`
        CREATE TABLE IF NOT EXISTS results (
            id INTEGER PRIMARY KEY AUTOINCREMENT,

            studentId TEXT NOT NULL,
            fullName TEXT NOT NULL DEFAULT '',
            gender TEXT NOT NULL DEFAULT '',

            subject TEXT NOT NULL,
            _class TEXT NOT NULL DEFAULT '',
            term TEXT NOT NULL,
            academicYear TEXT NOT NULL,

            test1 REAL DEFAULT 0,
            groupWork REAL DEFAULT 0,
            test2 REAL DEFAULT 0,
            project REAL DEFAULT 0,

            subTotal REAL DEFAULT 0,
            classScore REAL DEFAULT 0,

            exam REAL DEFAULT 0,
            examScore REAL DEFAULT 0,

            total REAL DEFAULT 0,

            grade TEXT DEFAULT '',
            position TEXT DEFAULT '',
            remarks TEXT DEFAULT '',

            UNIQUE(studentId, subject, term, academicYear),

            FOREIGN KEY(studentId)
                REFERENCES students(student_id)
                ON UPDATE CASCADE
        );
        `,

		`
        CREATE INDEX IF NOT EXISTS idx_results_student
        ON results(studentId);
        `,

		`
        CREATE INDEX IF NOT EXISTS idx_results_filter
        ON results(term, academicYear, _class);
        `,

		// --------------------------------------------------
		// Remarks
		// --------------------------------------------------

		`
        CREATE TABLE IF NOT EXISTS remarks (
            id INTEGER PRIMARY KEY AUTOINCREMENT,

            studentId TEXT NOT NULL,
            fullName TEXT NOT NULL DEFAULT '',
            _class TEXT NOT NULL DEFAULT '',

            year TEXT NOT NULL,
            term TEXT NOT NULL,

            vacationDate TEXT DEFAULT '',
            reopeningDate TEXT DEFAULT '',

            conduct TEXT DEFAULT '',
            interest TEXT DEFAULT '',
            attendance TEXT DEFAULT '',

            remarks TEXT DEFAULT '',
            promoted TEXT DEFAULT '',

            tution REAL DEFAULT 0,
            feeding REAL DEFAULT 0,

            UNIQUE(studentId, _class, year, term)
        );
        `,

		`
        CREATE INDEX IF NOT EXISTS idx_remarks_student
        ON remarks(studentId);
        `,

		// --------------------------------------------------
		// Mock results
		// --------------------------------------------------

		`
        CREATE TABLE IF NOT EXISTS mock_results (
            id INTEGER PRIMARY KEY AUTOINCREMENT,

            studentId TEXT NOT NULL,
            fullName TEXT NOT NULL DEFAULT '',

            mockNumber INTEGER NOT NULL,
            subject TEXT NOT NULL,

            score REAL DEFAULT 0,

            grade TEXT DEFAULT '',
            position TEXT DEFAULT '',
            remarks TEXT DEFAULT '',

            academicYear TEXT NOT NULL,

            UNIQUE(
                studentId,
                mockNumber,
                subject,
                academicYear
            )
        );
        `,

		// --------------------------------------------------
		// Sync queue
		// --------------------------------------------------

		`
        CREATE TABLE IF NOT EXISTS sync_queue (
            id INTEGER PRIMARY KEY AUTOINCREMENT,

            entity TEXT NOT NULL,
            entity_id TEXT NOT NULL,

            action TEXT NOT NULL,
            payload TEXT NOT NULL,

            status TEXT NOT NULL DEFAULT 'pending',

            created_at TEXT NOT NULL
        );
        `,

		`
        CREATE INDEX IF NOT EXISTS idx_sync_queue_status
        ON sync_queue(status);
        `,

		// --------------------------------------------------
		// Promotions
		// --------------------------------------------------

		`
        CREATE TABLE IF NOT EXISTS promotions (
            id TEXT PRIMARY KEY,
            year TEXT NOT NULL,
            count INTEGER NOT NULL DEFAULT 0,
            promotedAt INTEGER NOT NULL
        );
        `,

		// --------------------------------------------------
		// SBA
		// --------------------------------------------------
		`CREATE TABLE IF NOT EXISTS sba_results_cache (
            class_name TEXT NOT NULL,
            term TEXT NOT NULL,
            academic_year TEXT NOT NULL,
            data TEXT NOT NULL,
            fetched_at INTEGER NOT NULL,
            PRIMARY KEY (class_name, term, academic_year)
        );`,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf(
				"migration %d failed: %w",
				i+1,
				err,
			)
		}
	}

	return nil
}
