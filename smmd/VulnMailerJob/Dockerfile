FROM 226349544664.dkr.ecr.us-west-2.amazonaws.com/go:12210-01122025-amd
WORKDIR /app
COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o ./main
ENTRYPOINT ["./main"]