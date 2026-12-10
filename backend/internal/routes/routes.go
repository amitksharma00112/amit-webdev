package routes

import (
	"amit-webdev-api/internal/config"
	"amit-webdev-api/internal/handlers"
	"net/http"
	"path/filepath"
	"strings"
)

func RegisterRoutes() *http.ServeMux {
	cfg := config.Load()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/courses", handlers.GetCourses)
	mux.HandleFunc("GET /api/courses/{course}", handlers.GetCourseIndex)
	mux.HandleFunc("GET /api/courses/{course}/{slug}", handlers.GetLesson)
	mux.HandleFunc("/api/run", handlers.RunCodeHandler)

	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(filepath.Join(cfg.ContentDir, "uploads")))))
	adminHandler := handlers.NewAdminHandler(cfg.ContentDir)
	mux.HandleFunc("/api/admin/upload", adminHandler.AuthMiddleware(adminHandler.UploadImage))
	mux.HandleFunc("/api/admin/login", adminHandler.Login)

	mux.HandleFunc("/api/admin/courses", adminHandler.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			adminHandler.ListCourses(w, r)
		case http.MethodPost:
			adminHandler.SaveCourse(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	mux.HandleFunc("/api/admin/courses/", adminHandler.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Expected paths:
		// /api/admin/courses/{courseSlug}
		// /api/admin/courses/{courseSlug}/lessons
		// /api/admin/courses/{courseSlug}/lessons/{lessonSlug}
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/admin/courses/")
		parts := strings.Split(strings.Trim(trimmed, "/"), "/")

		if len(parts) == 1 && parts[0] != "" {
			if r.Method == http.MethodDelete {
				adminHandler.DeleteCourse(w, r, parts[0])
				return
			}
		}

		if len(parts) == 2 && parts[1] == "lessons" {
			if r.Method == http.MethodPost {
				adminHandler.SaveLesson(w, r, parts[0])
				return
			}
		}

		if len(parts) == 3 && parts[1] == "lessons" {
			switch r.Method {
			case http.MethodGet:
				adminHandler.GetLesson(w, r, parts[0], parts[2])
				return
			case http.MethodDelete:
				adminHandler.DeleteLesson(w, r, parts[0], parts[2])
				return
			}
		}

		http.NotFound(w, r)
	}))
	return mux
}
