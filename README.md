# Envoy External Authorization Server

This directory contains an external authorization server for Envoy Proxy that implements geographic IP-based access control with token authentication.

## Overview

The authorization server provides:
- **Geographic IP filtering** - Allow/block access based on client's country (currently configured for India)
- **Token-based authentication** - Validates `x-auth-token` header
- **Comprehensive logging** - Detailed request logging for debugging and monitoring



## Local Development

### Prerequisites
- Go 1.19 or later
- Docker (for containerization)

### Running Locally

```bash
# Run the server
go run *.go

# The server will start on port 9000
# Logs will show: "Authz server listening on :9000..."
```

## API Endpoints

### Authorization Check
- **Endpoint**: `/check/`
- **Method**: Any HTTP method
- **Headers**: 
  - `x-auth-token`: Authentication token (required)
- **Response Codes**:
  - `200 OK`: Authorization granted
  - `403 Forbidden`: Authorization denied (invalid token or blocked geography)
  - `500 Internal Server Error`: GeoIP lookup failed

### Health Check
- **Endpoint**: `/` (catch-all)
- **Method**: Any HTTP method
- **Response**: `404 Not Found` with warning logged
