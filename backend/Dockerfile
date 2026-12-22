FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY app ./app
RUN CGO_ENABLED=0 go build -o /jongme ./app

FROM alpine:3.21
RUN apk add --no-cache tzdata && mkdir -p /uploads
COPY --from=build /jongme /usr/local/bin/jongme
EXPOSE 8083
ENTRYPOINT ["jongme"]
