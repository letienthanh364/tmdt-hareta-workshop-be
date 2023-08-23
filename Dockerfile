FROM golang:latest

WORKDIR /app

COPY . ./
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o app
EXPOSE 3000

CMD ["/app/app"]
