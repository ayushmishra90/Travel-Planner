package services

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/jung-kurt/gofpdf"
	"itinerary-api/models"
)

// PDFService handles PDF generation
type PDFService struct {
	outputDir string
}

// NewPDFService creates a new PDF service
func NewPDFService() *PDFService {
	return &PDFService{
		outputDir: "./output",
	}
}

// GeneratePDF creates a formatted PDF from itinerary data
func (s *PDFService) GeneratePDF(itinerary *models.Itinerary) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 15)

	// Add first page
	pdf.AddPage()

	// Title Page
	s.addTitlePage(pdf, itinerary)

	// Overview
	pdf.AddPage()
	s.addOverview(pdf, itinerary)

	// Day-by-day itinerary
	for _, day := range itinerary.Days {
		pdf.AddPage()
		s.addDayDetails(pdf, day)
	}

	// Hotels
	if len(itinerary.Hotels) > 0 {
		pdf.AddPage()
		s.addHotels(pdf, itinerary.Hotels)
	}

	// Flights
	if len(itinerary.Flights) > 0 {
		pdf.AddPage()
		s.addFlights(pdf, itinerary.Flights)
	}

	// Transfers
	if len(itinerary.Transfers) > 0 {
		pdf.AddPage()
		s.addTransfers(pdf, itinerary.Transfers)
	}

	// Payment Plan
	pdf.AddPage()
	s.addPaymentPlan(pdf, itinerary.PaymentPlan)

	// Inclusions & Exclusions
	pdf.AddPage()
	s.addInclusionsExclusions(pdf, itinerary.Inclusions, itinerary.Exclusions)

	// Generate filename
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("itinerary_%s_%s.pdf", itinerary.ID, timestamp)
	filepath := filepath.Join(s.outputDir, filename)

	// Save PDF
	err := pdf.OutputFileAndClose(filepath)
	if err != nil {
		return "", err
	}

	return filepath, nil
}

func (s *PDFService) addTitlePage(pdf *gofpdf.Fpdf, itinerary *models.Itinerary) {
	pdf.SetFont("Arial", "B", 28)
	pdf.CellFormat(0, 20, "", "", 0, "C", false, 0, "")
	pdf.Ln(40)
	
	pdf.CellFormat(0, 15, itinerary.Title, "", 1, "C", false, 0, "")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 16)
	pdf.CellFormat(0, 10, itinerary.Destination, "", 1, "C", false, 0, "")
	pdf.Ln(5)

	pdf.SetFont("Arial", "", 12)
	dateRange := fmt.Sprintf("%s to %s", itinerary.StartDate, itinerary.EndDate)
	pdf.CellFormat(0, 8, dateRange, "", 1, "C", false, 0, "")
	
	pdf.Ln(5)
	pdf.CellFormat(0, 8, fmt.Sprintf("%d Days Journey", itinerary.TotalDays), "", 1, "C", false, 0, "")
}

func (s *PDFService) addOverview(pdf *gofpdf.Fpdf, itinerary *models.Itinerary) {
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, "Trip Overview", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	pdf.SetFont("Arial", "", 11)
	
	s.addKeyValue(pdf, "Destination:", itinerary.Destination)
	s.addKeyValue(pdf, "Start Date:", itinerary.StartDate)
	s.addKeyValue(pdf, "End Date:", itinerary.EndDate)
	s.addKeyValue(pdf, "Duration:", fmt.Sprintf("%d Days", itinerary.TotalDays))
	s.addKeyValue(pdf, "Total Hotels:", fmt.Sprintf("%d", len(itinerary.Hotels)))
	s.addKeyValue(pdf, "Total Flights:", fmt.Sprintf("%d", len(itinerary.Flights)))
}

func (s *PDFService) addDayDetails(pdf *gofpdf.Fpdf, day models.Day) {
	pdf.SetFont("Arial", "B", 16)
	pdf.SetFillColor(230, 240, 255)
	pdf.CellFormat(0, 10, fmt.Sprintf("Day %d: %s", day.DayNumber, day.Title), "", 1, "L", true, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "I", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("Date: %s", day.Date), "", "L", false)
	pdf.Ln(2)

	if day.Description != "" {
		pdf.SetFont("Arial", "", 10)
		pdf.MultiCell(0, 5, day.Description, "", "L", false)
		pdf.Ln(3)
	}

	// Morning activities
	if len(day.Activities.Morning) > 0 {
		s.addActivitiesSection(pdf, "Morning", day.Activities.Morning)
	}

	// Afternoon activities
	if len(day.Activities.Afternoon) > 0 {
		s.addActivitiesSection(pdf, "Afternoon", day.Activities.Afternoon)
	}

	// Evening activities
	if len(day.Activities.Evening) > 0 {
		s.addActivitiesSection(pdf, "Evening", day.Activities.Evening)
	}
}

func (s *PDFService) addActivitiesSection(pdf *gofpdf.Fpdf, timeOfDay string, activities []models.Activity) {
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 7, timeOfDay, "", 1, "L", false, 0, "")
	
	pdf.SetFont("Arial", "", 10)
	for _, activity := range activities {
		pdf.SetX(15)
		pdf.MultiCell(0, 5, fmt.Sprintf("• %s", activity.Name), "", "L", false)
		
		if activity.Description != "" {
			pdf.SetX(20)
			pdf.SetFont("Arial", "", 9)
			pdf.MultiCell(0, 4, activity.Description, "", "L", false)
			pdf.SetFont("Arial", "", 10)
		}
		
		if activity.Location != "" {
			pdf.SetX(20)
			pdf.SetFont("Arial", "I", 9)
			pdf.MultiCell(0, 4, fmt.Sprintf("Location: %s", activity.Location), "", "L", false)
			pdf.SetFont("Arial", "", 10)
		}
		
		pdf.Ln(2)
	}
	pdf.Ln(2)
}

