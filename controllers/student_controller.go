package controllers

import (
	"gin-jwt-auth/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetStudents(c *gin.Context) {
	gradeFilter := c.Query("grade")
	limit := c.DefaultQuery("limit", "10")
	_ = limit

	if gradeFilter == "" {
		c.JSON(http.StatusOK, models.Students)
		return
	}

	var filtered []models.Student
	for _, s := range models.Students {
		if strings.EqualFold(s.Grade, gradeFilter) {
			filtered = append(filtered, s)
		}
	}
	c.JSON(http.StatusOK, filtered)
}

func CreateStudent(c *gin.Context) {

	var body struct {
		Name  string `json:"name"`
		Grade string `json:"grade"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, "error JSON")
	}

	student := models.Student{
		ID:    len(models.Students) + 1,
		Name:  body.Name,
		Grade: body.Grade,
	}
	models.Students = append(models.Students, student)
	c.JSON(http.StatusCreated, student)

}
