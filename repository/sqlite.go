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

func (s *SQLiteStore) Add(course models.Course) models.Course {
	s.DB.Create(&course)
	return course
}

func (s *SQLiteStore) GetByID(id int) (models.Course, bool) {
	var course models.Course
	result := s.DB.First(&course, id)
	if result.Error != nil {
		return models.Course{}, false
	}
	return course, true
}
