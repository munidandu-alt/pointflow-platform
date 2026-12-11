# syntax=docker/dockerfile:1
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tile-worker ./cmd/tile-worker

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/tile-worker /tile-worker
USER nonroot:nonroot
ENTRYPOINT ["/tile-worker"]
