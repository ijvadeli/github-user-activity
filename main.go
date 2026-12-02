package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	// Create global client
	client := &http.Client{}

	// Get username from user input
	fmt.Println("Enter user:")
	var username string
	fmt.Scanln(&username)

	// The API URL leading to GitHub API events endpoint
	eventKey := "https://api.github.com/users/" + username + "/events"

	// Get response from API URL
	resp, err := client.Get(eventKey)
	if err != nil {
		fmt.Print(err.Error())
		os.Exit(1)
	}

	defer resp.Body.Close()

	// Get the body from response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Print(err.Error())
		os.Exit(1)
	}

	// Print result
	fmt.Println(string(body))
}
