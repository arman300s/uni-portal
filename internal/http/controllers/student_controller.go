package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/arman300s/uni-portal/internal/core/contracts"
	"github.com/arman300s/uni-portal/internal/core/services"
	"github.com/arman300s/uni-portal/internal/models"
	"github.com/arman300s/uni-portal/pkg/middleware"
)

// StudentController exposes student endpoints.
type StudentController struct {
	subjectService    *services.SubjectService
	enrollmentService *services.EnrollmentService
}

func NewStudentController(
	subjectService *services.SubjectService,
	enrollmentService *services.EnrollmentService,
) *StudentController {
	return &StudentController{
		subjectService:    subjectService,
		enrollmentService: enrollmentService,
	}
}

// ListSubjects godoc
// @Summary List all available subjects
// @Tags student-subjects
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} contracts.SubjectDTO
// @Failure 500 {object} ErrorResponse
// @Router /student/subjects [get]
func (c *StudentController) ListSubjects(w http.ResponseWriter, r *http.Request) {
	subjects, err := c.subjectService.ListSubjects(r.Context())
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

// EnrollInSubject godoc
// @Summary Enroll in a subject
// @Tags student-enrollments
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param enrollment body contracts.EnrollmentInput true "Enrollment data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /student/enrollments [post]
func (c *StudentController) EnrollInSubject(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	var input contracts.EnrollmentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	enrollment, err := c.enrollmentService.EnrollStudent(r.Context(), studentID, input)
	if err != nil {
		handleEnrollmentError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "successfully enrolled in subject",
		"enrollment": map[string]interface{}{
			"id":         enrollment.ID,
			"subject_id": enrollment.SubjectID,
			"student_id": enrollment.StudentID,
		},
	})
}

// ListMyEnrollments godoc
// @Summary List my enrollments
// @Tags student-enrollments
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} contracts.EnrollmentDTO
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /student/enrollments [get]
func (c *StudentController) ListMyEnrollments(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	enrollments, err := c.enrollmentService.ListStudentEnrollments(r.Context(), studentID)
	if err != nil {
		handleEnrollmentError(w, err)
		return
	}

	resp := make([]contracts.EnrollmentDTO, 0, len(enrollments))
	for _, e := range enrollments {
		teachers := extractTeacherNames(e.Subject.Teachers)
		resp = append(resp, contracts.EnrollmentDTO{
			ID:        e.ID,
			StudentID: e.StudentID,
			SubjectID: e.SubjectID,
			Subject: contracts.SubjectDTO{
				ID:          e.Subject.ID,
				Name:        e.Subject.Name,
				Description: e.Subject.Description,
				Teachers:    teachers,
			},
			CreatedAt: e.CreatedAt.Format(time.RFC3339),
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

// UnenrollFromSubject godoc
// @Summary Unenroll from a subject
// @Tags student-enrollments
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Subject ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /student/enrollments/{id} [delete]
func (c *StudentController) UnenrollFromSubject(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	subjectID, err := parseSubjectID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	if err := c.enrollmentService.UnenrollStudent(r.Context(), studentID, subjectID); err != nil {
		handleEnrollmentError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "successfully unenrolled from subject"})
}

func extractTeacherNames(teachers []models.User) []string {
	names := make([]string, 0, len(teachers))
	for _, t := range teachers {
		names = append(names, t.Name)
	}
	return names
}

func handleEnrollmentError(w http.ResponseWriter, err error) {
	switch e := err.(type) {
	case contracts.ValidationErrors:
		writeError(w, http.StatusBadRequest, "validation failed", e)
		return
	}

	switch err {
	case contracts.ErrEnrollmentNotFound:
		writeError(w, http.StatusNotFound, err.Error(), nil)
	case contracts.ErrAlreadyEnrolled:
		writeError(w, http.StatusConflict, err.Error(), nil)
	case contracts.ErrNotEnrolled:
		writeError(w, http.StatusNotFound, err.Error(), nil)
	case contracts.ErrSubjectNotFound:
		writeError(w, http.StatusNotFound, err.Error(), nil)
	case contracts.ErrInvalidStudentRole:
		writeError(w, http.StatusBadRequest, err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "internal server error", nil)
	}
}
