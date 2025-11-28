package main

import (
	"gin-jwt-auth/controllers"
	"gin-jwt-auth/middleware"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()
	// Public routes
	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	// Protected routes
	auth := r.Group("/api")
	auth.Use(middleware.JWTAuth())

	auth.GET("/profile", controllers.Profile)
	auth.GET("/students", controllers.GetStudents)
	auth.POST("/students", controllers.CreateStudent)

	r.Run(":8080")
}
