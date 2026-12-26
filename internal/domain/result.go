package domain

type StudentResults struct {
	StudentID    string   `json:"studentId"`
	FullName     string   `json:"fullName"`
	Gender       string   `json:"gender"`
	TotalScore   float64  `json:"totalScore"`
	AverageScore float64  `json:"averageScore"`
	RawScore     float64  `json:"rawScore"`
	Aggregate    int      `json:"aggregate"`
	Position     string   `json:"position"`
	Results      []Result `json:"results"`
}

type ClassResultsResponse struct {
	Class        string           `json:"class"`
	Term         string           `json:"term"`
	AcademicYear string           `json:"academicYear"`
	Students     []StudentResults `json:"students"`
	Remarks      []Remark         `json:"remarks"`
}
type StudentTermResults struct {
	Class        string   `json:"class"`
	Term         string   `json:"term"`
	AcademicYear string   `json:"academicYear"`
	Results      []Result `json:"results"`
	Remark       *Remark  `json:"remark,omitempty"`
}

type StudentResultsResponse struct {
	Class        string         `json:"class"`
	Term         string         `json:"term"`
	AcademicYear string         `json:"academicYear"`
	Student      StudentResults `json:"student"`
}

type ResultsBackup struct {
	ClassName    string `json:"className"`
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`
	Data         string `json:"data"`
	BackedUpAt   int64  `json:"backedUpAt"`
}

type Result struct {
	StudentID string `json:"studentId"`
	FullName  string `json:"fullName"`
	Gender    string `json:"gender"`
	Subject   string `json:"subject"`

	Class        string `json:"_class"`
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`

	Test1     float64 `json:"test1"`
	GroupWork float64 `json:"groupWork"`
	Test2     float64 `json:"test2"`
	Project   float64 `json:"project"`

	SubTotal   float64 `json:"subTotal"`
	ClassScore float64 `json:"classScore"`

	Exam      float64 `json:"exam"`
	ExamScore float64 `json:"examScore"`

	Total float64 `json:"total"`

	Grade    string `json:"grade"`
	Position string `json:"position"`
	Remarks  string `json:"remarks"`
}

type ResultSlipSchool struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	LogoPath       string `json:"logoPath"`
	Email          string `json:"email"`
	PrimaryPhone   string `json:"primaryPhone"`
	SecondaryPhone string `json:"secondaryPhone"`
}

type ResultSlipSettings struct {
	TotalAttendance int     `json:"totalAttendance"`
	VacationDate    string  `json:"vacationDate"`
	NextTermBegins  string  `json:"nextTermBegins"`
	Tuition         float64 `json:"tuition"`
	Feeding         float64 `json:"feeding"`
}

type ResultSlipData struct {
	School   ResultSlipSchool   `json:"school"`
	Settings ResultSlipSettings `json:"settings"`
}
