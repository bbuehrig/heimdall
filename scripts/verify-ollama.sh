#!/usr/bin/env bash
# Verify Ollama + configured vision model for Heimdall / HUGINN.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CONFIG="${1:-${ROOT}/config.yaml}"
URL="http://127.0.0.1:11434"
MODEL="llama3.2-vision:11b"

if [[ -f "${CONFIG}" ]]; then
  cfg_url="$(awk '/^huginn:/{f=1} f&&/ollama_url:/{print $2; exit}' "${CONFIG}" | tr -d '"')"
  cfg_model="$(awk '/^huginn:/{f=1} f&&/vision_model:/{print $2; exit}' "${CONFIG}" | tr -d '"')"
  [[ -n "${cfg_url}" ]] && URL="${cfg_url}"
  [[ -n "${cfg_model}" ]] && MODEL="${cfg_model}"
fi

echo "== Heimdall Ollama verify =="
echo "url:   ${URL}"
echo "model: ${MODEL}"
echo

if ! curl -fsS "${URL}/api/tags" >/dev/null; then
  echo "FAIL: cannot reach Ollama at ${URL}"
  echo "hint: start with  ollama serve"
  exit 1
fi
echo "OK: Ollama API reachable"

if ! curl -fsS "${URL}/api/tags" | grep -q "\"${MODEL}\""; then
  # tags may store name without exact string match for :latest aliases
  if ! ollama list 2>/dev/null | awk '{print $1}' | grep -qx "${MODEL}"; then
    echo "FAIL: model '${MODEL}' not found locally"
    echo "hint: ollama pull ${MODEL}"
    exit 1
  fi
fi
echo "OK: model present"

# Minimal vision round-trip: 1x1 PNG (base64) — proves multimodal endpoint accepts images.
TINY_PNG_B64="iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
RESP="$(curl -fsS "${URL}/api/generate" \
  -H 'Content-Type: application/json' \
  -d "{\"model\":\"${MODEL}\",\"prompt\":\"Reply with exactly OK\",\"images\":[\"${TINY_PNG_B64}\"],\"stream\":false,\"options\":{\"temperature\":0}}" )"

echo "${RESP}" | grep -qi '"response"' || {
  echo "FAIL: vision generate returned no response"
  echo "${RESP}" | head -c 400
  exit 1
}
echo "OK: vision generate accepted image payload"
echo
echo "All checks passed."
