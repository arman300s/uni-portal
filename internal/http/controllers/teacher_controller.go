package controllers

import (
	"net/http"

	"github.com/arman300s/uni-portal/internal/core/contracts"
	"github.com/arman300s/uni-portal/internal/core/services"
	"github.com/arman300s/uni-portal/pkg/middleware"
)

// TeacherController exposes teacher-specific endpoints.
type TeacherController struct {
	subjectService    *services.SubjectService
	enrollmentService *services.EnrollmentService
}

func NewTeacherController(
	subjectService *services.SubjectService,
	enrollmentService *services.EnrollmentService,
) *TeacherController {
	return &TeacherController{
		subjectService:    subjectService,
		enrollmentService: enrollmentService,
	}
}

// ListMySubjects godoc
// @Summary List teacher subjects
// @Tags teacher-subjects
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} contracts.SubjectDTO
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /teacher/subjects [get]
func (c *TeacherController) ListMySubjects(w http.ResponseWriter, r *http.Request) {
	teacherID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	subjects, err := c.subjectService.ListSubjectsForTeacher(r.Context(), teacherID)
	if err != nil {
		handleSubjectError(w, err)
		return
	}

	resp := make([]contracts.SubjectDTO, 0, len(subjects))
	for _, s := range subjects {
		resp = append(resp, contracts.SubjectDTO{
			ID:          s.ID,
			Name:        s.Name,
			Description: s.Description,
			Teachers:    extractTeacherNames(s.Teachers),
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

// ListSubjectStudents godoc
// @Summary List students enrolled in a subject
// @Tags teacher-enrollments
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Subject ID"
// @Success 200 {array} contracts.EnrollmentDTO
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /teacher/subjects/{id}/students [get]
func (c *TeacherController) ListSubjectStudents(w http.ResponseWriter, r *http.Request) {
	subjectID, err := parseSubjectID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	enrollments, err := c.enrollmentService.ListSubjectEnrollments(r.Context(), subjectID)
	if err != nil {
		handleEnrollmentError(w, err)
		return
	}

	resp := make([]contracts.EnrollmentDTO, 0, len(enrollments))
	for _, e := range enrollments {
		role := ""
		if e.Student.Role != nil {
			role = e.Student.Role.Name
		}
		resp = append(resp, contracts.EnrollmentDTO{
			ID:        e.ID,
			StudentID: e.StudentID,
			SubjectID: e.SubjectID,
			Student: contracts.UserDTO{
				ID:    e.Student.ID,
				Name:  e.Student.Name,
				Email: e.Student.Email,
				Role:  role,
			},
			CreatedAt: e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	writeJSON(w, http.StatusOK, resp)
}
