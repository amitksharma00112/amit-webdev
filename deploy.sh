#!/usr/bin/env bash
# =====================================================================
#  deploy.sh — single-file production deploy for amit-webdev
#  - frontend (Vite) build  -> frontend/dist
#  - backend  (Go)  build   -> backend/api
#  - content ko git ke BAAHAR /var/lib/amit-webdev/content par seed
#  - systemd service + nginx reverse proxy (SPA fallback + /api + /uploads)
#  - optional HTTPS via certbot
#
#  RUN (repo root se):
#    chmod +x deploy.sh
#    sudo DOMAIN=amit-webdev.com EMAIL=you@example.com ./deploy.sh
#
#  Optional env overrides:
#    APP_DIR   (default: script ka folder = repo root)
#    ADMIN_TOKEN (default: reuse /etc/amit-webdev.env, warna auto-generate)
#    RUN_USER  (default: sudo karne wala user)
#    CONTENT_DIR (default: /var/lib/amit-webdev/content)
#    APP_PORT  (default: 8080)
# =====================================================================
set -euo pipefail

# ---------- inputs ----------
APP_DIR="${APP_DIR:-$(cd "$(dirname "$0")" && pwd)}"
DOMAIN="${DOMAIN:-}"
EMAIL="${EMAIL:-}"
APP_PORT="${APP_PORT:-8080}"
SERVICE="amit-webdev"
RUN_USER="${RUN_USER:-${SUDO_USER:-$(stat -c '%U' "$APP_DIR")}}"
CONTENT_DIR="${CONTENT_DIR:-/var/lib/amit-webdev/content}"
ENV_FILE="/etc/amit-webdev.env"

# ---------- helpers ----------
log()  { printf "\033[1;34m[deploy]\033[0m %s\n" "$*"; }
die()  { printf "\033[1;31m[error]\033[0m %s\n" "$*" >&2; exit 1; }
as_user() { sudo -u "$RUN_USER" -H bash -lc "$1"; }

# ---------- preflight ----------
[ "$(id -u)" -eq 0 ] || die "root se chalao: sudo DOMAIN=... EMAIL=... ./deploy.sh"
[ -n "$DOMAIN" ] || die "DOMAIN set karo, e.g. sudo DOMAIN=amit-webdev.com EMAIL=you@example.com ./deploy.sh"
[ -f "$APP_DIR/backend/go.mod" ] || die "APP_DIR galat: $APP_DIR (repo root hona chahiye)"
for c in go node npm nginx systemctl curl; do
  command -v "$c" >/dev/null || die "'$c' install nahi hai. Pehle: apt install -y $c"
done

log "APP_DIR   = $APP_DIR"
log "DOMAIN    = $DOMAIN"
log "RUN_USER  = $RUN_USER"
log "CONTENT   = $CONTENT_DIR"

# ---------- admin token (no insecure default) ----------
if [ -z "${ADMIN_TOKEN:-}" ]; then
  if [ -f "$ENV_FILE" ] && grep -q '^ADMIN_TOKEN=' "$ENV_FILE"; then
    ADMIN_TOKEN="$(grep '^ADMIN_TOKEN=' "$ENV_FILE" | cut -d= -f2-)"
    log "ADMIN_TOKEN: existing /etc/amit-webdev.env se reuse"
  else
    ADMIN_TOKEN="$(openssl rand -hex 24 2>/dev/null || head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | cut -c1-32)"
    log "ADMIN_TOKEN: naya generate kiya"
  fi
fi

# ---------- 1) frontend build ----------
log "frontend build..."
as_user "cd '$APP_DIR/frontend' && (npm ci || npm install) && npm run build"
[ -f "$APP_DIR/frontend/dist/index.html" ] || die "frontend/dist/index.html nahi bana"

# ---------- 2) backend build ----------
log "backend build..."
as_user "cd '$APP_DIR/backend' && go build -o api ./cmd/api"
[ -x "$APP_DIR/backend/api" ] || die "backend/api binary nahi bana"

