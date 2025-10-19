FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod* ./

RUN go mod download

COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /stress-tester .

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=builder /stress-tester /stress-tester

ENTRYPOINT ["/stress-tester"]