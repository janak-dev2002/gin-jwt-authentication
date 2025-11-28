package models

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"` // Exclude password from JSON responses
}

var Users = []User{
	// Example seeded user
	{ID: 1, Email: "admin@example.com", Password: "$2a$12$xxxxxxxxxxxxxxxxxxxx"}, 
}
