package api

import "assess/internal/domain"

// GetSchoolReport generates a school-wide term report.
func (a *AssessAPI) GetSchoolReport(filters domain.ReportFilters) (*domain.SchoolReport, error) {

	return a.container.ReportService.GetSchoolReport(filters)
}

// GetClassReport generates a report for a particular class.
func (a *AssessAPI) GetClassReport(filters domain.ReportFilters) (*domain.ClassReport, error) {

	return a.container.ReportService.GetClassReport(filters)
}

// GetSubjectReport generates a report for a particular subject.
func (a *AssessAPI) GetSubjectReport(filters domain.ReportFilters) (*domain.SubjectReport, error) {

	return a.container.ReportService.GetSubjectReport(filters)
}

// GetReportClasses returns classes that have results for the selected term.
func (a *AssessAPI) GetReportClasses(term string, academicYear string) ([]string, error) {

	return a.container.ReportService.GetReportClasses(
		term,
		academicYear,
	)
}

// GetReportSubjects returns subjects available for a class and term.
func (a *AssessAPI) GetReportSubjects(term string, academicYear string, class string) ([]string, error) {

	return a.container.ReportService.GetReportSubjects(
		term,
		academicYear,
		class,
	)
}
