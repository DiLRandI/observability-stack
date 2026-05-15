## Build stage
FROM golang AS builder

WORKDIR /src

# Copy go.mod and go.sum first to take advantage of caching
COPY go.mod ./
RUN go mod download

# Copy the application source
COPY . .

# Build a statically linked binary for Linux/amd64
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/app

## Runtime stage
FROM alpine
WORKDIR /app

COPY --from=builder /bin/app /usr/local/bin/app

# Create log directory inside the image.  It will be mounted by docker-compose.
RUN mkdir -p /var/log/app

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/app"]