FROM registry.suse.com/bci/golang:1.27@sha256:73871092c6d429d74349ce417f6f8c341e608e817748aaf6d1877546de6c531a AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:c8177755361bae3cfd4ac1b495a5c873807db0e8734751a29f662673b7be6fdc
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
