FROM registry.suse.com/bci/golang:1.27@sha256:182c55128c46dd2284ce07a9afaa4c05307c92f8014e0d3b0c256a4643b01923 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:19585a0ead0982c591cc7d2e65f221789a9df59b00773f927e49c1475f9d5537
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
