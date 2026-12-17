FROM registry.suse.com/bci/golang:1.27@sha256:41859e58e3796cbb7ad1e99d4bbbe52cf0c4e8522ab246cae8cb6e8d57436e3c AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:c8177755361bae3cfd4ac1b495a5c873807db0e8734751a29f662673b7be6fdc
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
