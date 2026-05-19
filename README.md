# Itinerary Builder API

A comprehensive REST API service built in Golang for managing travel itineraries with PDF generation capabilities.

## Features

- ✅ Full CRUD operations for itineraries
- 📄 Professional PDF generation with formatted layouts
- 🏨 Complete travel components (hotels, flights, activities, transfers)
- 💰 Payment plan management
- 📋 Inclusions and exclusions tracking
- 👤 User-specific itinerary management
- ✔️ Comprehensive request validation
- 🎨 Clean, modular architecture

## Project Structure

```
itinerary-api/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── handlers/
│   └── itinerary_handler.go   # HTTP request handlers
├── services/
│   ├── itinerary_service.go   # Business logic
│   └── pdf_service.go          # PDF generation
├── models/
│   └── itinerary.go           # Data models and validation
├── utils/
│   └── response.go            # HTTP response utilities
├── examples/
│   ├── sample_request.json    # Example POST request
│   └── sample_response.json   # Example API response
├── output/                    # Generated PDF files (auto-created)
└── README.md
```

## Prerequisites

- Go 1.21 or higher
- Git

## Installation

1. **Clone the repository**
```bash
git clone <repository-url>
cd itinerary-api
```

2. **Install dependencies**
```bash
go mod download
```

3. **Run the application**
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Health Check
```
GET /health
```

### Itinerary Operations

#### Create Itinerary
```
POST /api/itineraries
Content-Type: application/json

Body: See examples/sample_request.json
```

#### Get All Itineraries
```
GET /api/itineraries
```

#### Get Itinerary by ID
```
GET /api/itineraries/{id}
```

#### Get User's Itineraries
```
GET /api/users/{user_id}/itineraries
```

#### Update Itinerary
```
PUT /api/itineraries/{id}
Content-Type: application/json

Body: Complete itinerary object
```

#### Delete Itinerary
```
DELETE /api/itineraries/{id}
```

#### Generate PDF
```
POST /api/itineraries/{id}/pdf
```

## Usage Examples

### 1. Create an Itinerary

```bash
curl -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -d @examples/sample_request.json
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "user123",
  "title": "Magical Bali Adventure",
  "destination": "Bali, Indonesia",
  ...
  "created_at": "2025-10-19T10:30:00Z",
  "updated_at": "2025-10-19T10:30:00Z"
}
```

### 2. Get All Itineraries

```bash
curl http://localhost:8080/api/itineraries
```

### 3. Get Specific Itinerary

```bash
curl http://localhost:8080/api/itineraries/{itinerary-id}
```

### 4. Get User's Itineraries

```bash
curl http://localhost:8080/api/users/user123/itineraries
```

### 5. Update Itinerary

```bash
curl -X PUT http://localhost:8080/api/itineraries/{itinerary-id} \
  -H "Content-Type: application/json" \
  -d @examples/sample_request.json
```

### 6. Generate PDF

```bash
curl -X POST http://localhost:8080/api/itineraries/{itinerary-id}/pdf
```

