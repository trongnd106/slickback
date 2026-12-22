# BSmart Service — pure Go, deterministic, no LLM.
# Build from the service/ directory:
#   docker build -t bsmart-service ./service
# Run:
#   docker run --rm -p 8001:8001 -v "$PWD/service/storage:/data/storage" bsmart-service

FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/bsmart-service ./cmd/server

FROM alpine:3.20

# DejaVu fonts for Vietnamese diacritics in the generated PDF.
RUN apk add --no-cache ca-certificates ttf-dejavu

COPY --from=build /out/bsmart-service /usr/local/bin/bsmart-service
# Runtime config lives next to the process working directory:
# conf.docker.json is selected via SERVICE_CONFIG by docker-compose (it binds
# 0.0.0.0 and stores worksheets under /data/storage).
COPY conf.json conf.docker.json log4go.json /srv/bsmart/
WORKDIR /srv/bsmart

EXPOSE 8001
VOLUME ["/data/storage"]

ENTRYPOINT ["/usr/local/bin/bsmart-service"]
