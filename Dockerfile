FROM golang:1.23-alpine

WORKDIR /workspace

COPY go.mod ./
RUN go mod download

COPY . .

CMD ["/usr/local/go/bin/go", "run", "./cmd/api"]
