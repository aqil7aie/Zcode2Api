#!/data/data/com.termux/files/usr/bin/bash
# Zcode2Api Termux starter — run from anywhere: bash start.sh
cd "$(dirname "$0")" || exit 1
if ! command -v node >/dev/null 2>&1; then
  echo "Node.js is required for the captcha solver."
  echo "Install it with:  pkg install nodejs"
  exit 1
fi
chmod +x ./zcode2api
echo "Starting Zcode2Api — dashboard: http://127.0.0.1:3101"
echo "API base for Neconyan: http://127.0.0.1:3101/v1  (key: see AUTH_TOKEN in .env)"
exec ./zcode2api
