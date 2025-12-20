package contracts

type EnrollmentInput struct {
	SubjectID uint `json:"subject_id"`
}

type EnrollmentDTO struct {
	ID        uint       `json:"id"`
	StudentID uint       `json:"student_id"`
	SubjectID uint       `json:"subject_id"`
	Student   UserDTO    `json:"student,omitempty"`
	Subject   SubjectDTO `json:"subject,omitempty"`
	CreatedAt string     `json:"created_at"`
}
