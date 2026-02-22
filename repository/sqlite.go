package repository

import (
	"CourseManagement/models"

	"gorm.io/gorm"
)

type SQLiteStore struct {
	DB *gorm.DB
}

func (s *SQLiteStore) GetAll() []models.Course {
	var courses []models.Course
	s.DB.Find(&courses)
	return courses
}
