# syntax=docker/dockerfile:1.7

FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS builder

WORKDIR /src

# Build args automatically provided by BuildKit/buildx.
ARG TARGETOS
ARG TARGETARCH

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/server ./cmd/server
COPY web ./web
COPY model.json ./model.json

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -ldflags='-s -w' -o /out/server ./cmd/server

FROM alpine:3.20

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /out/server /app/server
COPY --from=builder /src/web /app/web
COPY --from=builder /src/model.json /app/model.json

ENV PORT=8080 \
    MODEL_PATH=/app/model.json \
    AGENT_DELAY_MS=500

EXPOSE 8080
USER app

CMD ["/app/server"]
