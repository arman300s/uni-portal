package models

import "gorm.io/gorm"

// Enrollment represents a student's enrollment in a subject
type Enrollment struct {
	gorm.Model
	StudentID uint `json:"student_id" gorm:"not null;index:idx_student_subject,unique"`
	SubjectID uint `json:"subject_id" gorm:"not null;index:idx_student_subject,unique"`

	Student User    `json:"student" gorm:"foreignKey:StudentID;constraint:OnDelete:CASCADE"`
	Subject Subject `json:"subject" gorm:"foreignKey:SubjectID;constraint:OnDelete:CASCADE"`
}
