FROM golang:alpine3.23 AS builder

WORKDIR /usr/app

RUN apk update \
    && apk --no-cache --update add build-base=0.5-r3

COPY . .
RUN make build

FROM alpine:3.23

WORKDIR /usr/app

COPY --from=builder /usr/app/bin/delegato /usr/app/bin/delegato

CMD ["/usr/app/bin/delegato"]
