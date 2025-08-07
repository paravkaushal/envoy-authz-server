# ---------- STAGE 1: Build the binary ----------
FROM golang:1.24.5 AS builder

WORKDIR /app

# Copy go.mod and source
COPY go.mod .
COPY authz-server.go .

# Build a static binary (no glibc dependency)
ENV CGO_ENABLED=0
RUN go build -o authz-server

# ---------- STAGE 2: Create minimal runtime image ----------
FROM gcr.io/distroless/static:nonroot

# Copy the binary from builder stage
COPY --from=builder /app/authz-server /authz-server

# Use non-root user for safety
USER nonroot

# Run the server
CMD ["/authz-server"]
