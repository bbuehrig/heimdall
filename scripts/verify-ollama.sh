#!/usr/bin/env bash
# Verify Ollama + configured vision/text models for Heimdall / HUGINN.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CONFIG="${1:-${ROOT}/config.yaml}"
URL="http://127.0.0.1:11434"
VISION_MODEL="llama3.2-vision:11b"
TEXT_MODEL="llama3.2:3b"

if [[ -f "${CONFIG}" ]]; then
  cfg_url="$(awk '/^huginn:/{f=1} f&&/ollama_url:/{print $2; exit}' "${CONFIG}" | tr -d '"')"
  cfg_vision="$(awk '/^huginn:/{f=1} f&&/vision_model:/{print $2; exit}' "${CONFIG}" | tr -d '"')"
  cfg_text="$(awk '/^huginn:/{f=1} f&&/text_model:/{print $2; exit}' "${CONFIG}" | tr -d '"')"
  [[ -n "${cfg_url}" ]] && URL="${cfg_url}"
  [[ -n "${cfg_vision}" ]] && VISION_MODEL="${cfg_vision}"
  [[ -n "${cfg_text}" ]] && TEXT_MODEL="${cfg_text}"
fi

echo "== Heimdall Ollama verify =="
echo "url:          ${URL}"
echo "vision_model: ${VISION_MODEL}"
echo "text_model:   ${TEXT_MODEL}"
echo

if ! curl -fsS "${URL}/api/tags" >/dev/null; then
  echo "FAIL: cannot reach Ollama at ${URL}"
  echo "hint: start with  ollama serve"
  exit 1
fi
echo "OK: Ollama API reachable"

model_present() {
  local m="$1"
  if curl -fsS "${URL}/api/tags" | grep -q "\"${m}\""; then
    return 0
  fi
  ollama list 2>/dev/null | awk '{print $1}' | grep -qx "${m}"
}

if ! model_present "${VISION_MODEL}"; then
  echo "FAIL: vision model '${VISION_MODEL}' not found locally"
  echo "hint: ollama pull ${VISION_MODEL}"
  exit 1
fi
echo "OK: vision model present"

if ! model_present "${TEXT_MODEL}"; then
  echo "FAIL: text model '${TEXT_MODEL}' not found locally"
  echo "hint: ollama pull ${TEXT_MODEL}"
  exit 1
fi
echo "OK: text model present"

# Minimal vision round-trip: 1x1 PNG (base64) — proves multimodal endpoint accepts images.
TINY_PNG_B64="iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
RESP="$(curl -fsS "${URL}/api/generate" \
  -H 'Content-Type: application/json' \
  -d "{\"model\":\"${VISION_MODEL}\",\"prompt\":\"Reply with exactly OK\",\"images\":[\"${TINY_PNG_B64}\"],\"stream\":false,\"options\":{\"temperature\":0}}" )"

echo "${RESP}" | grep -qi '"response"' || {
  echo "FAIL: vision generate returned no response"
  echo "${RESP}" | head -c 400
  exit 1
}
echo "OK: vision generate accepted image payload"

TEXT_RESP="$(curl -fsS "${URL}/api/generate" \
  -H 'Content-Type: application/json' \
  -d "{\"model\":\"${TEXT_MODEL}\",\"prompt\":\"Reply with exactly OK\",\"format\":\"json\",\"stream\":false,\"options\":{\"temperature\":0,\"num_predict\":32}}" )"

echo "${TEXT_RESP}" | grep -qi '"response"' || {
  echo "FAIL: text generate returned no response"
  echo "${TEXT_RESP}" | head -c 400
  exit 1
}
echo "OK: text generate accepted prompt"
echo
echo "All checks passed."
