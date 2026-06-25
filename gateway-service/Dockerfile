# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy source files
COPY . .

# Run mod tidy to resolve dependencies and generate go.sum
RUN go mod tidy

# Build the gateway binary
RUN CGO_ENABLED=0 GOOS=linux go build -o gateway cmd/server/main.go

# Production stage
FROM alpine:3.18

WORKDIR /app
RUN mkdir -p /app/data

COPY --from=builder /app/gateway .
COPY --from=builder /app/static ./static

EXPOSE 8080

ENV PORT=8080
ENV DATABASE_PATH=/app/data/docuflow.db
ENV STATIC_DIR=/app/static
ENV PROCESSOR_URL=http://processor:5000

CMD ["./gateway"]
