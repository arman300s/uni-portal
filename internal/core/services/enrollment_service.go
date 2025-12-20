package services

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/arman300s/uni-portal/internal/core/contracts"
	"github.com/arman300s/uni-portal/internal/core/repositories"
	"github.com/arman300s/uni-portal/internal/models"
	"github.com/arman300s/uni-portal/pkg/cache"
)

// EnrollmentService manages enrollment-related logic.
type EnrollmentService struct {
	enrollments repositories.EnrollmentRepository
	subjects    repositories.SubjectRepository
	users       repositories.UserRepository
}

func NewEnrollmentService(
	enrollments repositories.EnrollmentRepository,
	subjects repositories.SubjectRepository,
	users repositories.UserRepository,
) *EnrollmentService {
	return &EnrollmentService{
		enrollments: enrollments,
		subjects:    subjects,
		users:       users,
	}
}

func (s *EnrollmentService) EnrollStudent(ctx context.Context, studentID uint, input contracts.EnrollmentInput) (*models.Enrollment, error) {
	// Verify student role
	student, err := s.users.FindByID(ctx, studentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, contracts.ErrUserNotFound
		}
		return nil, err
	}
	if student.Role == nil || student.Role.Name != "student" {
		return nil, contracts.ErrInvalidStudentRole
	}

	// Verify subject exists
	_, err = s.subjects.FindByID(ctx, input.SubjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, contracts.ErrSubjectNotFound
		}
		return nil, err
	}

	// Check if already enrolled
	_, err = s.enrollments.FindByStudentAndSubject(ctx, studentID, input.SubjectID)
	if err == nil {
		return nil, contracts.ErrAlreadyEnrolled
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Create enrollment
	enrollment := &models.Enrollment{
		StudentID: studentID,
		SubjectID: input.SubjectID,
	}

	if err := s.enrollments.Create(ctx, enrollment); err != nil {
		return nil, err
	}

	// Invalidate cache
	cacheKey := "subjects:all"
	_ = cache.RDB.Del(ctx, cacheKey)

	return enrollment, nil
}

func (s *EnrollmentService) UnenrollStudent(ctx context.Context, studentID, subjectID uint) error {
	// Verify enrollment exists
	_, err := s.enrollments.FindByStudentAndSubject(ctx, studentID, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return contracts.ErrNotEnrolled
		}
		return err
	}

	if err := s.enrollments.DeleteByStudentAndSubject(ctx, studentID, subjectID); err != nil {
		return err
	}

	// Invalidate cache
	cacheKey := "subjects:all"
	_ = cache.RDB.Del(ctx, cacheKey)

	return nil
}

func (s *EnrollmentService) ListStudentEnrollments(ctx context.Context, studentID uint) ([]models.Enrollment, error) {
	enrollments, err := s.enrollments.FindByStudentID(ctx, studentID)
	if err != nil {
		return nil, err
	}
	return enrollments, nil
}

func (s *EnrollmentService) ListSubjectEnrollments(ctx context.Context, subjectID uint) ([]models.Enrollment, error) {
	enrollments, err := s.enrollments.FindBySubjectID(ctx, subjectID)
	if err != nil {
		return nil, err
	}
	return enrollments, nil
}
