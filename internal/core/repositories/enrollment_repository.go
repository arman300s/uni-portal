package repositories

import (
	"context"

	"github.com/arman300s/uni-portal/internal/models"
	"gorm.io/gorm"
)

// EnrollmentRepository exposes persistence operations for enrollments.
type EnrollmentRepository interface {
	Create(ctx context.Context, enrollment *models.Enrollment) error
	FindByStudentID(ctx context.Context, studentID uint) ([]models.Enrollment, error)
	FindBySubjectID(ctx context.Context, subjectID uint) ([]models.Enrollment, error)
	FindByStudentAndSubject(ctx context.Context, studentID, subjectID uint) (*models.Enrollment, error)
	Delete(ctx context.Context, enrollmentID uint) error
	DeleteByStudentAndSubject(ctx context.Context, studentID, subjectID uint) error
}

type enrollmentRepository struct {
	db *gorm.DB
}

func NewEnrollmentRepository(db *gorm.DB) EnrollmentRepository {
	return &enrollmentRepository{db: db}
}

func (r *enrollmentRepository) Create(ctx context.Context, enrollment *models.Enrollment) error {
	return r.db.WithContext(ctx).Create(enrollment).Error
}

func (r *enrollmentRepository) FindByStudentID(ctx context.Context, studentID uint) ([]models.Enrollment, error) {
	var enrollments []models.Enrollment
	if err := r.db.WithContext(ctx).
		Preload("Subject").
		Preload("Subject.Teachers").
		Where("student_id = ?", studentID).
		Find(&enrollments).Error; err != nil {
		return nil, err
	}
	return enrollments, nil
}

func (r *enrollmentRepository) FindBySubjectID(ctx context.Context, subjectID uint) ([]models.Enrollment, error) {
	var enrollments []models.Enrollment
	if err := r.db.WithContext(ctx).
		Preload("Student").
		Preload("Student.Role").
		Where("subject_id = ?", subjectID).
		Find(&enrollments).Error; err != nil {
		return nil, err
	}
	return enrollments, nil
}

func (r *enrollmentRepository) FindByStudentAndSubject(ctx context.Context, studentID, subjectID uint) (*models.Enrollment, error) {
	var enrollment models.Enrollment
	if err := r.db.WithContext(ctx).
		Where("student_id = ? AND subject_id = ?", studentID, subjectID).
		First(&enrollment).Error; err != nil {
		return nil, err
	}
	return &enrollment, nil
}

func (r *enrollmentRepository) Delete(ctx context.Context, enrollmentID uint) error {
	return r.db.WithContext(ctx).Delete(&models.Enrollment{}, enrollmentID).Error
}

func (r *enrollmentRepository) DeleteByStudentAndSubject(ctx context.Context, studentID, subjectID uint) error {
	return r.db.WithContext(ctx).
		Where("student_id = ? AND subject_id = ?", studentID, subjectID).
		Delete(&models.Enrollment{}).Error
}
