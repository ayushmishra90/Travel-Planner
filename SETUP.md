# Setup Guide - Itinerary Builder API

Complete step-by-step guide to set up and run the Itinerary Builder API.

## System Requirements

- **Go:** Version 1.21 or higher
- **OS:** Linux, macOS, or Windows
- **RAM:** Minimum 512MB
- **Disk Space:** ~100MB for dependencies and generated PDFs
- **Tools:** curl or Postman (for testing)

## Quick Start (5 Minutes)

```bash
# 1. Navigate to project directory
cd itinerary-api

# 2. Install dependencies
go mod download

# 3. Run the server
go run main.go

# 4. Test in another terminal
curl http://localhost:8080/health
```

## Detailed Setup Instructions

### Step 1: Verify Go Installation

```bash
# Check Go version
go version

# Should output: go version go1.21.x or higher
```

If Go is not installed:
- **macOS:** `brew install go`
- **Ubuntu/Debian:** `sudo apt-get install golang`
- **Windows:** Download from https://go.dev/dl/

### Step 2: Project Structure Setup

Create the following directory structure:

```
itinerary-api/
├── main.go
├── go.mod
├── handlers/
│   └── itinerary_handler.go
├── services/
│   ├── itinerary_service.go
│   └── pdf_service.go
├── models/
│   └── itinerary.go
├── utils/
│   └── response.go
├── examples/
│   ├── sample_request.json
│   └── sample_response.json
├── scripts/
│   └── test_api.sh
├── postman/
│   └── Itinerary_API.postman_collection.json
├── output/              # Will be auto-created
├── Makefile
├── README.md
├── TESTING_GUIDE.md
├── SETUP.md
└── .gitignore
```

### Step 3: Initialize Go Module

```bash
cd itinerary-api

# Initialize module
go mod init itinerary-api

# The go.mod file should contain:
# module itinerary-api
# 
# go 1.21
# 
# require (
#     github.com/google/uuid v1.6.0
#     github.com/gorilla/mux v1.8.1
#     github.com/jung-kurt/gofpdf v1.16.2
# )
```

### Step 4: Install Dependencies

```bash
# Download all dependencies
go mod download

# Verify dependencies
go mod verify

# Clean up (optional)
go mod tidy
```

You should see:
```
go: downloading github.com/gorilla/mux v1.8.1
go: downloading github.com/google/uuid v1.6.0
go: downloading github.com/jung-kurt/gofpdf v1.16.2
```

### Step 5: Create Output Directory

```bash
# Create directory for PDFs
mkdir -p output

# Verify it exists
ls -la | grep output
```

### Step 6: Verify All Files

Check that all source files are in place:

```bash
# Verify main files
ls main.go go.mod

# Verify packages
ls handlers/ services/ models/ utils/

# Verify examples
ls examples/
```

### Step 7: Build the Application (Optional)

```bash
# Build binary
go build -o itinerary-api

# Run the binary
./itinerary-api
```

### Step 8: Run the Server

```bash
# Option 1: Using go run (development)
go run main.go

# Option 2: Using the binary (production)
./itinerary-api

# Option 3: Using Makefile
make run

# Option 4: Custom port
PORT=3000 go run main.go
```

Expected output:
```
2025/10/19 10:30:45 Server starting on port 8080...
```

### Step 9: Verify Installation

In a new terminal:

```bash
# Test health endpoint
curl http://localhost:8080/health

# Expected output: {"status":"healthy"}
```

If you see the above response, the setup is successful! ✅

## Environment Configuration

### Default Configuration

- **Server Port:** 8080
- **Output Directory:** `./output`
- **Storage:** In-memory

### Custom Port

```bash
# Set custom port via environment variable
export PORT=3000
go run main.go

# Or inline
PORT=3000 go run main.go
```

### Using .env File (Optional)

Create a `.env` file:
```bash
PORT=8080
OUTPUT_DIR=./output
```

Load with a tool like `godotenv`:
```bash
go get github.com/joho/godotenv
```

## IDE Setup

### VS Code

1. Install Go extension
2. Open project folder
3. VS Code will auto-detect go.mod
4. Enable auto-formatting: `"go.formatTool": "gofmt"`

### GoLand / IntelliJ IDEA

1. Open project folder
2. IDE will auto-import dependencies
3. Configure Go SDK path
4. Set working directory to project root

### Vim/Neovim

Install vim-go plugin:
```vim
Plug 'fatih/vim-go'
```

## Database Setup (Future Enhancement)

Currently uses in-memory storage. To add database:

### PostgreSQL Setup

