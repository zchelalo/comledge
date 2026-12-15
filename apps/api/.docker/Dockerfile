FROM golang:1.27.1

WORKDIR /usr/src/app

RUN apt-get update \
  && apt-get install -y --no-install-recommends netcat-openbsd ca-certificates \
  && rm -rf /var/lib/apt/lists/*

RUN go install github.com/air-verse/air@v1.62.0
RUN CGO_ENABLED=0 go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8000
CMD ["sh", "scripts/docker-entrypoint.sh"]
