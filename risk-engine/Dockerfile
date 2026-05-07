FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /service ./cmd/main.go

FROM gcr.io/distroless/static-debian12
COPY --from=builder /service /service
EXPOSE 8086
USER nonroot:nonroot
ENTRYPOINT ["/service"]
