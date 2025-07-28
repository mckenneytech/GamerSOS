FROM golang:1.24-bookworm

WORKDIR /usr/src/app

RUN go install github.com/air-verse/air@v1.62.0

COPY . .
RUN go mod tidy

CMD ["air"]