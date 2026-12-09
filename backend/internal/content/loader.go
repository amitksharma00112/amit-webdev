package content 

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type CourseSummary struct {
	Slug		string `json:"slug"`
	Title		string `json:"title"`
	Description	string `json:"description"`
	LessonCount	int    `json:"lesson_count"`
}

type LessonNav struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type Lesson struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Order  int    `json:"order"`
	Content string `json:"content"`
	Prev    *LessonNav `json:"prev,omitempty"`
	Next    *LessonNav `json:"next,omitempty"`
}

type CourseDetails struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Lessons     []Lesson `json:"lessons"`
}

func ListCourses(baseDir string) ([]CourseSummary, error) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return nil, err
	}

	var courses []CourseSummary
	for _ , entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		coursePath := filepath.Join(baseDir, slug)
		meta := readCourseMeta(coursePath,slug)
		Lessons , _ := readAllLessons(coursePath,false)
		 
		courses = append(courses, CourseSummary{
			Slug:        slug,
			Title:       meta.Title,
			Description: meta.Description,
			LessonCount: len(Lessons),
		})
	}
	return courses, nil
}


func LoadCourseIndex(baseDir, courseSlug string) (CourseDetails, error) {
	coursePath := filepath.Join(baseDir, courseSlug)
	if _,err := os.Stat(coursePath); err!= nil {
		return CourseDetails{}, err
	}
	meta := readCourseMeta(coursePath,courseSlug)
	Lessons, err := readAllLessons(coursePath,true)
	if err != nil {
		return CourseDetails{}, err
	}
	return CourseDetails{
		Slug:        courseSlug,
		Title:       meta.Title,
		Description: meta.Description,
		Lessons:     Lessons,
	}, nil
}

func LoadLesson(baseDir, courseSlug, lessonSlug string) (Lesson, error) {
	coursePath := filepath.Join(baseDir, courseSlug)
	if _, err := os.Stat(coursePath); err != nil {
		return Lesson{}, err
	}
	lessons, err := readAllLessons(coursePath,true)
	if err != nil {
		return Lesson{}, err
	}
	for i, lesson := range lessons {
		if lesson.Slug == lessonSlug {
			if i > 0 {
				lesson.Prev = &LessonNav{Slug: lessons[i-1].Slug, Title: lessons[i-1].Title}
			}
			if i < len(lessons)-1 {
				lesson.Next = &LessonNav{Slug: lessons[i+1].Slug, Title: lessons[i+1].Title}
			}
			return lesson, nil
		}
	}
	return Lesson{}, errors.New("lesson not found")
}

func readCourseMeta(coursePath, fallbackTitle string) CourseSummary {
	meta := CourseSummary{Title: fallbackTitle}
	data , err := os.ReadFile(filepath.Join(coursePath, "course.json"))
	if err == nil {
		_ = json.Unmarshal(data, &meta)
	}
	return meta
}


func readAllLessons(dir string, includeBody bool) ([]Lesson, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var lessons []Lesson
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		raw , err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		l := parseMarkdown(string(raw),entry.Name(),includeBody)
		lessons = append(lessons, l)
	}
	sort.Slice(lessons, func(i, j int) bool {
		return lessons[i].Order < lessons[j].Order
	})
	return lessons, nil
}

func parseMarkdown(raw, filename string, includeBody bool) Lesson {
	lesson := Lesson{
		Title:   strings.TrimSuffix(filename, ".md"),
		Slug:    strings.TrimSuffix(filename, ".md"),
		Order:  999,
	}

	parts := strings.SplitN(raw, "---", 3)
	if len(parts) < 3 {
		if includeBody {
			lesson.Content = strings.TrimSpace(raw)
		}
		return lesson
	}

	for _, line := range strings.Split(strings.TrimSpace(parts[1]), "\n") {
		kv := strings.SplitN(line, ":", 2)
		if len(kv) != 2 {
			continue
		}
		key, val := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		switch key {
		case "title":
			lesson.Title = val
		case "slug":
			lesson.Slug = val
		case "order":
			if n, err := strconv.Atoi(val); err == nil {
				lesson.Order = n
			}
		}
	}

	if includeBody {
		lesson.Content = strings.TrimSpace(parts[2])
	}
	return lesson
}