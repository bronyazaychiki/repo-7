# Build stage
FROM golang:1.21-alpine as build
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o server ./src/main

# Production stage
FROM alpine:latest
RUN apk add --no-cache ca-certificates postgresql-client
WORKDIR /app
COPY --from=build /app/server .
COPY --from=build /app/src ./src
ENV SERVER_PORT=8080 \
    DB_HOST=localhost \
    DB_PORT=5432 \
    DB_USER=postgres \
    DB_PASSWORD=postgres \
    DB_NAME=tax_review
EXPOSE 8080
CMD ["./server"]
