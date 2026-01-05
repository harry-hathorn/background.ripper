# Build stage
FROM golang:1.25-bookworm AS builder

WORKDIR /build

# Copy go mod files (for caching)
COPY go.mod go.sum* ./
RUN go mod download || true

# Copy source and build
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags='-s -w' -o background-ripper .

# Runtime stage - CUDA + ffmpeg with hardware acceleration
FROM nvidia/cuda:12.4.0-runtime-ubuntu22.04

# Install ffmpeg with full codec and hardware acceleration support
RUN apt-get update && apt-get install -y --no-install-recommends \
    ffmpeg \
    && rm -rf /var/lib/apt/lists/*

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
