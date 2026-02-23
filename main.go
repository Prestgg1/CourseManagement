package main

import (
	"CourseManagement/models"
	"CourseManagement/repository"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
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

func (h *CourseHandler) createCourse(c fiber.Ctx) error {
	course := new(models.Course)

	if err := c.Bind().Body(course); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Veri okunamadı", "err": err})
	}
	h.store.Add(*course)
	h.notificationChan <- course.Title

	return c.Status(201).JSON(course)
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
		fmt.Printf("Background Service...\n", msg)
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
	db, err := gorm.Open(sqlite.Open("courses.db"), &gorm.Config{})
	if err != nil {
		panic("Veritabanına bağlanılamadı!")
	}
	db.AutoMigrate(&models.Course{})
	store := &repository.SQLiteStore{DB: db}
	nChan := make(chan string)
	handler := &CourseHandler{store: store, notificationChan: nChan}
	go emailWorker(nChan)
	app := fiber.New()
	app.Get("/courses", handler.GetCourses)
	app.Post("/create-course", handler.createCourse)
	app.Listen(":8080")
}
