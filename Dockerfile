FROM golang:latest AS build-stage
WORKDIR /build
COPY ./go.mod ./
COPY ./go.sum ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmds/

FROM alpine:latest AS final-stage
WORKDIR /app
COPY --from=build-stage /build/app ./
EXPOSE 80
CMD ["./app"]
