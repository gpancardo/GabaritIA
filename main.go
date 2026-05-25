package main

import "log"

func main() {
	_, err := InitDB("gabaritia.db")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	println("Database initialized successfully!")
}
