package domain

type DashboardData struct {
	TotalStudents    int `json:"totalStudents"`
	TotalClasses     int `json:"totalClasses"`
	ActiveStudents   int `json:"activeStudents"`
	ResultsProcessed int `json:"resultsProcessed"`
	SBAProcessed     int `json:"mockCandidates"`

	CurrentTerm         string `json:"currentTerm"`
	CurrentAcademicYear string `json:"currentAcademicYear"`
}

type AcademicPerformance struct {
	OverallAverage  float64 `json:"overallAverage"`
	PassRate        float64 `json:"passRate"`
	DistinctionRate float64 `json:"distinctionRate"`
	FailureRate     float64 `json:"failureRate"`

	TotalSubjectResults int `json:"totalSubjectResults"`

	// Internal calculation fields
	PassCount        int `json:"-"`
	DistinctionCount int `json:"-"`
	FailureCount     int `json:"-"`
	GradedResults    int `json:"-"`

	HighestStudent StudentPerformance `json:"highestStudent"`
	LowestStudent  StudentPerformance `json:"lowestStudent"`

	HighestSubject SubjectPerformance `json:"highestSubject"`
	LowestSubject  SubjectPerformance `json:"lowestSubject"`

	GradeDistribution  []GradeDistribution  `json:"gradeDistribution"`
	SubjectPerformance []SubjectPerformance `json:"subjectPerformance"`

	BestStudentsByDepartment []DepartmentPerformance `json:"bestStudentsByDepartment"`
	AggregateDistribution    []AggregateDistribution `json:"aggregateDistribution"`
	OverallAverageTrend      []OverallAverageTrend   `json:"overallAverageTrend"`
}

type StudentPerformance struct {
	StudentID    string  `json:"studentId"`
	FullName     string  `json:"fullName"`
	AverageScore float64 `json:"averageScore"`
}

type SubjectPerformance struct {
	Subject         string  `json:"subject"`
	AverageScore    float64 `json:"averageScore"`
	PassRate        float64 `json:"passRate"`
	DistinctionRate float64 `json:"distinctionRate"`
	TotalResults    int     `json:"totalResults"`
}

type GradeDistribution struct {
	Grade string `json:"grade"`
	Count int    `json:"count"`
}

type DepartmentPerformance struct {
	Department   string  `json:"department"`
	StudentID    string  `json:"studentId"`
	FullName     string  `json:"fullName"`
	Class        string  `json:"class"`
	AverageScore float64 `json:"averageScore"`
}

type AggregateDistribution struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}
type OverallAverageTrend struct {
	Term           string  `json:"term"`
	AcademicYear   string  `json:"academicYear"`
	OverallAverage float64 `json:"overallAverage"`
}
