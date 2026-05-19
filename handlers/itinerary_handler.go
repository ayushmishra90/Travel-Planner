package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"itinerary-api/models"
	"itinerary-api/services"
	"itinerary-api/utils"
)

// ItineraryHandler handles HTTP requests for itineraries
type ItineraryHandler struct {
	itineraryService *services.ItineraryService
	pdfService       *services.PDFService
}

// NewItineraryHandler creates a new handler
func NewItineraryHandler(itineraryService *services.ItineraryService, pdfService *services.PDFService) *ItineraryHandler {
	return &ItineraryHandler{
		itineraryService: itineraryService,
		pdfService:       pdfService,
	}
}

// CreateItinerary handles POST /api/itineraries
func (h *ItineraryHandler) CreateItinerary(w http.ResponseWriter, r *http.Request) {
	var itinerary models.Itinerary
	
	if err := json.NewDecoder(r.Body).Decode(&itinerary); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	created, err := h.itineraryService.Create(&itinerary)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, created)
}

// GetItinerary handles GET /api/itineraries/{id}
func (h *ItineraryHandler) GetItinerary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	itinerary, err := h.itineraryService.GetByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, itinerary)
}

// GetAllItineraries handles GET /api/itineraries
func (h *ItineraryHandler) GetAllItineraries(w http.ResponseWriter, r *http.Request) {
	itineraries := h.itineraryService.GetAll()
	utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"count":       len(itineraries),
		"itineraries": itineraries,
	})
}

// GetUserItineraries handles GET /api/users/{user_id}/itineraries
func (h *ItineraryHandler) GetUserItineraries(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	itineraries := h.itineraryService.GetByUserID(userID)
	utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":     userID,
		"count":       len(itineraries),
		"itineraries": itineraries,
	})
}

// UpdateItinerary handles PUT /api/itineraries/{id}
func (h *ItineraryHandler) UpdateItinerary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var itinerary models.Itinerary
	if err := json.NewDecoder(r.Body).Decode(&itinerary); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	updated, err := h.itineraryService.Update(id, &itinerary)
	if err != nil {
		if err.Error() == "itinerary not found" {
			utils.RespondError(w, http.StatusNotFound, err.Error())
		} else {
			utils.RespondError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, updated)
}

// DeleteItinerary handles DELETE /api/itineraries/{id}
func (h *ItineraryHandler) DeleteItinerary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	err := h.itineraryService.Delete(id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]string{
		"message": "Itinerary deleted successfully",
		"id":      id,
	})
}

// GeneratePDF handles POST /api/itineraries/{id}/pdf
func (h *ItineraryHandler) GeneratePDF(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Get itinerary
	itinerary, err := h.itineraryService.GetByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err.Error())
		return
	}

	// Generate PDF
	filepath, err := h.pdfService.GeneratePDF(itinerary)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to generate PDF: "+err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]string{
		"message":  "PDF generated successfully",
		"filepath": filepath,
		"id":       id,
	})
}