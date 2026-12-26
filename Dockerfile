FROM golang:1.20 AS build
WORKDIR /src
COPY . .
RUN go build -o /edge-proxy .

FROM ubuntu:20.04
COPY --from=build /edge-proxy /edge-proxy
EXPOSE 8080
ENTRYPOINT ["/edge-proxy"]
