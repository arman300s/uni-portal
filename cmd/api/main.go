package main

import (
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"go.uber.org/zap"

	_ "github.com/arman300s/uni-portal/cmd/api/docs"
	"github.com/arman300s/uni-portal/internal/core/repositories"
	"github.com/arman300s/uni-portal/internal/core/services"
	"github.com/arman300s/uni-portal/internal/http/controllers"
	"github.com/arman300s/uni-portal/internal/models"
	"github.com/arman300s/uni-portal/internal/seeder"
	"github.com/arman300s/uni-portal/pkg/cache"
	"github.com/arman300s/uni-portal/pkg/db"
	"github.com/arman300s/uni-portal/pkg/logger"
	"github.com/arman300s/uni-portal/pkg/middleware"
	"github.com/arman300s/uni-portal/pkg/queue"
)

func main() {
	// @title Uni Portal API
	// @version 1.0
	// @description API documentation for Uni Portal.
	// @host localhost:8079

	// @securityDefinitions.apikey ApiKeyAuth
	// @in header
	// @name Authorization

	if err := logger.Init(); err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
	defer logger.Logger.Sync()

	db.Connect()

	if err := cache.Init(); err != nil {
		logger.Fatal("failed to init redis", zap.Error(err))
	}

	redisAddr := os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT")
	queue.Init(redisAddr)

	if err := db.DB.AutoMigrate(&models.Role{}, &models.User{}, &models.Subject{}, &models.Enrollment{}); err != nil {
		logger.Fatal("failed to migrate", zap.Error(err))
	}

	seeder.SeedRoles(db.DB)
	seeder.SeedAdmin(db.DB)
	seeder.SeedTeachers(db.DB)
	seeder.SeedSubjects(db.DB)

	userRepo := repositories.NewUserRepository(db.DB)
	roleRepo := repositories.NewRoleRepository(db.DB)
	subjectRepo := repositories.NewSubjectRepository(db.DB)
	enrollmentRepo := repositories.NewEnrollmentRepository(db.DB)

	authService := services.NewAuthService(userRepo, roleRepo)
	userService := services.NewUserService(userRepo, roleRepo)
	subjectService := services.NewSubjectService(subjectRepo, userRepo)
	enrollmentService := services.NewEnrollmentService(enrollmentRepo, subjectRepo, userRepo)
	statsService := services.NewStatsService(enrollmentRepo, subjectRepo, userRepo)

	routeDeps := RouteDeps{
		Auth:         controllers.NewAuthController(authService),
		User:         controllers.NewUserController(userService, statsService),
		AdminSubject: controllers.NewAdminSubjectController(subjectService),
		Student:      controllers.NewStudentController(subjectService, enrollmentService),
		Teacher:      controllers.NewTeacherController(subjectService, enrollmentService),
	}

	r := mux.NewRouter()

	// Add logging middleware
	r.Use(middleware.LoggingMiddleware)
	// Add metrics middleware
	r.Use(middleware.MetricsMiddleware)

	SetupRoutes(r, routeDeps)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8079"
	}

	logger.Info("Server starting", zap.String("port", port))
	if err := http.ListenAndServe("0.0.0.0:"+port, r); err != nil {
		logger.Fatal("Server failed to start", zap.Error(err))
	}
}
