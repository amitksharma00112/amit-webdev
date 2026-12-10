package handlers

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type AdminHandler struct {
	ContentDir string
	AdminToken string
}

type saveCourseRequest struct {
	OldSlug     string `json:"oldSlug"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Order       int    `json:"order"`
}

type CourseMeta struct {
	Slug        string       `json:"slug"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Order       int          `json:"order"`
	Lessons     []LessonItem `json:"lessons,omitempty"`
}

type LessonItem struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Order   int    `json:"order"`
	Content string `json:"content,omitempty"`
}

func NewAdminHandler(contentDir string) *AdminHandler {
	token := os.Getenv("ADMIN_TOKEN")
	if token == "" {
		token = "admin123" // Production mein .env / systemd se strong ADMIN_TOKEN set karna
	}
	return &AdminHandler{
		ContentDir: contentDir,
		AdminToken: token,
	}
}

func (h *AdminHandler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := strings.TrimPrefix(auth, "Bearer ")
		if subtle.ConstantTimeCompare([]byte(token), []byte(h.AdminToken)) != 1 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (h *AdminHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare([]byte(body.Token), []byte(h.AdminToken)) != 1 {
		http.Error(w, "Invalid admin password/token", http.StatusUnauthorized)
		return
	}
	writeAdminJSON(w, map[string]any{"ok": true})
}

func (h *AdminHandler) ListCourses(w http.ResponseWriter, r *http.Request) {
	coursesDir := filepath.Join(h.ContentDir, "courses")
	_ = os.MkdirAll(coursesDir, 0755)

	entries, err := os.ReadDir(coursesDir)
	if err != nil {
		http.Error(w, "Failed to read courses directory", http.StatusInternalServerError)
		return
	}

	var courses []CourseMeta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		meta := h.readCourseMeta(slug)
		meta.Lessons = h.readLessonsList(slug)
		courses = append(courses, meta)
	}

	sort.Slice(courses, func(i, j int) bool {
		if courses[i].Order == courses[j].Order {
			return courses[i].Slug < courses[j].Slug
		}
		return courses[i].Order < courses[j].Order
	})

	writeAdminJSON(w, courses)
}

func (h *AdminHandler) DeleteCourse(w http.ResponseWriter, r *http.Request, courseSlug string) {
	if !slugRegex.MatchString(courseSlug) {
		http.Error(w, "Invalid course slug", http.StatusBadRequest)
		return
	}
	target := filepath.Join(h.ContentDir, "courses", courseSlug)
	if err := os.RemoveAll(target); err != nil {
		http.Error(w, "Failed to delete course", http.StatusInternalServerError)
		return
	}
	writeAdminJSON(w, map[string]any{"ok": true})
}

func (h *AdminHandler) GetLesson(w http.ResponseWriter, r *http.Request, courseSlug, lessonSlug string) {
	if !slugRegex.MatchString(courseSlug) || !slugRegex.MatchString(lessonSlug) {
		http.Error(w, "Invalid slug", http.StatusBadRequest)
		return
	}
	mdPath := filepath.Join(h.ContentDir, "courses", courseSlug, lessonSlug+".md")
	raw, err := os.ReadFile(mdPath)
	if err != nil {
		http.Error(w, "Lesson not found", http.StatusNotFound)
		return
	}

	item := parseFrontmatter(lessonSlug, string(raw))
	writeAdminJSON(w, item)
}

