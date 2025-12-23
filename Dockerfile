# builder stage
FROM golang:latest AS builder

WORKDIR /app

# copy go.mod and go.sum
COPY go.mod go.sum* ./

# download dependencies
RUN go mod download

# copy source code
COPY . .

# update go.mod if needed
RUN go mod tidy

# build application
RUN CGO_ENABLED=0 GOOS=linux go build -o gateway ./cmd/gateway

# runtime stage
FROM alpine:latest

# install necessary tools for healthcheck
RUN apk --no-cache add ca-certificates wget

WORKDIR /root/

# copy binary from builder stage
COPY --from=builder /app/gateway .

# expose port
EXPOSE 8080

# run application
CMD ["./gateway"]

