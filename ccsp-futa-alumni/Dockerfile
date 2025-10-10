FROM golang:1.23-alpine

WORKDIR /app

# Install tzdata and git for go mod to work in some environments
RUN apk add --no-cache ca-certificates git tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o app ./

EXPOSE 8080

CMD ["/app/app"]

