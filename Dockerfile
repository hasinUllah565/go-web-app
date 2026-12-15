# Stage 1: use the Go image to build the app
FROM golang:1.22 AS base

# Set the working folder inside the image
WORKDIR /app

# Copy the module file first so dependency downloads are cached
COPY go.mod .

# Download dependencies (none yet, but this keeps the cache layer ready)
RUN go mod download

# Copy the rest of the source code, including static/
COPY . .

# Build a static binary named "main" (static/ is embedded inside it)
RUN CGO_ENABLED=0 go build -o main .

# Stage 2: a tiny final image, with no Go tools or shell
FROM gcr.io/distroless/static:nonroot

# Copy only the compiled binary from the build stage
COPY --from=base /app/main /main

# Document the port the app listens on
EXPOSE 8080

# Start the web server

CMD ["/main"]