func (s *PDFService) addHotels(pdf *gofpdf.Fpdf, hotels []models.Hotel) {
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, "Accommodation Details", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	for i, hotel := range hotels {
		pdf.SetFont("Arial", "B", 12)
		pdf.CellFormat(0, 7, fmt.Sprintf("Hotel %d: %s", i+1, hotel.Name), "", 1, "L", false, 0, "")
		
		pdf.SetFont("Arial", "", 10)
		s.addKeyValue(pdf, "  City:", hotel.City)
		s.addKeyValue(pdf, "  Check-in:", hotel.CheckIn)
		s.addKeyValue(pdf, "  Check-out:", hotel.CheckOut)
		s.addKeyValue(pdf, "  Nights:", fmt.Sprintf("%d", hotel.Nights))
		
		if hotel.RoomType != "" {
			s.addKeyValue(pdf, "  Room Type:", hotel.RoomType)
		}
		if hotel.Address != "" {
			s.addKeyValue(pdf, "  Address:", hotel.Address)
		}
		
		pdf.Ln(3)
	}
}

func (s *PDFService) addFlights(pdf *gofpdf.Fpdf, flights []models.Flight) {
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, "Flight Details", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	for i, flight := range flights {
		pdf.SetFont("Arial", "B", 12)
		pdf.CellFormat(0, 7, fmt.Sprintf("Flight %d: %s - %s", i+1, flight.FlightNumber, flight.Airline), "", 1, "L", false, 0, "")
		
		pdf.SetFont("Arial", "", 10)
		s.addKeyValue(pdf, "  From:", fmt.Sprintf("%s at %s", flight.DepartureCity, flight.DepartureTime))
		s.addKeyValue(pdf, "  To:", fmt.Sprintf("%s at %s", flight.ArrivalCity, flight.ArrivalTime))
		
		if flight.Terminal != "" {
			s.addKeyValue(pdf, "  Terminal:", flight.Terminal)
		}
		
		pdf.Ln(3)
	}
}

func (s *PDFService) addTransfers(pdf *gofpdf.Fpdf, transfers []models.Transfer) {
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, "Transfer Details", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	for i, transfer := range transfers {
		pdf.SetFont("Arial", "B", 11)
		pdf.CellFormat(0, 7, fmt.Sprintf("Transfer %d", i+1), "", 1, "L", false, 0, "")
		
		pdf.SetFont("Arial", "", 10)
		s.addKeyValue(pdf, "  Date:", transfer.Date)
		s.addKeyValue(pdf, "  From:", transfer.PickupLocation)
		s.addKeyValue(pdf, "  To:", transfer.DropLocation)
		s.addKeyValue(pdf, "  Mode:", transfer.Mode)
		s.addKeyValue(pdf, "  Time:", transfer.Time)
		
		pdf.Ln(2)
	}
}

func (s *PDFService) addPaymentPlan(pdf *gofpdf.Fpdf, plan models.PaymentPlan) {
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, "Payment Plan", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	pdf.SetFont("Arial", "B", 12)
	totalStr := fmt.Sprintf("Total Amount: %s %.2f", plan.Currency, plan.TotalAmount)
	pdf.CellFormat(0, 8, totalStr, "", 1, "L", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 7, "Installment Schedule:", "", 1, "L", false, 0, "")
	pdf.Ln(2)

	for i, inst := range plan.Installments {
		pdf.SetFont("Arial", "", 10)
		instStr := fmt.Sprintf("  %d. %s %.2f - Due: %s (%s)", 
			i+1, plan.Currency, inst.Amount, inst.DueDate, inst.Status)
		pdf.CellFormat(0, 6, instStr, "", 1, "L", false, 0, "")
		
		if inst.Description != "" {
			pdf.SetFont("Arial", "I", 9)
			pdf.SetX(20)
			pdf.MultiCell(0, 5, inst.Description, "", "L", false)
		}
	}
}

func (s *PDFService) addInclusionsExclusions(pdf *gofpdf.Fpdf, inclusions, exclusions []string) {
	pdf.SetFont("Arial", "B", 18)
	pdf.CellFormat(0, 10, "Inclusions & Exclusions", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// Inclusions
	pdf.SetFont("Arial", "B", 13)
	pdf.SetTextColor(0, 128, 0)
	pdf.CellFormat(0, 8, "Inclusions:", "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(2)

	pdf.SetFont("Arial", "", 10)
	for _, inc := range inclusions {
		pdf.SetX(15)
		pdf.MultiCell(0, 5, fmt.Sprintf("✓ %s", inc), "", "L", false)
	}

	pdf.Ln(5)

	// Exclusions
	pdf.SetFont("Arial", "B", 13)
	pdf.SetTextColor(200, 0, 0)
	pdf.CellFormat(0, 8, "Exclusions:", "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(2)

	pdf.SetFont("Arial", "", 10)
	for _, exc := range exclusions {
		pdf.SetX(15)
		pdf.MultiCell(0, 5, fmt.Sprintf("✗ %s", exc), "", "L", false)
	}
}

func (s *PDFService) addKeyValue(pdf *gofpdf.Fpdf, key, value string) {
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(50, 6, key, "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.MultiCell(0, 6, value, "", "L", false)
}