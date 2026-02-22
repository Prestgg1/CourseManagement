package main

import (
	"CourseManagement/models"
	"CourseManagement/repository"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type CourseHandler struct {
	store            models.CourseStore
	notificationChan chan string
}

func (h *CourseHandler) GetCourses(w http.ResponseWriter, r *http.Request) {
	list := h.store.GetAll()
	json.NewEncoder(w).Encode(list)
}

func (h *CourseHandler) GetCourseByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	course, found := h.store.GetByID(id)
	if found {
		json.NewEncoder(w).Encode(course)
		return
	}
	http.Error(w, "Course not found", http.StatusNotFound)
}

func (h *CourseHandler) createCourse(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	var course models.Course
	json.NewDecoder(r.Body).Decode(&course)
	h.store.Add(course)
	h.notificationChan <- course.Title
	json.NewEncoder(w).Encode(course)
}
func loggerMiddleWare(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Request received")
		fmt.Println("Method:", r.Method)
		if r.Header.Get("Authorization") == "admin_token" {
			fmt.Println("Admin token is valid")
		}
		next(w, r)
	})
}
func emailWorker(c chan string) {
	for msg := range c {
		fmt.Printf("Arka plan işlemi: %s için e-posta gönderiliyor...\n", msg)
	}
}

func authMiddleWare(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "admin_token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	})
}

func main() {
	store := &repository.InMemoryStore{}
	nChan := make(chan string)
	handler := &CourseHandler{store: store, notificationChan: nChan}
	go emailWorker(nChan)
	http.HandleFunc("/courses", loggerMiddleWare(handler.GetCourses))
	http.HandleFunc("/course-detail", loggerMiddleWare(handler.GetCourseByID))
	http.HandleFunc("/create-course", authMiddleWare(handler.createCourse))
	fmt.Println("Sunucu 8080 portunda başlıyor...")
	http.ListenAndServe(":8080", nil)
}
