package domain

type ReportFilters struct {
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`
	Class        string `json:"class,omitempty"`
	Subject      string `json:"subject,omitempty"`
}

// Shared statistics
type ReportStatistics struct {
	TotalStudents int     `json:"totalStudents"`
	TotalResults  int     `json:"totalResults"`
	AverageScore  float64 `json:"averageScore"`
	HighestScore  float64 `json:"highestScore"`
	LowestScore   float64 `json:"lowestScore"`
}

// Class performance
type ClassPerformance struct {
	Class         string  `json:"class"`
	TotalStudents int     `json:"totalStudents"`
	AverageScore  float64 `json:"averageScore"`
	HighestScore  float64 `json:"highestScore"`
	LowestScore   float64 `json:"lowestScore"`
}

// Student performance

// Gender performance
type GenderPerformance struct {
	Gender        string  `json:"gender"`
	TotalStudents int     `json:"totalStudents"`
	AverageScore  float64 `json:"averageScore"`
}

// School-wide report
type SchoolReport struct {
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`

	Statistics         ReportStatistics     `json:"statistics"`
	ClassPerformance   []ClassPerformance   `json:"classPerformance"`
	SubjectPerformance []SubjectPerformance `json:"subjectPerformance"`
	GradeDistribution  []GradeDistribution  `json:"gradeDistribution"`
	GenderPerformance  []GenderPerformance  `json:"genderPerformance"`
}

// Class report
type ClassReport struct {
	Class        string `json:"class"`
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`

	Statistics         ReportStatistics     `json:"statistics"`
	SubjectPerformance []SubjectPerformance `json:"subjectPerformance"`
	GradeDistribution  []GradeDistribution  `json:"gradeDistribution"`
	GenderPerformance  []GenderPerformance  `json:"genderPerformance"`

	TopStudents []StudentPerformance `json:"topStudents"`
	Students    []StudentPerformance `json:"students"`
}

// Subject report
type SubjectReport struct {
	Class        string `json:"class"`
	Subject      string `json:"subject"`
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`

	Statistics        ReportStatistics    `json:"statistics"`
	GradeDistribution []GradeDistribution `json:"gradeDistribution"`
	GenderPerformance []GenderPerformance `json:"genderPerformance"`

	Students []StudentPerformance `json:"students"`
}
