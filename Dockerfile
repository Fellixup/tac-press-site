FROM golang:1.24-alpine AS lead
WORKDIR /src
COPY lead/ .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /lead .

FROM caddy:2-alpine
COPY --from=lead /lead /usr/local/bin/lead
COPY Caddyfile /etc/caddy/Caddyfile
COPY index.html galereya.html /srv/
COPY img /srv/img
COPY video /srv/video
# lead: Telegram'ga ariza yuboradigan kichik servis (127.0.0.1:9000), Caddy uni /api/lead orqali ochadi
CMD ["sh", "-c", "lead & exec caddy run --config /etc/caddy/Caddyfile --adapter caddyfile"]
