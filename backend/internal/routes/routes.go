package routes

import (
	"net/http"
	"amit-webdev-api/internal/handlers"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/courses", handlers.GetCourses)
	mux.HandleFunc("GET /api/courses/{course}", handlers.GetCourseIndex)
	mux.HandleFunc("GET /api/courses/{course}/{slug}", handlers.GetLesson)
	return mux
}