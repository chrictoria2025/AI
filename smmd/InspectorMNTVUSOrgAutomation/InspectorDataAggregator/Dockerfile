FROM 226349544664.dkr.ecr.us-west-2.amazonaws.com/go:12211-01232025-amd
RUN apt-get update && apt-get upgrade -y && apt-get clean
WORKDIR /app
COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -o ./main
EXPOSE 8080
ENTRYPOINT ["./main"]