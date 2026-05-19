package models

import (
	"errors"
	"time"
)

// Itinerary represents the complete travel plan
type Itinerary struct {
	ID           string        `json:"id"`
	UserID       string        `json:"user_id"`
	Title        string        `json:"title"`
	Destination  string        `json:"destination"`
	StartDate    string        `json:"start_date"`
	EndDate      string        `json:"end_date"`
	TotalDays    int           `json:"total_days"`
	Days         []Day         `json:"days"`
	Hotels       []Hotel       `json:"hotels"`
	Flights      []Flight      `json:"flights"`
	Transfers    []Transfer    `json:"transfers"`
	PaymentPlan  PaymentPlan   `json:"payment_plan"`
	Inclusions   []string      `json:"inclusions"`
	Exclusions   []string      `json:"exclusions"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// Day represents a single day in the itinerary
type Day struct {
	DayNumber   int        `json:"day_number"`
	Date        string     `json:"date"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Activities  Activities `json:"activities"`
}

// Activities organized by time of day
type Activities struct {
	Morning   []Activity `json:"morning"`
	Afternoon []Activity `json:"afternoon"`
	Evening   []Activity `json:"evening"`
}

// Activity represents a single activity
type Activity struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Duration    string `json:"duration"`
	Notes       string `json:"notes"`
}

// Hotel represents accommodation details
type Hotel struct {
	Name        string `json:"name"`
	City        string `json:"city"`
	CheckIn     string `json:"check_in"`
	CheckOut    string `json:"check_out"`
	Nights      int    `json:"nights"`
	RoomType    string `json:"room_type"`
	Address     string `json:"address"`
	ContactInfo string `json:"contact_info"`
}

// Flight represents flight details
type Flight struct {
	FlightNumber string `json:"flight_number"`
	Airline      string `json:"airline"`
	DepartureCity string `json:"departure_city"`
	ArrivalCity  string `json:"arrival_city"`
	DepartureTime string `json:"departure_time"`
	ArrivalTime  string `json:"arrival_time"`
	Terminal     string `json:"terminal"`
	Gate         string `json:"gate"`
}

// Transfer represents transportation between locations
type Transfer struct {
	Date        string `json:"date"`
	PickupLocation string `json:"pickup_location"`
	DropLocation   string `json:"drop_location"`
	Mode          string `json:"mode"`
	Time          string `json:"time"`
	Duration      string `json:"duration"`
	Notes         string `json:"notes"`
}

// PaymentPlan represents the payment schedule
type PaymentPlan struct {
	TotalAmount  float64       `json:"total_amount"`
	Currency     string        `json:"currency"`
	Installments []Installment `json:"installments"`
}

// Installment represents a single payment
type Installment struct {
	Amount      float64 `json:"amount"`
	DueDate     string  `json:"due_date"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
}

// Validate checks if the itinerary data is valid
func (i *Itinerary) Validate() error {
	if i.UserID == "" {
		return errors.New("user_id is required")
	}
	if i.Title == "" {
		return errors.New("title is required")
	}
	if i.Destination == "" {
		return errors.New("destination is required")
	}
	if i.StartDate == "" {
		return errors.New("start_date is required")
	}
	if i.EndDate == "" {
		return errors.New("end_date is required")
	}
	if i.TotalDays <= 0 {
		return errors.New("total_days must be greater than 0")
	}
	if len(i.Days) == 0 {
		return errors.New("at least one day must be provided")
	}
	
	// Validate each day
	for idx, day := range i.Days {
		if day.DayNumber <= 0 {
			return errors.New("day_number must be greater than 0")
		}
		if day.Title == "" {
			return errors.New("day title is required for day " + string(rune(idx+1)))
		}
	}
	
	// Validate hotels
	for _, hotel := range i.Hotels {
		if hotel.Name == "" || hotel.City == "" {
			return errors.New("hotel name and city are required")
		}
		if hotel.CheckIn == "" || hotel.CheckOut == "" {
			return errors.New("hotel check-in and check-out dates are required")
		}
	}
	
	// Validate flights
	for _, flight := range i.Flights {
		if flight.FlightNumber == "" || flight.Airline == "" {
			return errors.New("flight number and airline are required")
		}
		if flight.DepartureCity == "" || flight.ArrivalCity == "" {
			return errors.New("departure and arrival cities are required")
		}
	}
	
	// Validate payment plan
	if i.PaymentPlan.TotalAmount <= 0 {
		return errors.New("payment plan total amount must be greater than 0")
	}
	if i.PaymentPlan.Currency == "" {
		return errors.New("payment plan currency is required")
	}
	
	return nil
}