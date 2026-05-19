package services

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"itinerary-api/models"
)

// ItineraryService handles business logic for itineraries
type ItineraryService struct {
	mu          sync.RWMutex
	itineraries map[string]*models.Itinerary
}

// NewItineraryService creates a new itinerary service
func NewItineraryService() *ItineraryService {
	return &ItineraryService{
		itineraries: make(map[string]*models.Itinerary),
	}
}

// Create adds a new itinerary
func (s *ItineraryService) Create(itinerary *models.Itinerary) (*models.Itinerary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate itinerary
	if err := itinerary.Validate(); err != nil {
		return nil, err
	}

	// Generate ID if not provided
	if itinerary.ID == "" {
		itinerary.ID = uuid.New().String()
	}

	// Set timestamps
	now := time.Now()
	itinerary.CreatedAt = now
	itinerary.UpdatedAt = now

	// Store itinerary
	s.itineraries[itinerary.ID] = itinerary

	return itinerary, nil
}

// GetByID retrieves an itinerary by ID
func (s *ItineraryService) GetByID(id string) (*models.Itinerary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	itinerary, exists := s.itineraries[id]
	if !exists {
		return nil, errors.New("itinerary not found")
	}

	return itinerary, nil
}

// GetAll retrieves all itineraries
func (s *ItineraryService) GetAll() []*models.Itinerary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Itinerary, 0, len(s.itineraries))
	for _, itinerary := range s.itineraries {
		result = append(result, itinerary)
	}

	return result
}

// GetByUserID retrieves all itineraries for a specific user
func (s *ItineraryService) GetByUserID(userID string) []*models.Itinerary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Itinerary, 0)
	for _, itinerary := range s.itineraries {
		if itinerary.UserID == userID {
			result = append(result, itinerary)
		}
	}

	return result
}

// Update modifies an existing itinerary
func (s *ItineraryService) Update(id string, updated *models.Itinerary) (*models.Itinerary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.itineraries[id]
	if !exists {
		return nil, errors.New("itinerary not found")
	}

	// Validate updated data
	if err := updated.Validate(); err != nil {
		return nil, err
	}

	// Preserve ID, CreatedAt, and update UpdatedAt
	updated.ID = existing.ID
	updated.CreatedAt = existing.CreatedAt
	updated.UpdatedAt = time.Now()

	// Update in storage
	s.itineraries[id] = updated

	return updated, nil
}

// Delete removes an itinerary
func (s *ItineraryService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.itineraries[id]; !exists {
		return errors.New("itinerary not found")
	}

	delete(s.itineraries, id)
	return nil
}