func (h *AdminHandler) SaveLesson(w http.ResponseWriter, r *http.Request, courseSlug string) {
	if !slugRegex.MatchString(courseSlug) {
		http.Error(w, "Invalid course slug", http.StatusBadRequest)
		return
	}

	var req struct {
		OldSlug string `json:"oldSlug"`
		Slug    string `json:"slug"`
		Title   string `json:"title"`
		Order   int    `json:"order"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	req.Title = strings.TrimSpace(req.Title)
	if !slugRegex.MatchString(req.Slug) || req.Title == "" {
		http.Error(w, "Valid lesson slug and title are required", http.StatusBadRequest)
		return
	}

	coursePath := filepath.Join(h.ContentDir, "courses", courseSlug)
	if err := os.MkdirAll(coursePath, 0755); err != nil {
		http.Error(w, "Course directory error", http.StatusInternalServerError)
		return
	}

	// Remove old file if slug was renamed
	if req.OldSlug != "" && req.OldSlug != req.Slug && slugRegex.MatchString(req.OldSlug) {
		_ = os.Remove(filepath.Join(coursePath, req.OldSlug+".md"))
	}

	fullMd := fmt.Sprintf("---\ntitle: %s\nslug: %s\norder: %d\n---\n\n%s\n",
		req.Title,
		req.Slug,
		req.Order,
		strings.TrimSpace(req.Content),
	)

	mdPath := filepath.Join(coursePath, req.Slug+".md")
	if err := os.WriteFile(mdPath, []byte(fullMd), 0644); err != nil {
		http.Error(w, "Failed to write lesson file", http.StatusInternalServerError)
		return
	}

	writeAdminJSON(w, map[string]any{"ok": true, "slug": req.Slug})
}

func (h *AdminHandler) DeleteLesson(w http.ResponseWriter, r *http.Request, courseSlug, lessonSlug string) {
	if !slugRegex.MatchString(courseSlug) || !slugRegex.MatchString(lessonSlug) {
		http.Error(w, "Invalid slug", http.StatusBadRequest)
		return
	}
	mdPath := filepath.Join(h.ContentDir, "courses", courseSlug, lessonSlug+".md")
	if err := os.Remove(mdPath); err != nil {
		http.Error(w, "Failed to delete lesson", http.StatusInternalServerError)
		return
	}
	writeAdminJSON(w, map[string]any{"ok": true})
}

func (h *AdminHandler) readCourseMeta(slug string) CourseMeta {
	meta := CourseMeta{
		Slug:  slug,
		Title: strings.Title(strings.ReplaceAll(slug, "-", " ")),
		Order: 99,
	}
	raw, err := os.ReadFile(filepath.Join(h.ContentDir, "courses", slug, "course.json"))
	if err == nil {
		_ = json.Unmarshal(raw, &meta)
		if meta.Slug == "" {
			meta.Slug = slug
		}
	}
	return meta
}

func (h *AdminHandler) readLessonsList(courseSlug string) []LessonItem {
	coursePath := filepath.Join(h.ContentDir, "courses", courseSlug)
	files, err := os.ReadDir(coursePath)
	if err != nil {
		return nil
	}

	var list []LessonItem
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") {
			continue
		}
		slug := strings.TrimSuffix(f.Name(), ".md")
		raw, err := os.ReadFile(filepath.Join(coursePath, f.Name()))
		if err != nil {
			continue
		}
		item := parseFrontmatter(slug, string(raw))
		item.Content = "" // list mein content bhejne ki zaroorat nahi
		list = append(list, item)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Order == list[j].Order {
			return list[i].Slug < list[j].Slug
		}
		return list[i].Order < list[j].Order
	})
	return list
}

func parseFrontmatter(defaultSlug, raw string) LessonItem {
	item := LessonItem{
		Slug:  defaultSlug,
		Title: defaultSlug,
		Order: 1,
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		item.Content = strings.TrimSpace(normalized)
		return item
	}

	parts := strings.SplitN(normalized[4:], "\n---\n", 2)
	if len(parts) != 2 {
		item.Content = strings.TrimSpace(normalized)
		return item
	}

	for _, line := range strings.Split(parts[0], "\n") {
		kv := strings.SplitN(line, ":", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		switch key {
		case "title":
			item.Title = val
		case "slug":
			item.Slug = val
		case "order":
			if n, err := strconv.Atoi(val); err == nil {
				item.Order = n
			}
		}
	}
	item.Content = strings.TrimSpace(parts[1])
	return item
}

func writeAdminJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
func normalizeCourseName(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func (h *AdminHandler) courseNameExists(normalizedTitle, ignoreSlug string) bool {
	coursesRoot := filepath.Join(h.ContentDir, "courses")
	entries, err := os.ReadDir(coursesRoot)
	if err != nil {
		return false
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		if ignoreSlug != "" && slug == ignoreSlug {
			continue
		}
		meta := h.readCourseMeta(slug)
		if normalizeCourseName(meta.Title) == normalizedTitle {
			return true
		}
	}
	return false
}

func (h *AdminHandler) SaveCourse(w http.ResponseWriter, r *http.Request) {
	var req saveCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	req.OldSlug = strings.TrimSpace(strings.ToLower(req.OldSlug))
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	req.Title = strings.TrimSpace(req.Title)

	if !slugRegex.MatchString(req.Slug) || req.Title == "" {
		http.Error(w, "Valid slug (lowercase-hyphen) and title are required", http.StatusBadRequest)
		return
	}

	coursesRoot := filepath.Join(h.ContentDir, "courses")
	newCoursePath := filepath.Join(coursesRoot, req.Slug)

	// Block creating a new course if slug already exists
	if req.OldSlug == "" {
		if _, err := os.Stat(newCoursePath); err == nil {
			http.Error(w, "A course with this slug already exists", http.StatusConflict)
			return
		}
	} else if req.OldSlug != req.Slug {
		// Block renaming into an already taken slug
		if _, err := os.Stat(newCoursePath); err == nil {
			http.Error(w, "Target course slug already exists", http.StatusConflict)
			return
		}
	}

	// Block duplicate course name/title across other courses
	if h.courseNameExists(normalizeCourseName(req.Title), req.OldSlug) {
		http.Error(w, "A course with this name already exists", http.StatusConflict)
		return
	}

	if err := os.MkdirAll(newCoursePath, 0755); err != nil {
		http.Error(w, "Failed to create course folder", http.StatusInternalServerError)
		return
	}

	if req.OldSlug != "" && req.OldSlug != req.Slug && slugRegex.MatchString(req.OldSlug) {
		oldCoursePath := filepath.Join(coursesRoot, req.OldSlug)
		if entries, err := os.ReadDir(oldCoursePath); err == nil {
			for _, entry := range entries {
				if entry.IsDir() || entry.Name() == "course.json" {
					continue
				}
				src := filepath.Join(oldCoursePath, entry.Name())
				dst := filepath.Join(newCoursePath, entry.Name())
				if _, err := os.Stat(dst); os.IsNotExist(err) {
					_ = os.Rename(src, dst)
				}
			}
			_ = os.RemoveAll(oldCoursePath)
		}
	}

	metaBytes, _ := json.MarshalIndent(CourseMeta{
		Slug:        req.Slug,
		Title:       req.Title,
		Description: strings.TrimSpace(req.Description),
		Order:       req.Order,
	}, "", "  ")

	if err := os.WriteFile(filepath.Join(newCoursePath, "course.json"), metaBytes, 0644); err != nil {
		http.Error(w, "Failed to save course metadata", http.StatusInternalServerError)
		return
	}

	writeAdminJSON(w, map[string]any{"ok": true, "slug": req.Slug})
}

func (h *AdminHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		http.Error(w, "File too large (max 10MB)", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Image file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
	default:
		http.Error(w, "Only png, jpg, jpeg, webp, gif allowed", http.StatusBadRequest)
		return
	}

	uploadDir := filepath.Join(h.ContentDir, "uploads")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "Failed to create upload folder", http.StatusInternalServerError)
		return
	}

	safeName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dstPath := filepath.Join(uploadDir, safeName)

	outFile, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Failed to save image", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, file); err != nil {
		http.Error(w, "Failed to write image", http.StatusInternalServerError)
		return
	}

	writeAdminJSON(w, map[string]any{
		"ok":  true,
		"url": "/uploads/" + safeName,
	})
}
