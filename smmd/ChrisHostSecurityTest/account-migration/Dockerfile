FROM golang:1.23-bookworm
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN GOARCH=arm64 GOOS=linux go build -o ./main
EXPOSE 8080
ENTRYPOINT ["./main"]
