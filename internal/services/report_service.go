package services

import (
	"fmt"
	"sort"

	"assess/internal/domain"
	"assess/internal/repositories"
)

type ReportService struct {
	repository *repositories.ReportRepository
}

func NewReportService(
	repository *repositories.ReportRepository,
) *ReportService {
	return &ReportService{
		repository: repository,
	}
}

// GetSchoolReport generates the school-wide report.
func (s *ReportService) GetSchoolReport(
	filters domain.ReportFilters,
) (*domain.SchoolReport, error) {

	results, err := s.repository.GetResults(filters)
	if err != nil {
		return nil, err
	}

	report := &domain.SchoolReport{
		Term:         filters.Term,
		AcademicYear: filters.AcademicYear,
	}

	report.Statistics = calculateStatistics(results)
	report.ClassPerformance = calculateClassPerformance(results)
	report.SubjectPerformance = calculateSubjectPerformance(results)
	report.GradeDistribution = calculateGradeDistribution(results)
	report.GenderPerformance = calculateGenderPerformance(results)

	return report, nil
}

// GetClassReport generates a report for a particular class.
func (s *ReportService) GetClassReport(
	filters domain.ReportFilters,
) (*domain.ClassReport, error) {

	if filters.Class == "" {
		return nil, fmt.Errorf("class is required")
	}

	results, err := s.repository.GetResults(filters)
	if err != nil {
		return nil, err
	}

	report := &domain.ClassReport{
		Class:        filters.Class,
		Term:         filters.Term,
		AcademicYear: filters.AcademicYear,
	}

	report.Statistics = calculateStatistics(results)
	report.SubjectPerformance = calculateSubjectPerformance(results)
	report.GradeDistribution = calculateGradeDistribution(results)
	report.GenderPerformance = calculateGenderPerformance(results)

	report.Students = calculateStudentPerformance(results)
	report.TopStudents = getTopStudents(report.Students, 10)

	return report, nil
}

// GetSubjectReport generates a report for a particular subject.
func (s *ReportService) GetSubjectReport(
	filters domain.ReportFilters,
) (*domain.SubjectReport, error) {

	if filters.Class == "" {
		return nil, fmt.Errorf("class is required")
	}

	if filters.Subject == "" {
		return nil, fmt.Errorf("subject is required")
	}

	results, err := s.repository.GetResults(filters)
	if err != nil {
		return nil, err
	}

	report := &domain.SubjectReport{
		Class:        filters.Class,
		Subject:      filters.Subject,
		Term:         filters.Term,
		AcademicYear: filters.AcademicYear,
	}

	report.Statistics = calculateStatistics(results)
	report.GradeDistribution = calculateGradeDistribution(results)
	report.GenderPerformance = calculateGenderPerformance(results)
	report.Students = calculateStudentPerformance(results)

	return report, nil
}

// GetReportClasses returns available classes.
func (s *ReportService) GetReportClasses(
	term string,
	academicYear string,
) ([]string, error) {

	return s.repository.GetClasses(term, academicYear)
}

// GetReportSubjects returns available subjects.
func (s *ReportService) GetReportSubjects(
	term string,
	academicYear string,
	class string,
) ([]string, error) {

	if class == "" {
		return nil, fmt.Errorf("class is required")
	}

	return s.repository.GetSubjects(term, academicYear, class)
}

func calculateStatistics(results []domain.Result) domain.ReportStatistics {

	stats := domain.ReportStatistics{
		TotalResults: len(results),
	}

	if len(results) == 0 {
		return stats
	}

	studentIDs := make(map[string]bool)

	var total float64

	stats.HighestScore = results[0].Total
	stats.LowestScore = results[0].Total

	for _, result := range results {

		studentIDs[result.StudentID] = true

		total += result.Total

		if result.Total > stats.HighestScore {
			stats.HighestScore = result.Total
		}

		if result.Total < stats.LowestScore {
			stats.LowestScore = result.Total
		}
	}

	stats.TotalStudents = len(studentIDs)
	stats.AverageScore = total / float64(len(results))

	return stats
}

func calculateSubjectPerformance(results []domain.Result) []domain.SubjectPerformance {

	type subjectStats struct {
		total            float64
		passCount        int
		distinctionCount int
		count            int
	}

	subjects := make(map[string]*subjectStats)

	for _, result := range results {

		stats, exists := subjects[result.Subject]

		if !exists {
			stats = &subjectStats{}
			subjects[result.Subject] = stats
		}

		stats.total += result.Total
		stats.count++

		// TODO: Replace these assumptions with your actual grading scale.
		if result.Total >= 50 {
			stats.passCount++
		}

		if result.Total >= 85 {
			stats.distinctionCount++
		}
	}

	var performance []domain.SubjectPerformance

	for subject, stats := range subjects {

		if stats.count == 0 {
			continue
		}

		performance = append(performance, domain.SubjectPerformance{
			Subject:         subject,
			AverageScore:    stats.total / float64(stats.count),
			PassRate:        float64(stats.passCount) / float64(stats.count) * 100,
			DistinctionRate: float64(stats.distinctionCount) / float64(stats.count) * 100,
			TotalResults:    stats.count,
		})
	}

	sort.Slice(performance, func(i, j int) bool {
		return performance[i].AverageScore > performance[j].AverageScore
	})

	return performance
}

