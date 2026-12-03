FROM golang:1.24-bookworm
USER root
RUN apt-get update && apt-get install -y --no-install-recommends qpdf && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY . .
RUN go build -o /usr/local/bin/smoke ./cmd/smoke
CMD ["sh", "test.sh"]
