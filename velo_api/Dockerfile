FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency files from the current directory (velo_api)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code (cmd, internal, etc.)
COPY . .

# Build the binary from the cmd directory
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd
RUN chmod +x main

# Final minimal production image
FROM alpine:3.19

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/main .

EXPOSE 50051

CMD ["./main"]
