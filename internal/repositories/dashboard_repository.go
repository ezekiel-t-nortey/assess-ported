package repositories

import (
	"assess/internal/domain"
	"database/sql"
	"fmt"
)

type DashboardRepository struct {
	db *sql.DB
}

type DashboardStats struct {
	TotalStudents    int `json:"totalStudents"`
	ActiveStudents   int `json:"activeStudents"`
	TotalClasses     int `json:"totalClasses"`
	ResultsProcessed int `json:"resultsProcessed"`
	SBAProcessed     int `json:"sbaProcessed"`
}

func NewDashboardRepository(db *sql.DB) *DashboardRepository {
	return &DashboardRepository{
		db: db,
	}
}

// GetStats retrieves the main dashboard statistics
// for the specified academic period.

func (r *DashboardRepository) GetStats(term string, academicYear string) (DashboardStats, error) {
	var stats DashboardStats

	// Total students
	err := r.db.QueryRow(`
        SELECT COUNT(*)
        FROM students
    `).Scan(&stats.TotalStudents)
	if err != nil {
		return stats, fmt.Errorf("get total students: %w", err)
	}

	// Total active students
	err = r.db.QueryRow(`
		SELECT COUNT(*)
		FROM students
		WHERE TRIM(class) IN ('Basic 1', 'Basic 2', 'Basic 3', 'Basic 4', 'Basic 5', 'Basic 6', 'Basic 7', 'Basic 8', 'KG 2')
	`).Scan(&stats.ActiveStudents)

	// Total classes
	err = r.db.QueryRow(`
        SELECT COUNT(DISTINCT TRIM(class))
        FROM students
        WHERE TRIM(class) IN ('Basic 1', 'Basic 2', 'Basic 3', 'Basic 4', 'Basic 5', 'Basic 6', 'Basic 7', 'Basic 8', 'KG 2') 
    `).Scan(&stats.TotalClasses)
	if err != nil {
		return stats, fmt.Errorf("get total classes: %w", err)
	}

	// Students with at least one result in the selected period
	err = r.db.QueryRow(`
        SELECT COUNT(DISTINCT studentId)
        FROM results
        WHERE term = ?
        AND academicYear = ?
    `, term, academicYear).Scan(&stats.ResultsProcessed)
	if err != nil {
		return stats, fmt.Errorf("get processed results: %w", err)
	}
	// sbas preccessed
	err = r.db.QueryRow(`
        SELECT COUNT(DISTINCT _class)
        FROM results
        WHERE term = ?
        AND academicYear = ?
    `, term, academicYear).Scan(&stats.SBAProcessed)
	if err != nil {
		return stats, fmt.Errorf("get processed results: %w", err)
	}

	// Students with at least one mock result in the selected academic year
	// err = r.db.QueryRow(`
	//     SELECT COUNT(DISTINCT _class)
	//     FROM results
	//     WHERE academicYear = ?
	// `, academicYear).Scan(&stats.SBAProcessed)
	// if err != nil {
	// 	return stats, fmt.Errorf("get mock candidates: %w", err)
	// }

	return stats, nil
}

