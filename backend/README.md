# Plant Disease Detection Backend

Go backend API for the plant disease detection mobile application. Receives plant images, performs ML inference, and returns disease analysis results.

## Features

- 🚀 Fast and lightweight Go API
- 🖼️ Image upload and validation
- 🤖 ML-powered disease detection (mock mode available)
- 🔄 CORS enabled for mobile app access
- ✅ Health check endpoint
- 📊 Structured JSON responses

## Prerequisites

- Go 1.21 or higher
- (Optional) Python 3.8+ for ML microservice mode

## Quick Start

### 1. Install Dependencies

```bash
cd backend
go mod download
```

### 2. Run the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### 3. Test the API

**Health Check:**
```bash
curl http://localhost:8080/health
```

**Analyze Image:**
```bash
curl -X POST http://localhost:8080/api/analyze \
  -F "image=@path/to/plant-image.jpg"
```

## API Endpoints

### POST `/api/analyze`

Analyzes a plant image for disease detection.

**Request:**
- Method: `POST`
- Content-Type: `multipart/form-data`
- Body: `image` (file, JPEG or PNG, max 10MB)

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "imageUri": "uploaded://filename.jpg",
    "plantType": "Tomato",
    "diseaseName": "Tomato Late Blight",
    "confidence": 92.5,
    "severity": "Severe",
    "description": "Late blight is a serious disease...",
    "treatments": [
      "Remove and destroy infected plants immediately",
      "Apply copper-based fungicides",
      "..."
    ],
    "timestamp": 1701234567890
  }
}
```

### GET `/health`

Health check endpoint.

**Response:**
```json
{
  "status": "healthy",
  "message": "Plant Disease Detection API is running",
  "version": "1.0.0"
}
```

## Configuration

Create a `.env` file (optional):

```env
PORT=8080
MODE=mock
```

## Project Structure

```
backend/
├── main.go              # Server entry point
├── go.mod              # Go module definition
├── handlers/           # HTTP request handlers
│   ├── analyze.go     # Image analysis endpoint
│   └── health.go      # Health check endpoint
├── models/            # Data models
│   └── disease.go    # Disease result types
└── services/         # Business logic
    ├── ml_service.go # ML service interface
    └── mock_ml.go    # Mock ML implementation
```

## Development

### Running in Development Mode

```bash
# With auto-reload (install air first: go install github.com/cosmtrek/air@latest)
air

# Or standard run
go run main.go
```

### Building for Production

```bash
go build -o plant-disease-api main.go
./plant-disease-api
```

### Testing with Mobile App

1. Start the backend server
2. Update the mobile app's API URL:
   - For Android emulator: `http://10.0.2.2:8080`
   - For iOS simulator: `http://localhost:8080`
   - For physical device: `http://<your-ip>:8080`

## ML Integration

Currently running in **mock mode** with realistic test data. To integrate a real ML model:

1. **Option A: Python Microservice**
   - Create a Flask/FastAPI service that loads your TensorFlow model
   - Update `ML_SERVICE_URL` in `.env`
   - Implement HTTP client in Go to call the Python service

2. **Option B: TensorFlow Go**
   - Use TensorFlow Go bindings
   - Load saved model directly in Go
   - Requires TensorFlow C library

## Supported Plant Types

- 🍎 Apple
- 🍅 Tomato
- 🥔 Potato
- 🌽 Corn
- 🍇 Grape

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Successful analysis
- `400 Bad Request` - Invalid image format or missing file
- `500 Internal Server Error` - Server or ML service error

## License

MIT
