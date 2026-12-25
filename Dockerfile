FROM node:22-alpine AS frontend
WORKDIR /ui
COPY web/vue/package.json web/vue/package-lock.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY web/vue/ ./
RUN npm run build

FROM golang:1.26-alpine AS builder
RUN apk add --no-cache build-base
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY --from=frontend /ui/dist/ ./web/vue/dist/
RUN go run github.com/rakyll/statik -src=web/vue/dist -dest=internal -f \
    && CGO_ENABLED=1 go build -trimpath -o /out/gocron ./cmd/gocron

FROM alpine:3.23

RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && addgroup -S app && adduser -S -G app app \
    && mkdir -p /app/conf /app/data /app/log \
    && chown -R app:app /app

WORKDIR /app
COPY --from=builder /out/gocron /app/gocron
USER app
EXPOSE 5920
ENTRYPOINT ["/app/gocron", "web"]
CMD ["--host", "0.0.0.0"]
