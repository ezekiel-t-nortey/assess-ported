package domain

type Remark struct {
	StudentID string `json:"studentId"`
	FullName  string `json:"fullName"`
	Class     string `json:"_class"`
	Year      string `json:"year"`
	Term      string `json:"term"`

	VacationDate  string `json:"vacationDate"`
	ReopeningDate string `json:"reopeningDate"`

	Conduct    string `json:"conduct"`
	Interest   string `json:"interest"`
	Attendance string `json:"attendance"`

	Remarks  string `json:"remarks"`
	Promoted string `json:"promoted"`

	Tution  float64 `json:"tution"`
	Feeding float64 `json:"feeding"`
}
