FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/renderer ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache chromium ca-certificates
RUN addgroup -S app && adduser -S app -G app
WORKDIR /srv
COPY --from=builder /out/renderer /usr/local/bin/renderer
ENV PORT=8080
ENV CHROME_BIN=/usr/bin/chromium-browser
ENV BLOCK_PRIVATE_NETWORKS=true
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/renderer"]