**Response:**
```json
{
  "message": "PDF generated successfully",
  "filepath": "./output/itinerary_{id}_{timestamp}.pdf",
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### 7. Delete Itinerary

```bash
curl -X DELETE http://localhost:8080/api/itineraries/{itinerary-id}
```

## Data Models

### Itinerary Structure

```json
{
  "user_id": "string",
  "title": "string",
  "destination": "string",
  "start_date": "YYYY-MM-DD",
  "end_date": "YYYY-MM-DD",
  "total_days": "integer",
  "days": [Day],
  "hotels": [Hotel],
  "flights": [Flight],
  "transfers": [Transfer],
  "payment_plan": PaymentPlan,
  "inclusions": ["string"],
  "exclusions": ["string"]
}
```

### Day Structure

```json
{
  "day_number": "integer",
  "date": "YYYY-MM-DD",
  "title": "string",
  "description": "string",
  "activities": {
    "morning": [Activity],
    "afternoon": [Activity],
    "evening": [Activity]
  }
}
```

### Activity Structure

```json
{
  "name": "string",
  "description": "string",
  "location": "string",
  "duration": "string",
  "notes": "string"
}
```

### Hotel Structure

```json
{
  "name": "string",
  "city": "string",
  "check_in": "YYYY-MM-DD",
  "check_out": "YYYY-MM-DD",
  "nights": "integer",
  "room_type": "string",
  "address": "string",
  "contact_info": "string"
}
```

### Flight Structure

```json
{
  "flight_number": "string",
  "airline": "string",
  "departure_city": "string",
  "arrival_city": "string",
  "departure_time": "YYYY-MM-DD HH:MM",
  "arrival_time": "YYYY-MM-DD HH:MM",
  "terminal": "string",
  "gate": "string"
}
```

### Transfer Structure

```json
{
  "date": "YYYY-MM-DD",
  "pickup_location": "string",
  "drop_location": "string",
  "mode": "string",
  "time": "HH:MM",
  "duration": "string",
  "notes": "string"
}
```

### Payment Plan Structure

```json
{
  "total_amount": "float",
  "currency": "string",
  "installments": [
    {
      "amount": "float",
      "due_date": "YYYY-MM-DD",
      "description": "string",
      "status": "string"
    }
  ]
}
```

## Validation Rules

The API validates all incoming requests:

- ✅ `user_id` is required
- ✅ `title` is required
- ✅ `destination` is required
- ✅ `start_date` and `end_date` are required
- ✅ `total_days` must be greater than 0
- ✅ At least one day must be provided
- ✅ Each day must have a valid day_number and title
- ✅ Hotel name, city, check-in, and check-out are required
- ✅ Flight number, airline, departure, and arrival cities are required
- ✅ Payment plan total amount must be greater than 0
- ✅ Payment plan currency is required

## PDF Generation

The API generates professional PDFs with the following sections:

1. **Title Page** - Trip title, destination, and dates
2. **Overview** - Summary of trip details
3. **Day-by-Day Itinerary** - Detailed activities organized by time of day
4. **Hotel Details** - All accommodation information
5. **Flight Details** - Complete flight itinerary
6. **Transfer Details** - Ground transportation schedule
7. **Payment Plan** - Installment schedule and amounts
8. **Inclusions & Exclusions** - What's covered and what's not

PDFs are stored in the `./output` directory with the naming format:
```
itinerary_{id}_{timestamp}.pdf
```

## Testing

### Using cURL

Test the complete workflow:

```bash
# 1. Create an itinerary
ITINERARY_ID=$(curl -s -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -d @examples/sample_request.json | jq -r '.id')

echo "Created itinerary: $ITINERARY_ID"

# 2. Get the itinerary
curl http://localhost:8080/api/itineraries/$ITINERARY_ID

# 3. Generate PDF
curl -X POST http://localhost:8080/api/itineraries/$ITINERARY_ID/pdf

# 4. Check output folder
ls -lh output/

# 5. Update the itinerary
curl -X PUT http://localhost:8080/api/itineraries/$ITINERARY_ID \
  -H "Content-Type: application/json" \
  -d @examples/sample_request.json

# 6. Delete the itinerary
curl -X DELETE http://localhost:8080/api/itineraries/$ITINERARY_ID
```

### Using Postman

1. Import the following collection or create requests manually
2. Set base URL: `http://localhost:8080`
3. Test each endpoint with sample data

## Error Handling

The API returns appropriate HTTP status codes and error messages:

- `200 OK` - Successful GET, PUT, DELETE
- `201 Created` - Successful POST
- `400 Bad Request` - Validation errors
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server errors

**Error Response Format:**
```json
{
  "error": "Error message describing what went wrong"
}
```

## Architecture Decisions

### Design Patterns

1. **Service Layer Pattern** - Business logic separated from HTTP handlers
2. **Repository Pattern** - Data access abstracted (in-memory storage)
3. **Dependency Injection** - Services injected into handlers
4. **RESTful Design** - Standard REST conventions followed

### Code Organization

