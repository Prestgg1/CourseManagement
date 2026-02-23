package models

import "gorm.io/gorm"

type Course struct {
	gorm.Model
	ID    int     `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
}

func (Course) TableName() string {
	return "courses"
}

var Courses = []Course{
	{ID: 1, Title: "Go Programlama", Price: 299.0},
	{ID: 2, Title: "Dart ve Flutter", Price: 150.0},
}

type CourseStore interface {
	GetAll() []Course
	GetByID(id int) (Course, bool)
	Add(Course) Course
}