# ---------- 3) content ko git ke bahar seed ----------
log "content dir seed..."
install -d -o "$RUN_USER" -g "$RUN_USER" -m 755 "$(dirname "$CONTENT_DIR")"
if [ ! -d "$CONTENT_DIR" ] || [ -z "$(ls -A "$CONTENT_DIR" 2>/dev/null || true)" ]; then
  mkdir -p "$CONTENT_DIR"
  cp -r "$APP_DIR/backend/content/." "$CONTENT_DIR/"
  log "seed kiya: $APP_DIR/backend/content -> $CONTENT_DIR"
else
  log "content already present, seed skip"
fi
chown -R "$RUN_USER":"$RUN_USER" "$(dirname "$CONTENT_DIR")"

# ---------- 4) env file ----------
umask 077
cat > "$ENV_FILE" <<EOF
SERVER_ADDR=127.0.0.1:${APP_PORT}
CONTENT_DIR=${CONTENT_DIR}
ADMIN_TOKEN=${ADMIN_TOKEN}
EOF
chmod 600 "$ENV_FILE"

# ---------- 5) systemd service ----------
log "systemd service likh raha hoon..."
cat > "/etc/systemd/system/${SERVICE}.service" <<EOF
[Unit]
Description=amit-webdev Go API
After=network.target

[Service]
User=${RUN_USER}
WorkingDirectory=${APP_DIR}/backend
EnvironmentFile=${ENV_FILE}
Environment="PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin:${HOME}/go/bin"
ExecStart=${APP_DIR}/backend/api
Restart=always
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now "${SERVICE}"
sleep 1
curl -fsS "http://127.0.0.1:${APP_PORT}/api/health" >/dev/null || die "backend health check fail (journalctl -u ${SERVICE})"
log "backend healthy (127.0.0.1:${APP_PORT})"

# ---------- 6) nginx site ----------
log "nginx config likh raha hoon..."
cat > "/etc/nginx/sites-available/${SERVICE}" <<'EOF'
server {
    listen 80;
    server_name __DOMAIN__ __WWW__;

    root __APP_DIR__/frontend/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:__PORT__;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        client_max_body_size 12m;
    }

    location /uploads/ {
        proxy_pass http://127.0.0.1:__PORT__;
        proxy_set_header Host $host;
    }
}
EOF
sed -i "s|__DOMAIN__|${DOMAIN}|g; s|__WWW__|www.${DOMAIN}|g; s|__APP_DIR__|${APP_DIR}|g; s|__PORT__|${APP_PORT}|g" \
  "/etc/nginx/sites-available/${SERVICE}"

ln -sf "/etc/nginx/sites-available/${SERVICE}" "/etc/nginx/sites-enabled/${SERVICE}"
rm -f /etc/nginx/sites-enabled/default
nginx -t
systemctl reload nginx

# ---------- 7) firewall ----------
if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  ufw allow 'Nginx Full' >/dev/null 2>&1 || true
  log "ufw: Nginx Full allow"
fi

# ---------- 8) HTTPS ----------
if [ -n "$EMAIL" ] && command -v certbot >/dev/null 2>&1; then
  log "certbot se HTTPS..."
  certbot --nginx -d "$DOMAIN" -d "www.$DOMAIN" -m "$EMAIL" \
    --agree-tos --redirect --non-interactive || \
    log "certbot fail — DNS point kar raha hai? baad me dobara chalao."
else
  log "EMAIL nahi / certbot nahi -> HTTPS skip."
  log "Baad me: sudo certbot --nginx -d ${DOMAIN} -d www.${DOMAIN}"
fi

# ---------- done ----------
printf "\n\033[1;32m=== DEPLOY DONE ===\033[0m\n"
printf "Site     : http://%s  (HTTPS ke baad https://%s)\n" "$DOMAIN" "$DOMAIN"
printf "Admin    : http://%s/admin\n" "$DOMAIN"
printf "Token    : sudo grep ADMIN_TOKEN %s\n" "$ENV_FILE"
printf "Logs     : journalctl -u %s -f\n" "$SERVICE"
printf "Update   : code change -> git pull (agar VPS) -> ./deploy.sh dobara\n"