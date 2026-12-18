FROM golang:1.26

RUN apt-get update && apt-get install -y ffmpeg

WORKDIR /build
COPY go.* ./

RUN go mod download

COPY . .

RUN go build -o main ./cmd/server
EXPOSE 8080

CMD [ "./main" ]