FROM registry.suse.com/bci/golang:1.27@sha256:41859e58e3796cbb7ad1e99d4bbbe52cf0c4e8522ab246cae8cb6e8d57436e3c AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:71bccfc3e2e88dc1478e30c4f1e0f4071fafe187f3070240e3b67489fe80384a
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