```bash
# Install PostgreSQL
brew install postgresql  # macOS
sudo apt-get install postgresql  # Ubuntu

# Create database
createdb itinerary_db

# Update connection string in code
```

### MongoDB Setup

```bash
# Install MongoDB
brew install mongodb-community  # macOS

# Start MongoDB
brew services start mongodb-community

# Update connection in code
```

## Docker Setup (Optional)

Create `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o itinerary-api

EXPOSE 8080

CMD ["./itinerary-api"]
```

Build and run:
```bash
docker build -t itinerary-api .
docker run -p 8080:8080 itinerary-api
```

## Troubleshooting Setup

### Issue: "go: command not found"

**Solution:** Install Go or add to PATH
```bash
# Add to ~/.bashrc or ~/.zshrc
export PATH=$PATH:/usr/local/go/bin
source ~/.bashrc
```

### Issue: "module not found"

**Solution:** Run go mod download
```bash
go mod download
go mod tidy
```

### Issue: "permission denied: ./itinerary-api"

**Solution:** Make binary executable
```bash
chmod +x itinerary-api
```

### Issue: "bind: address already in use"

**Solution:** Kill process on port 8080
```bash
# Find process
lsof -ti:8080

# Kill process
lsof -ti:8080 | xargs kill -9

# Or use different port
PORT=3000 go run main.go
```

### Issue: "cannot create output directory"

**Solution:** Create manually with permissions
```bash
mkdir -p output
chmod 755 output
```

### Issue: Dependencies not downloading

**Solution:** Clear module cache and retry
```bash
go clean -modcache
go mod download
```

### Issue: Import cycle error

**Solution:** Check package imports, ensure no circular dependencies

## Development Workflow

### Recommended Setup

1. **Terminal 1:** Run the server
```bash
go run main.go
```

2. **Terminal 2:** Test APIs
```bash
./scripts/test_api.sh
```

3. **Terminal 3:** Monitor logs/outputs
```bash
tail -f server.log  # if logging to file
```

### Hot Reload Setup

Install Air for automatic reloading:

```bash
# Install Air
go install github.com/cosmtrek/air@latest

# Create .air.toml config
cat > .air.toml << 'EOF'
root = "."
tmp_dir = "tmp"

[build]
  cmd = "go build -o ./tmp/main ."
  bin = "tmp/main"
  include_ext = ["go"]
  exclude_dir = ["tmp", "vendor", "output"]
  delay = 1000
EOF

# Run with hot reload
air

# Or using Makefile
make dev
```

## Production Deployment

### Build Optimized Binary

```bash
# Build with optimizations
go build -ldflags="-s -w" -o itinerary-api

# Verify binary size
ls -lh itinerary-api
```

### Systemd Service (Linux)

Create `/etc/systemd/system/itinerary-api.service`:

```ini
[Unit]
Description=Itinerary Builder API
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/itinerary-api
ExecStart=/opt/itinerary-api/itinerary-api
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable itinerary-api
sudo systemctl start itinerary-api
sudo systemctl status itinerary-api
```

### Using PM2 (Alternative)

```bash
# Install PM2
npm install -g pm2

# Create ecosystem.config.js
module.exports = {
  apps: [{
    name: 'itinerary-api',
    script: './itinerary-api',
    instances: 1,
    autorestart: true,
    watch: false,
    max_memory_restart: '1G',
  }]
};

# Start with PM2
pm2 start ecosystem.config.js
pm2 save
pm2 startup
```

## Testing Setup

### Unit Tests (Future)

```bash
# Run tests
go test ./...

# With coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Integration Tests

```bash
# Make test script executable
chmod +x scripts/test_api.sh

# Run integration tests
./scripts/test_api.sh
```

## Next Steps

After successful setup:

1. ✅ Run test script: `./scripts/test_api.sh`
2. ✅ Create sample itinerary: `make create-sample`
3. ✅ Generate PDF and check output folder
4. ✅ Import Postman collection for manual testing
5. ✅ Review generated PDF quality
6. ✅ Customize for your needs

## Support & Resources

- **Go Documentation:** https://go.dev/doc/
- **Gorilla Mux:** https://github.com/gorilla/mux
- **gofpdf:** https://github.com/jung-kurt/gofpdf
- **Project README:** See README.md for API documentation

## Quick Reference Commands

```bash
# Start server
go run main.go

# Run tests
./scripts/test_api.sh

# Create sample
make create-sample

# Build binary
go build

# Clean outputs
make clean

# View health
curl http://localhost:8080/health
```

---

**Setup Complete! 🎉**

Proceed to [TESTING_GUIDE.md](TESTING_GUIDE.md) for testing instructions.