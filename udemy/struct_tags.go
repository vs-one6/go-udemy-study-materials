package main

import (
	"encoding/json"
	"fmt"
)

//Struct with tags for JSON serialization
type User struct {
	FirstName string `json:"first_name"`   // JSON key: first_name
	LastName  string `json:"last_name"`    // JSON key: last_name
	Age       int    `json:"age,omitempty"` // omitempty = skip if value is empty or zero
	Email     string `json:"email"`
}

func main() {
	// Create a User struct instance
	user := User{
		FirstName: "Vishnu",
		LastName:  "CS",
		Age:       24,
		Email:     "vishnu@example.com",
	}

	//  Convert struct to JSON
	jsonData, err := json.MarshalIndent(user, "", "  ")
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
		return
	}

	fmt.Println("JSON Output:")
	fmt.Println(string(jsonData))
}
