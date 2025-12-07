# Backend API Configuration

This file helps you configure the API URL for different environments.

## Current Configuration

The API is currently configured to use: `http://10.0.2.2:3001`

## Environment-Specific URLs

### Android Emulator
```typescript
const API_BASE_URL = 'http://10.0.2.2:3001';
```

### iOS Simulator
```typescript
const API_BASE_URL = 'http://localhost:3001';
```

### Physical Device (Same Network)
```typescript
const API_BASE_URL = 'http://YOUR_COMPUTER_IP:3001';
```

To find your computer's IP:
- **Windows**: Run `ipconfig` and look for IPv4 Address
- **Mac/Linux**: Run `ifconfig` or `ip addr`

## Changing the Configuration

Edit `detectify/services/diseaseDetection.ts` and update the `API_BASE_URL` constant at the top of the file.

## Backend Server

Make sure the Go backend is running:
```bash
cd backend
go run main.go
```

Or use the compiled executable:
```bash
cd backend
./plant-disease-api.exe
```

The server runs on port 8081 by default (configurable via PORT environment variable).
