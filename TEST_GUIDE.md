# Testing Guide - Itinerary Builder API

This guide provides comprehensive instructions for testing the Itinerary Builder API.

## Prerequisites

1. **Ensure the server is running:**
```bash
# Terminal 1
cd itinerary-api
go run main.go
```

2. **Verify server is up:**
```bash
curl http://localhost:8080/health
```

Expected response: `{"status":"healthy"}`

## Testing Methods

### Method 1: Automated Test Script (Recommended)

The easiest way to test all endpoints:

```bash
# Make the script executable
chmod +x scripts/test_api.sh

# Run the test script
./scripts/test_api.sh
```

This script will:
- ✅ Test health check
- ✅ Create a new itinerary
- ✅ Retrieve the itinerary
- ✅ Get all itineraries
- ✅ Get user-specific itineraries
- ✅ Generate PDF
- ✅ Update the itinerary
- ✅ Delete the itinerary
- ✅ Verify deletion
- ✅ Test validation

### Method 2: Using Makefile Commands

Quick commands for common operations:

```bash
# Create a sample itinerary
make create-sample

# Get all itineraries
make get-all

# Check health
make health

# Generate PDF (replace xxx with actual ID)
make gen-pdf ID=xxx
```

### Method 3: Manual cURL Commands

#### 1. Health Check
```bash
curl http://localhost:8080/health
```

#### 2. Create Itinerary
```bash
curl -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -d @examples/sample_request.json

# Save the returned ID for subsequent requests
```

#### 3. Get All Itineraries
```bash
curl http://localhost:8080/api/itineraries
```

#### 4. Get Specific Itinerary
```bash
# Replace {id} with actual itinerary ID
curl http://localhost:8080/api/itineraries/{id}
```

#### 5. Get User's Itineraries
```bash
curl http://localhost:8080/api/users/user123/itineraries
```

#### 6. Update Itinerary
```bash
curl -X PUT http://localhost:8080/api/itineraries/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "title": "Updated Title",
    "destination": "Updated Destination",
    "start_date": "2025-11-15",
    "end_date": "2025-11-22",
    "total_days": 7,
    "days": [...],
    "hotels": [...],
    "flights": [...],
    "transfers": [...],
    "payment_plan": {...},
    "inclusions": [...],
    "exclusions": [...]
  }'
```

#### 7. Generate PDF
```bash
curl -X POST http://localhost:8080/api/itineraries/{id}/pdf
```

#### 8. Delete Itinerary
```bash
curl -X DELETE http://localhost:8080/api/itineraries/{id}
```

### Method 4: Using Postman

1. **Import the collection:**
   - Open Postman
   - Click Import
   - Select `postman/Itinerary_API.postman_collection.json`

2. **Set up environment variables:**
   - Create a new environment
   - Add variable: `baseUrl` = `http://localhost:8080`

3. **Run requests in order:**
   - Health Check
   - Create Itinerary (saves ID automatically)
   - Get All Itineraries
   - Get Itinerary by ID
   - Get User Itineraries
   - Update Itinerary
   - Generate PDF
   - Delete Itinerary

## Expected Responses

### Successful Creation (201 Created)
```json
{
  "id": "a1b2c3d4-e5f6-4789-a012-3456789abcde",
  "user_id": "user123",
  "title": "Magical Bali Adventure",
  "destination": "Bali, Indonesia",
  "start_date": "2025-11-15",
  "end_date": "2025-11-22",
  "total_days": 7,
  "created_at": "2025-10-19T10:30:45.123Z",
  "updated_at": "2025-10-19T10:30:45.123Z",
  ...
}
```

### Get All Itineraries (200 OK)
```json
{
  "count": 3,
  "itineraries": [...]
}
```

### PDF Generation (200 OK)
```json
{
  "message": "PDF generated successfully",
  "filepath": "./output/itinerary_a1b2c3d4_20251019_103045.pdf",
  "id": "a1b2c3d4-e5f6-4789-a012-3456789abcde"
}
```

### Validation Error (400 Bad Request)
```json
{
  "error": "user_id is required"
}
```

### Not Found (404 Not Found)
```json
{
  "error": "itinerary not found"
}
```

## Validation Testing

### Test Missing Required Fields

```bash
# Missing user_id
curl -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Trip",
    "destination": "Paris"
  }'

# Expected: 400 Bad Request with "user_id is required"
```

