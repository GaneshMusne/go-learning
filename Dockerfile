# Stage 1: Build a single static binary (no JVM needed at runtime).
FROM golang:1.26-alpine AS builder
WORKDIR /src

# Cache module downloads before copying source code (like caching pom.xml dependencies).
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Pre-create /data owned by distroless nonroot (uid/gid 65532) for SQLite persistence.
RUN mkdir -p /data && chown 65532:65532 /data

# Stage 2: Minimal distroless runtime (~20-25 MB total image).
FROM gcr.io/distroless/static-debian12:nonroot
ENV PORT=8080
ENV DB_PATH=/data/tasks.db

COPY --from=builder --chown=65532:65532 /data /data
COPY --from=builder /out/api /api

EXPOSE 8080
ENTRYPOINT ["/api"]
