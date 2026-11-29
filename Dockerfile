FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY main.go ./
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o blobcdn .

FROM alpine:latest
WORKDIR /app

LABEL org.opencontainers.image.source=https://github.com/upsetdev/blobcdn

COPY --from=build /app/blobcdn ./blobcdn

EXPOSE 3000/tcp
CMD [ "./blobcdn" ]
