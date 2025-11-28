package controllers

import (
	"gin-jwt-auth/models"
	"gin-jwt-auth/utils"

	"github.com/gin-gonic/gin"
)

func Signup(c *gin.Context) {
	
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	// Hash password
	hashed, _ := utils.HashPassword(body.Password)

	// Create user
	user := models.User{
		ID:       len(models.Users) + 1,
		Email:    body.Email,
		Password: hashed,
	}
	models.Users = append(models.Users, user)

	c.JSON(201, gin.H{"message": "User created"})
}

func Login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	c.BindJSON(&body)

	// Find user
	var found models.User
	for _, u := range models.Users {
		if u.Email == body.Email {
			found = u
			break
		}
	}

	if found.ID == 0 {
		c.JSON(400, gin.H{"error": "User not found"})
		return
	}

	if !utils.CheckPassword(found.Password, body.Password) {
		c.JSON(400, gin.H{"error": "Invalid password"})
		return
	}

	token, _ := utils.GenerateToken(found.ID)

	c.JSON(200, gin.H{
		"token": token,
	})
}

func Profile(c *gin.Context) {
	userID := c.GetInt("user_id")

	c.JSON(200, gin.H{
		"message": "Profile accessed",
		"user_id": userID,
	})
}
