FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY go.sum ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/demo-api ./cmd/demo-api && \
    CGO_ENABLED=0 go build -o /out/traffic-replay ./cmd/traffic-replay

FROM alpine:3.22 AS demo-api
COPY --from=build /out/demo-api /usr/local/bin/demo-api
EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/demo-api"]

FROM alpine:3.22 AS traffic-replay
COPY --from=build /out/traffic-replay /usr/local/bin/traffic-replay
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/traffic-replay"]
