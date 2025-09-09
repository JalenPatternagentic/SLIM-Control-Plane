FROM golang:1.24 AS builder

WORKDIR /app

# Copy the entire control-plane context
COPY . .

# Build from the control-plane subdirectory  
WORKDIR /app/control-plane
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o control-plane ./cmd

# Use distroless image for final stage
FROM gcr.io/distroless/static:nonroot

WORKDIR /

# Copy the binary
COPY --from=builder /app/control-plane/control-plane /control-plane
COPY --from=builder /app/control-plane/config/config.yaml /config.yaml

# Use the binary as entrypoint
ENTRYPOINT ["/control-plane", "--config", "/config.yaml"]
