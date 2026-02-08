FROM golang:1.25.6-alpine3.23 AS builder

WORKDIR /tsfauth

COPY go.mod go.sum ./

RUN go mod download

COPY tsfauth.go .

ARG TAG_NAME
ARG COMMIT_HASH
ARG BUILD_TIMESTAMP

RUN CGO_ENABLED=0 go build -ldflags "-s -w \
    -X main.TagName=${TAG_NAME} \
    -X main.CommitHash=${COMMIT_HASH} \
    -X main.BuildTimestamp=${BUILD_TIMESTAMP}" -o tsfauth tsfauth.go

FROM scratch

COPY --from=builder /tsfauth/tsfauth /tsfauth

ENV TSFAUTH_DATADIR=/data

VOLUME /data

ENTRYPOINT ["/tsfauth"]
