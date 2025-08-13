# STAGE 1
FROM golang:1.24.5 AS builder

WORKDIR /app

COPY go.mod .
COPY *.go .

ENV CGO_ENABLED=0
RUN go build -o authz-server

# STAGE 2
FROM gcr.io/distroless/static:nonroot

COPY --from=builder /app/authz-server /authz-server

USER nonroot

CMD ["/authz-server"]
