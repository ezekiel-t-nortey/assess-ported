package domain

type Student struct {
	StudentID string `json:"student_id"`
	FullName  string `json:"full_name"`
	Class     string `json:"class"`
	Gender    string `json:"gender"`

	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

type StudentInput struct {
	StudentID string `json:"student_id,omitempty"`
	FullName  string `json:"fullName"`
	Class     string `json:"klass"`
	Gender    string `json:"gender"`
}
