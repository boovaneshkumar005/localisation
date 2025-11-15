package main

import (
	"fmt"
	"log"
	"net/http"
	"i18n-backend-demo/handlers"
)

func main() {
	// Initialize i18n bundle
	if err := handlers.InitBundle(); err != nil {
		log.Fatal("Failed to initialize i18n bundle:", err)
	}

	// Register route: GET /translations/{lang}
	http.HandleFunc("GET /translations/{lang}", handlers.GetTranslations)

	// Start server on port 8080
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET http://localhost:8080/translations/en")
	fmt.Println("  GET http://localhost:8080/translations/ta")
	fmt.Println("  GET http://localhost:8080/translations/hi")
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

