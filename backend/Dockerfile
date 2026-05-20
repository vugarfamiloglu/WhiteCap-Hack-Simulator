FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /whitecap ./cmd/server

FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata && mkdir -p /data
WORKDIR /app
COPY --from=builder /whitecap /app/whitecap
EXPOSE 7000
ENV DATABASE_PATH=/data/whitecap.db
VOLUME ["/data"]
ENTRYPOINT ["/app/whitecap"]
