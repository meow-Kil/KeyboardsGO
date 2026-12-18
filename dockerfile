# ---------- build ----------
FROM golang:1.26-alpine AS builder

WORKDIR /src

# Сначала зависимости — слой кэшируется между сборками
COPY go.mod go.sum ./
RUN go mod download

# Исходники
COPY . .

# Статически слинкованный бинарь (CGO не нужен: lib/pq — чистый Go)
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/srv

# ---------- runtime ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget

WORKDIR /app

COPY --from=builder /out/server /app/server
COPY --from=builder /src/static /app/static

# Непривилегированный пользователь
RUN adduser -D -H appuser
USER appuser

EXPOSE 1000

ENTRYPOINT ["/app/server"]