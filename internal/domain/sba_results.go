package domain

type SBAResultsResponse struct {
	Term         string                      `json:"term"`
	AcademicYear string                      `json:"academicYear"`
	Class        string                      `json:"_class"`
	Results      map[string]SBASubjectResult `json:"results"`
}

type SBASubjectResult struct {
	ClassAverage float64               `json:"classAverage"`
	BoysAverage  float64               `json:"boysAverage"`
	GirlsAverage float64               `json:"girlsAverage"`
	Students     []SBAIndividualResult `json:"students"`
}

type SBAIndividualResult struct {
	StudentID  string  `json:"studentId"`
	FullName   string  `json:"fullName"`
	Gender     string  `json:"gender"`
	Test1      float64 `json:"test1"`
	GroupWork  float64 `json:"groupWork"`
	Test2      float64 `json:"test2"`
	Project    float64 `json:"project"`
	SubTotal   float64 `json:"subTotal"`
	ClassScore float64 `json:"classScore"`
	Exam       float64 `json:"exam"`
	ExamScore  float64 `json:"examScore"`
	TotalScore float64 `json:"totalScore"`
	Grade      string  `json:"grade"`
	Position   string  `json:"position"`
	Remarks    string  `json:"remarks"`
}

type SBAResultCache struct {
	ClassName    string `json:"className"`
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`
	Data         string `json:"data"`
	FetchedAt    int64  `json:"fetchedAt"`
}

type SBAResultBackup struct {
	ClassName    string `json:"className"`
	Term         string `json:"term"`
	AcademicYear string `json:"academicYear"`
	Data         string `json:"data"`
	BackedUpAt   int64  `json:"backedUpAt"`
}

type SBABackupVerification struct {
	ClassName          string `json:"className"`
	Term               string `json:"term"`
	AcademicYear       string `json:"academicYear"`
	Valid              bool   `json:"valid"`
	ExpectedChecksum   string `json:"expectedChecksum"`
	CalculatedChecksum string `json:"calculatedChecksum"`
	TotalChunks        int    `json:"totalChunks"`
	ReceivedChunks     int    `json:"receivedChunks"`
	Message            string `json:"message"`
}
