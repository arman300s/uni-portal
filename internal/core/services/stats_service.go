package services

import (
	"context"

	"github.com/arman300s/uni-portal/internal/core/repositories"
	"github.com/arman300s/uni-portal/pkg/db"
)

// StatsService provides statistics for admin
type StatsService struct {
	enrollments repositories.EnrollmentRepository
	subjects    repositories.SubjectRepository
	users       repositories.UserRepository
}

func NewStatsService(
	enrollments repositories.EnrollmentRepository,
	subjects repositories.SubjectRepository,
	users repositories.UserRepository,
) *StatsService {
	return &StatsService{
		enrollments: enrollments,
		subjects:    subjects,
		users:       users,
	}
}

// StatsDTO represents statistics data
type StatsDTO struct {
	TotalUsers       int64 `json:"total_users"`
	TotalStudents    int64 `json:"total_students"`
	TotalTeachers    int64 `json:"total_teachers"`
	TotalAdmins      int64 `json:"total_admins"`
	TotalSubjects    int64 `json:"total_subjects"`
	TotalEnrollments int64 `json:"total_enrollments"`
}

func (s *StatsService) GetStats(ctx context.Context) (*StatsDTO, error) {
	var stats StatsDTO

	// Count total users
	if err := db.DB.WithContext(ctx).Model(&struct{}{}).Table("users").Count(&stats.TotalUsers).Error; err != nil {
		return nil, err
	}

	// Count users by role
	var roleCounts []struct {
		RoleName string
		Count    int64
	}
	if err := db.DB.WithContext(ctx).
		Table("users").
		Select("roles.name as role_name, COUNT(*) as count").
		Joins("LEFT JOIN roles ON users.role_id = roles.id").
		Group("roles.name").
		Scan(&roleCounts).Error; err != nil {
		return nil, err
	}

	for _, rc := range roleCounts {
		switch rc.RoleName {
		case "student":
			stats.TotalStudents = rc.Count
		case "teacher":
			stats.TotalTeachers = rc.Count
		case "admin":
			stats.TotalAdmins = rc.Count
		}
	}

	// Count subjects
	if err := db.DB.WithContext(ctx).Model(&struct{}{}).Table("subjects").Count(&stats.TotalSubjects).Error; err != nil {
		return nil, err
	}

	// Count enrollments
	if err := db.DB.WithContext(ctx).Model(&struct{}{}).Table("enrollments").Count(&stats.TotalEnrollments).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}
