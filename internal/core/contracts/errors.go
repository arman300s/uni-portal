package contracts

import "errors"

var (
	ErrEmailInUse         = errors.New("email already in use")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrRoleNotFound       = errors.New("role not found")
	ErrSubjectNotFound    = errors.New("subject not found")
	ErrForbidden          = errors.New("forbidden")
	ErrEnrollmentNotFound = errors.New("enrollment not found")
	ErrAlreadyEnrolled    = errors.New("student is already enrolled in this subject")
	ErrNotEnrolled        = errors.New("student is not enrolled in this subject")
	ErrInvalidStudentRole = errors.New("user is not a student")
)
