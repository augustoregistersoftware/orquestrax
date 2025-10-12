# Etapa 1: build
FROM golang:1.25 AS builder

WORKDIR /orquestrax
COPY . .

RUN go mod tidy && \
    go build -o orquestrax .

# Etapa 2: runtime
FROM golang:1.22

WORKDIR /orquestrax
COPY --from=builder /orquestrax/orquestrax .

EXPOSE 8080
CMD ["./orquestrax"]
