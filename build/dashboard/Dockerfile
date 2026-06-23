# Stage 1: build React SPA
FROM node:20-alpine AS ui-builder
WORKDIR /src/ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ ./
# Output goes directly to the Go package path expected by go:embed
RUN npm run build

# Stage 2: compile Go binary (with embedded UI)
FROM golang:1.26-alpine AS go-builder
WORKDIR /src
# Download deps first for layer caching
COPY go.mod go.sum ./
RUN go mod download
# Copy full source first, then overwrite UI dist with the fresh build from stage 1
COPY . .
COPY --from=ui-builder /src/pkg/dashboard/ui/dist ./pkg/dashboard/ui/dist
RUN CGO_ENABLED=0 GOEXPERIMENT=jsonv2 go build \
    -o /bin/trivy-operator-dashboard \
    ./cmd/trivy-operator-dashboard/...

# Final: minimal runtime image
FROM gcr.io/distroless/static:nonroot
COPY --from=go-builder /bin/trivy-operator-dashboard /trivy-operator-dashboard
USER nonroot:nonroot
ENTRYPOINT ["/trivy-operator-dashboard"]
