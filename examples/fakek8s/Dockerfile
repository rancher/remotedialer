FROM registry.suse.com/bci/golang:1.27@sha256:5f893c1ad38bc1117d0edcaaaf4c9120aefe10c22cd73bbca0b66d45d3a712f7 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:71bccfc3e2e88dc1478e30c4f1e0f4071fafe187f3070240e3b67489fe80384a
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
