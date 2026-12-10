# Heimdall — LOCAL DOCUMENT INTELLIGENCE
# Multi-stage image for server / NAS-side deployments.

FROM golang:1.27-bookworm AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN go build -trimpath -ldflags="-s -w -X heimdall/internal/version.Version=${VERSION}" -o /out/heimdall ./cmd/heimdall

FROM debian:bookworm-slim
RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates poppler-utils tesseract-ocr tesseract-ocr-deu tesseract-ocr-eng \
  && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /out/heimdall /usr/local/bin/heimdall
COPY config.example.yaml /app/config.example.yaml
COPY config.docker.yaml /app/config.yaml

RUN mkdir -p /data \
  && useradd --system --uid 10001 --home /data heimdall \
  && chown -R heimdall:heimdall /data /app

USER heimdall
VOLUME ["/data"]
EXPOSE 8787

ENTRYPOINT ["heimdall"]
CMD ["-config", "/app/config.yaml"]
