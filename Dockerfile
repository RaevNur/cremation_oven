FROM golang:1.24 AS builder

ADD . /app/
WORKDIR /app

RUN go mod download
RUN CGO_ENABLED=1 GOOS=linux go build -o ./bin/crematorium-api ./cmd/app

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates sqlite3 libsqlite3-0 \
    && rm -rf /var/lib/apt/lists/* \

WORKDIR /root/
COPY --from=builder /app/bin/crematorium-api .
COPY --from=builder /app/config/config.yml ./config/config.yml

EXPOSE 8080
CMD ["./crematorium-api"]