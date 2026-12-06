FROM 226349544664.dkr.ecr.us-west-2.amazonaws.com/go:12211-01232025-arm
WORKDIR /app
COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY *.go ./
RUN GOARCH=arm64 GOOS=linux go build -o ./main
EXPOSE 8080
ENTRYPOINT ["./main"]