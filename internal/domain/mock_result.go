package domain

type MockResult struct {
	StudentID    string  `json:"studentId"`
	FullName     string  `json:"fullName"`
	MockNumber   int     `json:"mockNumber"`
	AcademicYear string  `json:"academicYear"`
	Subject      string  `json:"subject"`
	Score        float64 `json:"score"`
	Grade        string  `json:"grade"`
	Position     string  `json:"position"`
	Remarks      string  `json:"remarks"`
}
