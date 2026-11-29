# syntax=docker/dockerfile:1

# Image of the API service. The runtime stage is distroless, has no shell
# or build tools, and runs as a non-root user.

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV PORT=7341
EXPOSE 7341
ENTRYPOINT ["/api"]
