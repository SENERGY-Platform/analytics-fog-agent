FROM golang:1.27-alpine AS builder

ARG VERSION=dev

RUN apk add --no-cache --update gcc g++ musl-dev

COPY . /go/src/app
WORKDIR /go/src/app

ENV GO111MODULE=on

RUN CGO_ENABLED=1 go build -o app


FROM alpine:latest
WORKDIR /root/

COPY --from=builder /go/src/app/app .
COPY --from=builder /go/src/app/migrations migrations

ENTRYPOINT ["./app"]
