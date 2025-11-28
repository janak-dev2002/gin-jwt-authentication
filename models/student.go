package models

type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Grade string `json:"grade"`
}

var Students = []Student{
	{ID: 1, Name: "Alice", Grade: "A"},
	{ID: 2, Name: "Bob", Grade: "B"},
}
