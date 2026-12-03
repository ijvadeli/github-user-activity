package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Event stores info about the user from JSON GitHub API
type Event struct {
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`

	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
}

func main() {
	// Create global client
	client := &http.Client{}

	// Divider for between content
	divider := "-----------------------------------"

	// Get username from user input
	fmt.Println("Enter user:")
	var username string
	fmt.Scanln(&username)

	// The API URL leading to GitHub API events endpoint
	eventKey := "https://api.github.com/users/" + username + "/events"

	// Get response from API URL
	resp, err := client.Get(eventKey)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	// Use the Event struct for events
	var events []Event

	// Get the body from response
	err = json.NewDecoder(resp.Body).Decode(&events)
	if err != nil {
		panic(err)
	}

	// Print result
	for _, event := range events {
		fmt.Println("=> Type:      ", event.Type)
		fmt.Println("=> Created at:", event.CreatedAt)
		fmt.Println("=> On:        ", event.Repo.Name)
		fmt.Println(divider)
	}
}
