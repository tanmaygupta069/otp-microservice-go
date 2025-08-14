# Use the official Go image as the base image
FROM golang:1.22-alpine

# Set the working directory inside the container
WORKDIR /app

# Copy the Go modules files and download the dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application code
COPY . .

WORKDIR /app/cmd

# Build the Go application
RUN go build -o main main.go

# Expose the application port
EXPOSE 8080

# Command to run the application
CMD ["./main"]
