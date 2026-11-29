# syntax=docker/dockerfile:1

# One image with the API and the built web app. The Go server answers /api
# and /healthz and serves the web app for every other path. The runtime
# stage is distroless, has no shell or build tools, and runs as non-root.
# "make docker" builds and runs it on http://localhost:7342.

FROM node:26-alpine AS web
WORKDIR /src
COPY apps/web-calculator/package.json apps/web-calculator/package-lock.json ./
RUN npm ci
COPY apps/web-calculator/ ./
RUN npm run build

FROM golang:1.27-alpine AS api
WORKDIR /src
COPY apps/api-calculator/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=api /out/api ./api
COPY --from=web /src/dist ./web
ENV PORT=7341 \
    STATIC_DIR=/app/web
EXPOSE 7341
ENTRYPOINT ["/app/api"]
