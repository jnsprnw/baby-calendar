FROM golang:1.27-alpine AS builder

WORKDIR /app

# Kopiere go.mod und go.sum, lade Abhängigkeiten
COPY go.mod go.sum ./
RUN go mod download

# Kopiere den Quellcode
COPY . .

# Kompiliere die Anwendung
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o main .

# Verwende ein minimales Alpine-Image für die Ausführung
FROM alpine:3.24

# Unprivilegierter Benutzer mit fester UID/GID 10001 für die Ausführung.
# Ein gemountetes Cache-Verzeichnis muss 10001:10001 gehören.
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app -H -h /app app

WORKDIR /app

# Kopiere die kompilierte Anwendung
COPY --from=builder /app/main .

# Kopiere notwendige Daten und Konfigurationen
COPY --from=builder /app/data ./data

# Erstelle das Cache-Verzeichnis und übergebe es an den App-Benutzer
RUN mkdir -p /app/.cache && chown app:app /app/.cache && chmod 700 /app/.cache

USER app

# Exponiere den Port, den deine App verwendet
EXPOSE 8080

# Starte die Anwendung
CMD ["./main"]
