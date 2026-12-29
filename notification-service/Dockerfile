FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.work go.work.sum* ./
COPY api-gateway/go.mod api-gateway/go.sum* ./api-gateway/
COPY order-service/go.mod order-service/go.sum* ./order-service/
COPY inventory-service/go.mod inventory-service/go.sum* ./inventory-service/
COPY notification-service/go.mod notification-service/go.sum* ./notification-service/

RUN go mod download

COPY . .

ARG SERVICE_PKG
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/service "${SERVICE_PKG}"

FROM alpine:3.21
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /out/service /app/service
ENTRYPOINT ["/app/service"]