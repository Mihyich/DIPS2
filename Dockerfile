FROM golang:1.22-alpine AS builder

WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE
RUN go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/${SERVICE}

FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /out/service /service

USER app
ENTRYPOINT ["/service"]
