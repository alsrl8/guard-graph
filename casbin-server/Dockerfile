FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o casbin-server .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/casbin-server .
COPY --from=builder /app/model.conf .
COPY --from=builder /app/policy.csv .

EXPOSE 8081

CMD ["./casbin-server"]