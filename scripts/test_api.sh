#!/bin/bash

# Test script for Itinerary Builder API
# This script tests all API endpoints

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo "🧪 Testing Itinerary Builder API"
echo "================================="
echo ""

# 1. Health Check
echo -e "${BLUE}1. Testing Health Check...${NC}"
response=$(curl -s -w "\n%{http_code}" $BASE_URL/health)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" -eq 200 ]; then
    echo -e "${GREEN}✓ Health check passed${NC}"
    echo "Response: $body"
else
    echo -e "${RED}✗ Health check failed (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

# 2. Create Itinerary
echo -e "${BLUE}2. Creating new itinerary...${NC}"
response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/itineraries \
    -H "Content-Type: application/json" \
    -d @examples/sample_request.json)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" -eq 201 ]; then
    echo -e "${GREEN}✓ Itinerary created successfully${NC}"
    ITINERARY_ID=$(echo "$body" | jq -r '.id')
    echo "Itinerary ID: $ITINERARY_ID"
else
    echo -e "${RED}✗ Failed to create itinerary (HTTP $http_code)${NC}"
    echo "Response: $body"
    exit 1
fi
echo ""

# 3. Get Itinerary by ID
echo -e "${BLUE}3. Getting itinerary by ID...${NC}"
response=$(curl -s -w "\n%{http_code}" $BASE_URL/api/itineraries/$ITINERARY_ID)
http_code=$(echo "$response" | tail -n1)

if [ "$http_code" -eq 200 ]; then
    echo -e "${GREEN}✓ Retrieved itinerary successfully${NC}"
else
    echo -e "${RED}✗ Failed to get itinerary (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

# 4. Get All Itineraries
echo -e "${BLUE}4. Getting all itineraries...${NC}"
response=$(curl -s -w "\n%{http_code}" $BASE_URL/api/itineraries)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" -eq 200 ]; then
    count=$(echo "$body" | jq -r '.count')
    echo -e "${GREEN}✓ Retrieved all itineraries successfully${NC}"
    echo "Total itineraries: $count"
else
    echo -e "${RED}✗ Failed to get itineraries (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

# 5. Get User's Itineraries
echo -e "${BLUE}5. Getting user's itineraries...${NC}"
response=$(curl -s -w "\n%{http_code}" $BASE_URL/api/users/user123/itineraries)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" -eq 200 ]; then
    count=$(echo "$body" | jq -r '.count')
    echo -e "${GREEN}✓ Retrieved user itineraries successfully${NC}"
    echo "User's itineraries: $count"
else
    echo -e "${RED}✗ Failed to get user itineraries (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

# 6. Generate PDF
echo -e "${BLUE}6. Generating PDF...${NC}"
response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/itineraries/$ITINERARY_ID/pdf)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" -eq 200 ]; then
    echo -e "${GREEN}✓ PDF generated successfully${NC}"
    filepath=$(echo "$body" | jq -r '.filepath')
    echo "PDF saved to: $filepath"
    
    # Check if file exists
    if [ -f "$filepath" ]; then
        filesize=$(ls -lh "$filepath" | awk '{print $5}')
        echo "File size: $filesize"
    else
        echo -e "${RED}⚠ PDF file not found at expected location${NC}"
    fi
else
    echo -e "${RED}✗ Failed to generate PDF (HTTP $http_code)${NC}"
    echo "Response: $body"
    exit 1
fi
echo ""

# 7. Update Itinerary
echo -e "${BLUE}7. Updating itinerary...${NC}"
# Modify the request slightly for update test
updated_data=$(cat examples/sample_request.json | jq '.title = "Updated Bali Adventure"')
response=$(curl -s -w "\n%{http_code}" -X PUT $BASE_URL/api/itineraries/$ITINERARY_ID \
    -H "Content-Type: application/json" \
    -d "$updated_data")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" -eq 200 ]; then
    echo -e "${GREEN}✓ Itinerary updated successfully${NC}"
    updated_title=$(echo "$body" | jq -r '.title')
    echo "New title: $updated_title"
else
    echo -e "${RED}✗ Failed to update itinerary (HTTP $http_code)${NC}"
    echo "Response: $body"
    exit 1
fi
echo ""

# 8. Delete Itinerary
echo -e "${BLUE}8. Deleting itinerary...${NC}"
response=$(curl -s -w "\n%{http_code}" -X DELETE $BASE_URL/api/itineraries/$ITINERARY_ID)
http_code=$(echo "$response" | tail -n1)

if [ "$http_code" -eq 200 ]; then
    echo -e "${GREEN}✓ Itinerary deleted successfully${NC}"
else
    echo -e "${RED}✗ Failed to delete itinerary (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

# 9. Verify Deletion
echo -e "${BLUE}9. Verifying deletion...${NC}"
response=$(curl -s -w "\n%{http_code}" $BASE_URL/api/itineraries/$ITINERARY_ID)
http_code=$(echo "$response" | tail -n1)

if [ "$http_code" -eq 404 ]; then
    echo -e "${GREEN}✓ Confirmed itinerary was deleted${NC}"
else
    echo -e "${RED}✗ Itinerary still exists (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

# 10. Test Validation
echo -e "${BLUE}10. Testing validation (should fail)...${NC}"
invalid_data='{"user_id":"","title":"","destination":""}'
response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/itineraries \
    -H "Content-Type: application/json" \
    -d "$invalid_data")
http_code=$(echo "$response" | tail -n1)

if [ "$http_code" -eq 400 ]; then
    echo -e "${GREEN}✓ Validation working correctly${NC}"
else
    echo -e "${RED}✗ Validation not working (HTTP $http_code)${NC}"
    exit 1
fi
echo ""

echo "================================="
echo -e "${GREEN}✅ All tests passed successfully!${NC}"
echo "================================="