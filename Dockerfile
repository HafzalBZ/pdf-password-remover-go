FROM golang:1.24-bookworm
USER root
RUN ! command -v qpdf
WORKDIR /app
COPY . .
RUN go build -o /usr/local/bin/smoke ./cmd/smoke
CMD ["sh", "test.sh"]
