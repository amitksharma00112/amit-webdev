package handlers

import (
	"amit-webdev-api/internal/content"
	"encoding/json"
	"net/http"
)

const coursesBaseDir = "./content/courses"

func GetCourses(w http.ResponseWriter, r *http.Request) {
	courses, err := content.ListCourses(coursesBaseDir)
	if err != nil {
		http.Error(w, "Failed to list courses", http.StatusInternalServerError)
		return
	}
	writeJSON(w, courses)
}

func GetCourseIndex(w http.ResponseWriter, r *http.Request) {
	courseSlug := r.PathValue("course")
	detail, err := content.LoadCourseIndex(coursesBaseDir, courseSlug)
	if err != nil {
		http.Error(w, "Course not found", http.StatusNotFound)
		return
	}
	writeJSON(w, detail)
}

func GetLesson(w http.ResponseWriter, r *http.Request) {
	courseSlug := r.PathValue("course")
	lessonSlug := r.PathValue("slug")
	lesson, err := content.LoadLesson(coursesBaseDir, courseSlug, lessonSlug)
	if err != nil {
		http.Error(w, "Lesson not found", http.StatusNotFound)
		return
	}
	writeJSON(w, lesson)
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}