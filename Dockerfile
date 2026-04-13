FROM golang:1.25.5-alpine AS builder

RUN apk update && apk add --no-cache git

RUN go install github.com/air-verse/air@latest

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

CMD ["air"]

#RUN go build -o main ./cmd/api
#
#
#FROM alpine:3.19
#
#WORKDIR /app
#
#COPY --from=builder /app/main .
#COPY .env .
#
#EXPOSE 8080
#
#CMD ["./main"]