func (r *DashboardRepository) GetAcademicPerformance(term string, academicYear string) (domain.AcademicPerformance, error) {

	var performance domain.AcademicPerformance

	// Calculate overall score and grade-based statistics.
	err := r.db.QueryRow(`
        SELECT
            COUNT(*),
            COALESCE(AVG(total), 0),

            COUNT(
                CASE
                    WHEN CAST(TRIM(grade) AS INTEGER) BETWEEN 1 AND 6
                    THEN 1
                END
            ),

            COUNT(
                CASE
                    WHEN CAST(TRIM(grade) AS INTEGER) = 1
                    THEN 1
                END
            ),

            COUNT(
                CASE
                    WHEN CAST(TRIM(grade) AS INTEGER) >= 7
                    THEN 1
                END
            ),

            COUNT(
                CASE
                    WHEN TRIM(grade) <> ''
                    AND TRIM(grade) NOT GLOB '*[^0-9]*'
                    AND CAST(TRIM(grade) AS INTEGER) >= 1
                    THEN 1
                END
            )

        FROM results
        WHERE term = ?
        AND academicYear = ?
    `,
		term,
		academicYear,
	).Scan(
		&performance.TotalSubjectResults,
		&performance.OverallAverage,
		&performance.PassCount,
		&performance.DistinctionCount,
		&performance.FailureCount,
		&performance.GradedResults,
	)

	if err != nil {
		return performance, fmt.Errorf(
			"get academic performance summary: %w",
			err,
		)
	}

	// Calculate grade-based percentages.
	if performance.GradedResults > 0 {

		denominator := float64(performance.GradedResults)

		performance.PassRate =
			float64(performance.PassCount) / denominator * 100

		performance.DistinctionRate =
			float64(performance.DistinctionCount) / denominator * 100

		performance.FailureRate =
			float64(performance.FailureCount) / denominator * 100
	}

	// Retrieve grade distribution.
	rows, err := r.db.Query(`
        SELECT
            CAST(TRIM(grade) AS INTEGER) AS grade,
            COUNT(*) AS total

        FROM results

        WHERE term = ?
        AND academicYear = ?
        AND TRIM(grade) <> ''
        AND TRIM(grade) NOT GLOB '*[^0-9]*'
        AND CAST(TRIM(grade) AS INTEGER) >= 1

        GROUP BY CAST(TRIM(grade) AS INTEGER)

        ORDER BY CAST(TRIM(grade) AS INTEGER) ASC
    `,
		term,
		academicYear,
	)

	if err != nil {
		return performance, fmt.Errorf(
			"get grade distribution: %w",
			err,
		)
	}

	defer rows.Close()

	for rows.Next() {

		var item domain.GradeDistribution

		var grade int

		if err := rows.Scan(&grade, &item.Count); err != nil {
			return performance, err
		}

		item.Grade = fmt.Sprintf("%d", grade)

		performance.GradeDistribution = append(
			performance.GradeDistribution,
			item,
		)
	}

	if err := rows.Err(); err != nil {
		return performance, err
	}

	// Get highest-performing student.
	err = r.db.QueryRow(`
		SELECT
			studentId,
			fullName,
			AVG(total) AS averageScore
		FROM results
		WHERE term = ?
		AND academicYear = ?
		GROUP BY studentId, fullName
		ORDER BY averageScore DESC, fullName ASC
		LIMIT 1
		`,
		term,
		academicYear,
	).Scan(
		&performance.HighestStudent.StudentID,
		&performance.HighestStudent.FullName,
		&performance.HighestStudent.AverageScore,
	)

	if err != nil && err != sql.ErrNoRows {
		return performance, fmt.Errorf(
			"get highest-performing student: %w",
			err,
		)
	}

	// Get lowest-performing student.
	err = r.db.QueryRow(`
		SELECT
			studentId,
			fullName,
			AVG(total) AS averageScore
		FROM results
		WHERE term = ?
		AND academicYear = ?
		GROUP BY studentId, fullName
		ORDER BY averageScore ASC, fullName ASC
		LIMIT 1
		`, term, academicYear,
	).Scan(
		&performance.LowestStudent.StudentID,
		&performance.LowestStudent.FullName,
		&performance.LowestStudent.AverageScore,
	)

	if err != nil && err != sql.ErrNoRows {
		return performance, fmt.Errorf(
			"get lowest-performing student: %w",
			err,
		)
	}

	bestStudents, err := r.GetBestStudentsByDepartment(term, academicYear)
	if err != nil {
		return domain.AcademicPerformance{}, fmt.Errorf(
			"get best students by department: %w", err,
		)
	}

	performance.BestStudentsByDepartment = bestStudents

	// Get aggregate-based grade distribution.
	aggregateDistribution, err := r.GetAggregateDistribution(
		term,
		academicYear,
	)

	if err != nil {
		return performance, fmt.Errorf(
			"get aggregate distribution: %w",
			err,
		)
	}

	performance.AggregateDistribution = aggregateDistribution

	// Get performance statistics for each subject.
	subjectRows, err := r.db.Query(`
	SELECT
		subject,

		AVG(total) AS averageScore,

		COUNT(*) AS totalResults,

		COALESCE(
			100.0 * SUM(
				CASE
					WHEN TRIM(grade) <> ''
					AND TRIM(grade) NOT GLOB '*[^0-9]*'
					AND CAST(TRIM(grade) AS INTEGER) BETWEEN 1 AND 6
					THEN 1
					ELSE 0
				END
			) / NULLIF(
				SUM(
					CASE
						WHEN TRIM(grade) <> ''
						AND TRIM(grade) NOT GLOB '*[^0-9]*'
						AND CAST(TRIM(grade) AS INTEGER) >= 1
						THEN 1
						ELSE 0
					END
				), 0
			), 0
		) AS passRate,

		COALESCE(
			100.0 * SUM(
				CASE
					WHEN TRIM(grade) = '1'
					THEN 1
					ELSE 0
				END
			) / NULLIF(
				SUM(
					CASE
						WHEN TRIM(grade) <> ''
						AND TRIM(grade) NOT GLOB '*[^0-9]*'
						AND CAST(TRIM(grade) AS INTEGER) >= 1
						THEN 1
						ELSE 0
					END
				), 0
			), 0
		) AS distinctionRate

	FROM results

	WHERE term = ?
	AND academicYear = ?
	AND TRIM(subject) <> ''

	GROUP BY subject

	ORDER BY averageScore DESC
	`,
		term,
		academicYear,
	)

	if err != nil {
		return performance, fmt.Errorf(
			"get subject performance: %w",
			err,
		)
	}

	defer subjectRows.Close()

	for subjectRows.Next() {

		var subject domain.SubjectPerformance

		if err := subjectRows.Scan(
			&subject.Subject,
			&subject.AverageScore,
			&subject.TotalResults,
			&subject.PassRate,
			&subject.DistinctionRate,
		); err != nil {
			return performance, err
		}

		performance.SubjectPerformance = append(
			performance.SubjectPerformance,
			subject,
		)
	}

	if err := subjectRows.Err(); err != nil {
		return performance, err
	}

	// Identify highest and lowest-performing subjects.
	if len(performance.SubjectPerformance) > 0 {

		performance.HighestSubject = performance.SubjectPerformance[0]

		performance.LowestSubject = performance.SubjectPerformance[len(performance.SubjectPerformance)-1]
	}

	// Get overall average trend for the last five terms.
	averageTrend, err := r.GetOverallAverageTrend()

	if err != nil {
		return performance, fmt.Errorf(
			"get overall average trend: %w",
			err,
		)
	}

	performance.OverallAverageTrend = averageTrend

	return performance, nil
}

