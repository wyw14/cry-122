FROM golang:1.26.2
ENV GOPROXY=off GOSUMDB=off
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /app/potline ./cmd/potline
EXPOSE 21222
CMD ["/app/potline"]
