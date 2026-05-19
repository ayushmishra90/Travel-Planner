package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"itinerary-api/handlers"
	"itinerary-api/services"
)

func main() {
	// Ensure output directory exists
	if err := os.MkdirAll("./output", 0755); err != nil {
		log.Fatal("Failed to create output directory:", err)
	}

	// Initialize services
	itineraryService := services.NewItineraryService()
	pdfService := services.NewPDFService()

	// Initialize handlers
	itineraryHandler := handlers.NewItineraryHandler(itineraryService, pdfService)

	// Setup router
	router := mux.NewRouter()
	
	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}).Methods("GET")

	// Itinerary routes
	router.HandleFunc("/api/itineraries", itineraryHandler.CreateItinerary).Methods("POST")
	router.HandleFunc("/api/itineraries", itineraryHandler.GetAllItineraries).Methods("GET")
	router.HandleFunc("/api/itineraries/{id}", itineraryHandler.GetItinerary).Methods("GET")
	router.HandleFunc("/api/itineraries/{id}", itineraryHandler.UpdateItinerary).Methods("PUT")
	router.HandleFunc("/api/itineraries/{id}", itineraryHandler.DeleteItinerary).Methods("DELETE")
	router.HandleFunc("/api/itineraries/{id}/pdf", itineraryHandler.GeneratePDF).Methods("POST")
	
	// User-specific routes
	router.HandleFunc("/api/users/{user_id}/itineraries", itineraryHandler.GetUserItineraries).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}