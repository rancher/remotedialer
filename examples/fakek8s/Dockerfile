FROM registry.suse.com/bci/golang:1.27@sha256:73871092c6d429d74349ce417f6f8c341e608e817748aaf6d1877546de6c531a AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:bb5b2ba7a30ebb22788cb4dbb850b54b1518d1465d00955b3b9e65edbcd22c3e
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