### Test Invalid Data Types

```bash
# Invalid total_days (should be integer)
curl -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "title": "Test",
    "destination": "Paris",
    "start_date": "2025-11-15",
    "end_date": "2025-11-22",
    "total_days": "seven",
    ...
  }'

# Expected: 400 Bad Request
```

### Test Empty Arrays

```bash
# No days provided
curl -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "title": "Test",
    "destination": "Paris",
    "start_date": "2025-11-15",
    "end_date": "2025-11-22",
    "total_days": 7,
    "days": [],
    ...
  }'

# Expected: 400 Bad Request with "at least one day must be provided"
```

## PDF Verification

After generating a PDF:

1. **Check the output directory:**
```bash
ls -lh output/
```

2. **Open the PDF:**
```bash
# On macOS
open output/itinerary_*.pdf

# On Linux
xdg-open output/itinerary_*.pdf

# On Windows
start output/itinerary_*.pdf
```

3. **Verify PDF contains:**
   - ✅ Title page with trip name and dates
   - ✅ Overview section
   - ✅ Day-by-day breakdown with activities
   - ✅ Hotel details
   - ✅ Flight information
   - ✅ Transfer details
   - ✅ Payment plan
   - ✅ Inclusions and exclusions

## Load Testing

### Test Multiple Concurrent Requests

```bash
# Create 10 itineraries concurrently
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/itineraries \
    -H "Content-Type: application/json" \
    -d @examples/sample_request.json &
done
wait

# Check how many were created
curl http://localhost:8080/api/itineraries | jq '.count'
```

### Test PDF Generation Performance

```bash
# Time PDF generation
time curl -X POST http://localhost:8080/api/itineraries/{id}/pdf
```

## Common Issues and Solutions

### Issue: Connection Refused
**Solution:** Ensure the server is running
```bash
go run main.go
```

### Issue: 404 Not Found
**Solution:** Check the endpoint URL and itinerary ID
```bash
# List all itineraries to get valid IDs
curl http://localhost:8080/api/itineraries
```

### Issue: 400 Bad Request - Invalid JSON
**Solution:** Validate your JSON syntax
```bash
# Validate JSON
cat examples/sample_request.json | jq .
```

### Issue: PDF Not Generated
**Solution:** Check output directory exists and has write permissions
```bash
mkdir -p output
chmod 755 output
```

### Issue: Missing Dependencies
**Solution:** Install all Go modules
```bash
go mod download
go mod tidy
```

## Performance Benchmarks

Expected response times (on standard hardware):

- Health Check: < 1ms
- Create Itinerary: 1-5ms
- Get Itinerary: < 1ms
- Update Itinerary: 1-5ms
- Delete Itinerary: < 1ms
- Generate PDF: 50-200ms (depends on itinerary size)

## Testing Checklist

Before considering testing complete, verify:

- [ ] All CRUD operations work
- [ ] PDF generation creates valid files
- [ ] Validation catches missing required fields
- [ ] Error responses are properly formatted
- [ ] User-specific queries return correct data
- [ ] Update preserves ID and created_at
- [ ] Delete removes itinerary completely
- [ ] Generated PDFs are readable and properly formatted
- [ ] Large itineraries (7+ days) work correctly
- [ ] Multiple hotels/flights/transfers are handled
- [ ] Payment plan displays correctly in PDF
- [ ] Inclusions and exclusions are formatted properly

## Advanced Testing

### Test Edge Cases

```bash
# 1. Very long itinerary (30 days)
# 2. Minimal itinerary (1 day, no flights/transfers)
# 3. Special characters in text fields
# 4. Very long descriptions
# 5. Empty activities arrays
# 6. Multiple installments in payment plan
```

### Test Concurrent Operations

```bash
# Create, update, and delete same itinerary ID
# Test race conditions
```

## Debugging Tips

### Enable Verbose Logging

Add logging to handlers:
```go
log.Printf("Request: %s %s", r.Method, r.URL.Path)
log.Printf("Body: %s", body)
```

### Check JSON Formatting

```bash
# Pretty print responses
curl http://localhost:8080/api/itineraries | jq .
```

### Monitor Server Logs

Watch server output for errors while testing.

## Next Steps

After successful testing:
1. Review generated PDFs for formatting
2. Test with real-world data
3. Implement additional features
4. Add unit tests
5. Set up CI/CD pipeline

---

**Happy Testing! 🧪**