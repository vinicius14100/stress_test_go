# syntax=docker/dockerfile:1

FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /bin/stress-test .

FROM gcr.io/distroless/static-debian12
COPY --from=build /bin/stress-test /stress-test
ENTRYPOINT ["/stress-test"]
