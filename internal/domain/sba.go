package domain

type SBAClass struct {
	Name          string `json:"name"`
	SpreadsheetID string `json:"spreadsheetId"`
}

type SBAStudentResult struct {
	StudentID string `json:"studentId"`
	FullName  string `json:"fullName"`

	SubjectScores map[string]float64 `json:"subjectScores"`

	Total     float64 `json:"total"`
	Average   float64 `json:"average"`
	RawScore  float64 `json:"rawScore"`
	Aggregate float64 `json:"aggregate"`
	Position  string  `json:"position"`
}

type SBAClassResults struct {
	Class    string             `json:"class"`
	Subjects []string           `json:"subjects"`
	Students []SBAStudentResult `json:"students"`
}

type SBATeacher struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}
