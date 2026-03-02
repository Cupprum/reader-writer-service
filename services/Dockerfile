FROM golang:1.24-alpine AS builder
ARG APP_NAME=reader

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o app_bin ./${APP_NAME}/cmd/${APP_NAME}.go

FROM alpine:latest
RUN apk --no-cache add curl
WORKDIR /root/
COPY --from=builder /app/app_bin /root/app_bin
RUN mkdir -p /data

ENTRYPOINT ["./app_bin"]