func calculateClassPerformance(results []domain.Result) []domain.ClassPerformance {

	type studentStats struct {
		total float64
		count int
	}

	type classStats struct {
		students map[string]*studentStats
		highest  float64
		lowest   float64
	}

	classes := make(map[string]*classStats)

	for _, result := range results {

		stats, exists := classes[result.Class]

		if !exists {
			stats = &classStats{
				students: make(map[string]*studentStats),
			}

			classes[result.Class] = stats
		}

		if _, exists := stats.students[result.StudentID]; !exists {
			stats.students[result.StudentID] = &studentStats{}
		}

		student := stats.students[result.StudentID]

		student.total += result.Total
		student.count++
	}

	var performance []domain.ClassPerformance

	for class, stats := range classes {

		var totalAverage float64
		var highest float64
		var lowest float64

		first := true

		for _, student := range stats.students {

			average := student.total / float64(student.count)

			totalAverage += average

			if first || average > highest {
				highest = average
			}

			if first || average < lowest {
				lowest = average
			}

			first = false
		}

		if len(stats.students) == 0 {
			continue
		}

		performance = append(performance, domain.ClassPerformance{
			Class:         class,
			TotalStudents: len(stats.students),
			AverageScore:  totalAverage / float64(len(stats.students)),
			HighestScore:  highest,
			LowestScore:   lowest,
		})
	}

	sort.Slice(performance, func(i, j int) bool {
		return performance[i].AverageScore > performance[j].AverageScore
	})

	return performance
}

func calculateGradeDistribution(results []domain.Result) []domain.GradeDistribution {

	grades := make(map[string]int)

	for _, result := range results {
		grade := result.Grade

		if grade == "" {
			grade = "Ungraded"
		}

		grades[grade]++
	}

	var distribution []domain.GradeDistribution

	for grade, count := range grades {
		distribution = append(distribution, domain.GradeDistribution{
			Grade: grade,
			Count: count,
		})
	}

	sort.Slice(distribution, func(i, j int) bool {
		return distribution[i].Grade < distribution[j].Grade
	})

	return distribution
}

func calculateGenderPerformance(results []domain.Result) []domain.GenderPerformance {

	type genderStats struct {
		students map[string]bool
		total    float64
		count    int
	}

	genders := make(map[string]*genderStats)

	for _, result := range results {

		gender := result.Gender

		if gender == "" {
			gender = "Unspecified"
		}

		stats, exists := genders[gender]

		if !exists {
			stats = &genderStats{
				students: make(map[string]bool),
			}

			genders[gender] = stats
		}

		stats.students[result.StudentID] = true
		stats.total += result.Total
		stats.count++
	}

	var performance []domain.GenderPerformance

	for gender, stats := range genders {

		performance = append(performance, domain.GenderPerformance{
			Gender:        gender,
			TotalStudents: len(stats.students),
			AverageScore:  stats.total / float64(stats.count),
		})
	}

	sort.Slice(performance, func(i, j int) bool {
		return performance[i].Gender < performance[j].Gender
	})

	return performance
}

func calculateStudentPerformance(results []domain.Result) []domain.StudentPerformance {

	type studentStats struct {
		student domain.StudentPerformance
		total   float64
		count   int
	}

	students := make(map[string]*studentStats)

	for _, result := range results {

		stats, exists := students[result.StudentID]

		if !exists {
			stats = &studentStats{
				student: domain.StudentPerformance{
					StudentID: result.StudentID,
					FullName:  result.FullName,
				},
			}

			students[result.StudentID] = stats
		}

		stats.total += result.Total
		stats.count++
	}

	var performance []domain.StudentPerformance

	for _, stats := range students {

		if stats.count == 0 {
			continue
		}

		stats.student.AverageScore = stats.total / float64(stats.count)

		performance = append(performance, stats.student)
	}

	sort.Slice(performance, func(i, j int) bool {
		return performance[i].AverageScore > performance[j].AverageScore
	})

	return performance
}

func getTopStudents(students []domain.StudentPerformance, limit int) []domain.StudentPerformance {

	if len(students) > limit {
		return students[:limit]
	}

	return students
}
