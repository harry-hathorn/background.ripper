# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Copy go mod files (for caching)
COPY go.mod go.sum* ./
RUN go mod download || true

# Copy source and build (patch out hwaccel cuda for CPU-only)
COPY *.go ./
RUN sed -i 's/-hwaccel cuda//' main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags='-s -w' -o background-ripper .

# Runtime stage - Alpine with ffmpeg
FROM alpine:3.20

RUN apk add --no-cache ffmpeg

WORKDIR /app

# Set up volumes for input/output
VOLUME ["/videos", "/output"]

# Copy binary from builder
COPY --from=builder /build/background-ripper .

# Default values can be overridden at runtime
ENV PATH=/videos
ENV OUTPUT=/output
ENV STEP=5
ENV WORKERS=3

ENTRYPOINT ["./background-ripper"]
CMD ["-path", "/videos", "-output", "/output", "-step", "5", "-workers", "3"]
