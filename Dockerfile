FROM golang:1.26-alpine AS builder

WORKDIR /app


COPY go.mod ./

# COPY go.sum ./ 

RUN go mod download


COPY . .


RUN go build -o /libp2p-node ./node1/main.go


FROM alpine:latest
COPY --from=builder /libp2p-node /libp2p-node
ENTRYPOINT ["/libp2p-node"]
