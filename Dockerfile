# Tahap 1 Membangun Program
FROM golang:1.26-alpine AS builder

# Menandai kalo misalnya nanti didalam container gunakan src sebagai folder utamanya
WORKDIR /src

# sebelum didownload maka copy terlebih dahulu
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pix2prompt-server ./cmd/server

# Tahap 2 : menjalankan program
FROM alpine:3.22
WORKDIR /app

RUN mkdir -p /app/storage/uploads
COPY --from=builder /out/pix2prompt-server /app/pix2prompt-server

EXPOSE 8080
CMD ["/app/pix2prompt-server"]
