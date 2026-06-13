FROM golang:1.26.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && go build -o /bin/api ./cmd/api

FROM alpine:3.22 AS runner
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /bin/api /app/api
EXPOSE 8080
USER app
CMD ["/app/api"]