- **handlers/** - HTTP request/response handling
- **services/** - Core business logic and PDF generation
- **models/** - Data structures and validation
- **utils/** - Shared utilities

### Extensibility

The architecture supports easy extension for:

- Database integration (PostgreSQL, MongoDB, etc.)
- Authentication/Authorization
- Advanced PDF templates
- Email notifications
- File uploads for images
- Multi-language support
- Currency conversion
- Real-time collaboration

## Future Enhancements

Potential features for future versions:

- [ ] Database persistence (PostgreSQL/MongoDB)
- [ ] User authentication and authorization
- [ ] Image upload for activities
- [ ] Email PDF delivery
- [ ] Itinerary sharing and collaboration
- [ ] Calendar integration
- [ ] Mobile app API support
- [ ] Real-time notifications
- [ ] Multi-currency support
- [ ] Booking integration with travel APIs
- [ ] Weather information integration
- [ ] Google Maps integration
- [ ] Custom PDF themes
- [ ] Export to other formats (Excel, Word)

## Dependencies

- **gorilla/mux** (v1.8.1) - HTTP router and URL matcher
- **google/uuid** (v1.6.0) - UUID generation
- **jung-kurt/gofpdf** (v1.16.2) - PDF generation library

## Environment Variables

- `PORT` - Server port (default: 8080)

Set custom port:
```bash
PORT=3000 go run main.go
```

## Production Considerations

Before deploying to production:

1. **Add Database** - Replace in-memory storage with PostgreSQL/MongoDB
2. **Add Authentication** - Implement JWT-based auth
3. **Add Logging** - Structured logging with levels
4. **Add Metrics** - Prometheus metrics for monitoring
5. **Add Rate Limiting** - Protect against abuse
6. **Add CORS** - Configure allowed origins
7. **Add HTTPS** - TLS/SSL certificates
8. **Add Validation** - Enhanced input validation
9. **Add Tests** - Unit and integration tests
10. **Add CI/CD** - Automated testing and deployment

## Troubleshooting

### Common Issues

**Issue: Port already in use**
```bash
# Solution: Kill process using port 8080
lsof -ti:8080 | xargs kill -9
# Or use a different port
PORT=3000 go run main.go
```

**Issue: Module not found**
```bash
# Solution: Download dependencies
go mod download
go mod tidy
```

**Issue: PDF not generating**
```bash
# Solution: Check output directory exists
mkdir -p output
# Check permissions
chmod 755 output
```

**Issue: Invalid JSON in request**
```bash
# Solution: Validate JSON syntax
cat examples/sample_request.json | jq .
```

## Development

### Running in Development

```bash
# Run with hot reload (install air first)
go install github.com/cosmtrek/air@latest
air

# Or use go run
go run main.go
```

### Building for Production

```bash
# Build binary
go build -o itinerary-api

# Run binary
./itinerary-api
```

### Running Tests (when implemented)

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./services
```

## License

This project is created as part of a technical assessment.

## Contact & Support

For questions or issues:
- Create an issue in the repository
- Check the documentation
- Review example files in `examples/`

## Video Walkthrough

📹 **Loom Video:** [Link to be added]

The video demonstrates:
1. Project structure overview
2. Code walkthrough (models, services, handlers)
3. API testing with sample requests
4. PDF generation demonstration
5. Error handling examples

## Sample Output

### API Response Example

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "user123",
  "title": "Magical Bali Adventure",
  "destination": "Bali, Indonesia",
  "start_date": "2025-11-15",
  "end_date": "2025-11-22",
  "total_days": 7,
  "created_at": "2025-10-19T10:30:00Z",
  "updated_at": "2025-10-19T10:30:00Z"
}
```

### PDF Output

Check the `output/` directory after generating a PDF. The PDF includes:
- Professional formatting
- Clear section headers
- Day-by-day breakdown with activities
- Hotel, flight, and transfer details
- Payment schedule
- Inclusions and exclusions lists

## Code Quality

### Best Practices Followed

✅ Clean code principles  
✅ SOLID design principles  
✅ Proper error handling  
✅ Input validation  
✅ Modular architecture  
✅ RESTful API design  
✅ Clear documentation  
✅ Descriptive naming conventions  
✅ Proper package organization  

## Acknowledgments

Built with Go and the following amazing libraries:
- Gorilla Mux for routing
- gofpdf for PDF generation
- Google UUID for unique identifiers

---

**Happy Traveling! ✈️🌍**