# Etapa 1: Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Construye la aplicación. Asegúrate de que el path coincida con tu estructura (./cmd/server)
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

# Etapa 2: Runtime Stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates

COPY --from=builder /server /server

# Expone el puerto por defecto de Fiber
EXPOSE 8080

# Comando para ejecutar la aplicación
CMD ["/server"]
