# Multi-stage single container (React SPA + Go API) for Google Cloud Run.
# Build from the repository root:
#   docker build -t kobrala:prod .
FROM node:22-alpine AS frontend-build
WORKDIR /app
COPY package.json package-lock.json tsconfig.base.json ./
COPY apps/frontend/package.json apps/frontend/
COPY apps/backend/package.json apps/backend/
COPY apps/edge/package.json apps/edge/
COPY packages/contracts/package.json packages/contracts/
RUN npm ci -w @platform/frontend -w @platform/contracts --include-workspace-root=true --ignore-scripts --no-audit --no-fund
COPY packages/contracts packages/contracts
COPY apps/frontend apps/frontend
RUN npm run build -w @platform/frontend

FROM golang:1.24-alpine AS backend-build
WORKDIR /src
COPY apps/backend/go.mod apps/backend/go.sum ./
RUN go mod download
COPY apps/backend/cmd ./cmd
COPY apps/backend/internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend-build /out/api /api
COPY --from=frontend-build /app/apps/frontend/dist /web
ENV HOST=0.0.0.0 PORT=8080 STATIC_DIR=/web AUTH_MODE=strict
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
