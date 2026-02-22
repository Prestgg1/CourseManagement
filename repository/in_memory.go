package repository

import (
	"CourseManagement/models"
)

type InMemoryStore struct {
	Courses []models.Course
}

func (s *InMemoryStore) GetAll() []models.Course {
	return s.Courses
}
func (s *InMemoryStore) GetByID(id int) (models.Course, bool) {
	for _, c := range s.Courses {
		if c.ID == id {
			return c, true
		}
	}
	return models.Course{}, false
}
func (s *InMemoryStore) Add(course models.Course) models.Course {
	s.Courses = append(s.Courses, course)
	return course
}
