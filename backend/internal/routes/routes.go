package routes

import (
	"amit-webdev-api/internal/handlers"
	"net/http"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/courses", handlers.GetCourses)
	mux.HandleFunc("GET /api/courses/{course}", handlers.GetCourseIndex)
	mux.HandleFunc("GET /api/courses/{course}/{slug}", handlers.GetLesson)
	mux.HandleFunc("/api/run", handlers.RunCodeHandler)
	return mux
}
