FROM registry.suse.com/bci/golang:1.27@sha256:20025c10e423bc9ac419ea218073d3de1a06f2f38e3b74e11e6cea1471ac9a01 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/tcp-client main.go

FROM registry.suse.com/bci/bci-micro:16.1@sha256:71bccfc3e2e88dc1478e30c4f1e0f4071fafe187f3070240e3b67489fe80384a
COPY --from=builder /app/tcp-client .

RUN ls .

CMD ["./tcp-client"]
