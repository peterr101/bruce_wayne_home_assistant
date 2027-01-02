FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /welcome-home ./cmd/welcome-home

# Used by `make test`, which mounts the source.
FROM golang:1.27 AS test
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg && rm -rf /var/lib/apt/lists/*

FROM alpine:3.23
RUN apk add --no-cache ca-certificates ffmpeg tzdata
WORKDIR /app
COPY assets ./assets
COPY --from=build /welcome-home /usr/local/bin/welcome-home
ENTRYPOINT ["/usr/local/bin/welcome-home"]
CMD ["create"]
