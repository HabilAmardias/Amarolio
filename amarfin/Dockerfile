FROM golang:1.26-alpine AS build-stage

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 GOOS=linux go build -o amarolio-amarfin main.go

FROM alpine:latest AS release-stage

WORKDIR /

RUN apk add --no-cache ca-certificates tzdata libgcc

COPY --from=build-stage /app/amarolio-amarfin amarolio-amarfin
COPY --from=build-stage /app/db ./db

RUN mkdir -p /data

EXPOSE 3000

ENTRYPOINT [ "/bin/sh", "-c", "/amarolio-amarfin"]
