FROM golang:1.25.6-alpine3.23 AS builder

WORKDIR /tsfauth

COPY go.mod go.sum ./

RUN go mod download

COPY tsfauth.go .

RUN go build -o tsfauth tsfauth.go

FROM scratch

COPY --from=builder /tsfauth/tsfauth /tsfauth

ENV TSFAUTH_DATADIR=/data

VOLUME /data

ENTRYPOINT ["/tsfauth"]