func (r *DashboardRepository) GetBestStudentsByDepartment(term string, academicYear string) ([]domain.DepartmentPerformance, error) {

	query := `
        WITH StudentAverages AS (
            SELECT
                studentId,
                fullName,
                _class,
                AVG(total) AS averageScore,
                CASE
                    WHEN _class IN ('K.G 2', 'Basic 1', 'Basic 2')
                        THEN 'Lower Primary'
                    WHEN _class IN ('Basic 3', 'Basic 4', 'Basic 5')
                        THEN 'Upper Primary'
                    WHEN _class IN ('Basic 6', 'Basic 7', 'Basic 8')
                        THEN 'High School'
                END AS department
            FROM results
            WHERE term = ?
              AND academicYear = ?
              AND total IS NOT NULL
              AND TRIM(_class) <> ''
            GROUP BY studentId, fullName, _class
        ),
        RankedStudents AS (
            SELECT
                department,
                studentId,
                fullName,
                _class,
                averageScore,
                ROW_NUMBER() OVER (
                    PARTITION BY department
                    ORDER BY averageScore DESC, fullName ASC
                ) AS ranking
            FROM StudentAverages
            WHERE department IS NOT NULL
        )
        SELECT
            department,
            studentId,
            fullName,
            _class,
            averageScore
        FROM RankedStudents
        WHERE ranking = 1
        ORDER BY
            CASE department
                WHEN 'Lower Primary' THEN 1
                WHEN 'Upper Primary' THEN 2
                WHEN 'High School' THEN 3
            END;
    `

	rows, err := r.db.Query(query, term, academicYear)
	if err != nil {
		return nil, fmt.Errorf("get best students by department: %w", err)
	}
	defer rows.Close()

	students := make([]domain.DepartmentPerformance, 0, 3)

	for rows.Next() {
		var student domain.DepartmentPerformance

		err := rows.Scan(
			&student.Department,
			&student.StudentID,
			&student.FullName,
			&student.Class,
			&student.AverageScore,
		)
		if err != nil {
			return nil, err
		}

		students = append(students, student)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (r *DashboardRepository) GetAggregateDistribution(term string, academicYear string) ([]domain.AggregateDistribution, error) {

	query := `
		WITH ValidResults AS (
			SELECT
				studentId,
				fullName,
				TRIM(_class) AS class,
				UPPER(TRIM(_class)) AS normalized_class,
				UPPER(TRIM(subject)) AS normalized_subject,
				CAST(TRIM(grade) AS INTEGER) AS grade
			FROM results
			WHERE term = ?
				AND academicYear = ?
				AND TRIM(studentId) <> ''
				AND TRIM(_class) <> ''
				AND TRIM(subject) <> ''
				AND TRIM(grade) <> ''
				AND TRIM(grade) NOT GLOB '*[^0-9]*'
				AND CAST(TRIM(grade) AS INTEGER) >= 1
		),

		StudentInfo AS (
			SELECT
				studentId,
				MAX(fullName) AS fullName,
				MAX(class) AS class,
				MAX(normalized_class) AS normalized_class
			FROM ValidResults
			GROUP BY studentId
		),

		StudentRequirements AS (
			SELECT
				studentId,
				fullName,
				class,
				CASE
					WHEN normalized_class IN (
						'BASIC 1', 'BASIC 2', 'BASIC 3',
						'BASIC 4', 'BASIC 5' 
					) THEN 3

					WHEN normalized_class IN ('BASIC 6','BASIC 7', 'BASIC 8')
						THEN 4
				END AS required_core,

				CASE
					WHEN normalized_class IN (
						'BASIC 1', 'BASIC 2', 'BASIC 3',
						'BASIC 4', 'BASIC 5'
					) THEN 3

					WHEN normalized_class IN ('BASIC 6','BASIC 7', 'BASIC 8')
						THEN 2
				END AS required_electives

			FROM StudentInfo
		),

		CoreGrades AS (
			SELECT
				studentId,
				normalized_subject,
				MIN(grade) AS grade
			FROM ValidResults
			WHERE normalized_subject IN (
				'MATHEMATICS',
				'SCIENCE',
				'ENGLISH',
				'SOCIAL STUDIES'
			)
			GROUP BY studentId, normalized_subject
		),

		CoreCounts AS (
			SELECT
				studentId,
				COUNT(*) AS core_count
			FROM CoreGrades
			GROUP BY studentId
		),

		EligibleStudents AS (
			SELECT
				s.studentId,
				s.fullName,
				s.class,
				s.required_core,
				s.required_electives
			FROM StudentRequirements s
			INNER JOIN CoreCounts c
				ON c.studentId = s.studentId
			WHERE s.required_core IS NOT NULL
				AND c.core_count = s.required_core
		),

		ElectiveGrades AS (
			SELECT
				studentId,
				normalized_subject,
				MIN(grade) AS grade
			FROM ValidResults
			WHERE normalized_subject NOT IN (
				'MATHEMATICS',
				'SCIENCE',
				'ENGLISH',
				'SOCIAL STUDIES'
			)
			GROUP BY studentId, normalized_subject
		),

		RankedElectives AS (
			SELECT
				e.studentId,
				e.grade,
				ROW_NUMBER() OVER (
					PARTITION BY e.studentId
					ORDER BY e.grade ASC, e.normalized_subject ASC
				) AS ranking
			FROM ElectiveGrades e
			INNER JOIN EligibleStudents s
				ON s.studentId = e.studentId
		),

		SelectedGrades AS (
			-- Include all required core grades.
			SELECT
				c.studentId,
				c.grade
			FROM CoreGrades c
			INNER JOIN EligibleStudents s
				ON s.studentId = c.studentId

			UNION ALL

			-- Include only the required number of best electives.
			SELECT
				e.studentId,
				e.grade
			FROM RankedElectives e
			INNER JOIN EligibleStudents s
				ON s.studentId = e.studentId
			WHERE e.ranking <= s.required_electives
		),

		StudentAggregates AS (
			SELECT
				studentId,
				SUM(grade) AS aggregate
			FROM SelectedGrades
			GROUP BY studentId
			HAVING COUNT(*) = 6
		),

		Categories AS (
			SELECT 'Distinction' AS category, 1 AS sort_order
			UNION ALL
			SELECT 'Good', 2
			UNION ALL
			SELECT 'Credit', 3
			UNION ALL
			SELECT 'Pass', 4
			UNION ALL
			SELECT 'Fail', 5
		),

		StudentCategories AS (
			SELECT
				CASE
					WHEN aggregate BETWEEN 6 AND 9
						THEN 'Distinction'
					WHEN aggregate BETWEEN 10 AND 15
						THEN 'Good'
					WHEN aggregate BETWEEN 16 AND 20
						THEN 'Credit'
					WHEN aggregate BETWEEN 21 AND 24
						THEN 'Pass'
					WHEN aggregate >= 25
						THEN 'Fail'
				END AS category
			FROM StudentAggregates
		)

		SELECT
			c.category,
			COUNT(sc.category) AS total
		FROM Categories c
		LEFT JOIN StudentCategories sc
			ON sc.category = c.category
		GROUP BY c.category, c.sort_order
		ORDER BY c.sort_order;
	`

	rows, err := r.db.Query(query, term, academicYear)
	if err != nil {
		return nil, fmt.Errorf(
			"get aggregate distribution: %w",
			err,
		)
	}
	defer rows.Close()

	distribution := make(
		[]domain.AggregateDistribution,
		0,
		5,
	)

	for rows.Next() {
		var item domain.AggregateDistribution

		if err := rows.Scan(
			&item.Category,
			&item.Count,
		); err != nil {
			return nil, fmt.Errorf(
				"scan aggregate distribution: %w",
				err,
			)
		}

		distribution = append(distribution, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate aggregate distribution: %w",
			err,
		)
	}

	return distribution, nil
}

// GetOverallAverageTrend retrieves the overall average
// for the five most recent academic terms.
func (r *DashboardRepository) GetOverallAverageTrend() ([]domain.OverallAverageTrend, error) {

	query := `
        WITH TermAverages AS (
            SELECT
                TRIM(term) AS term,
                TRIM(academicYear) AS academicYear,
                AVG(total) AS overallAverage,

                CAST(
                    SUBSTR(TRIM(academicYear), 1, 4)
                    AS INTEGER
                ) AS yearOrder,

                CASE
                    WHEN UPPER(TRIM(term)) = 'TERM 1' THEN 1
                    WHEN UPPER(TRIM(term)) = 'TERM 2' THEN 2
                    WHEN UPPER(TRIM(term)) = 'TERM 3' THEN 3
                    ELSE 0
                END AS termOrder

            FROM results

            WHERE TRIM(term) <> ''
                AND TRIM(academicYear) <> ''
                AND total IS NOT NULL

            GROUP BY
                TRIM(term),
                TRIM(academicYear)
        ),

        LatestFiveTerms AS (
            SELECT
                term,
                academicYear,
                overallAverage,
                yearOrder,
                termOrder
            FROM TermAverages
            ORDER BY
                yearOrder DESC,
                termOrder DESC
            LIMIT 5
        )

        SELECT
            term,
            academicYear,
            overallAverage
        FROM LatestFiveTerms
        ORDER BY
            yearOrder ASC,
            termOrder ASC;
    `

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf(
			"get overall average trend: %w",
			err,
		)
	}
	defer rows.Close()

	trends := make([]domain.OverallAverageTrend, 0, 5)

	for rows.Next() {
		var item domain.OverallAverageTrend

		if err := rows.Scan(
			&item.Term,
			&item.AcademicYear,
			&item.OverallAverage,
		); err != nil {
			return nil, fmt.Errorf(
				"scan overall average trend: %w",
				err,
			)
		}

		trends = append(trends, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate overall average trend: %w",
			err,
		)
	}

	return trends, nil
}
