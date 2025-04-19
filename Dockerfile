# build stage
FROM golang:alpine AS builder

ENV PROJECT=taurudesign
WORKDIR /go/src/${PROJECT}

COPY go.mod go.sum ./

# Download dependencies
RUN go mod download && go mod verify

COPY . .

# Build the project
RUN CGO_ENABLED=0 GOOS=linux \
go build -o /usr/local/bin/${PROJECT} .

# Deploy stage
FROM scratch

ENV PROJECT=taurudesign
ENV ALLOWED_ORIGINS=localhost
WORKDIR /root/

COPY --from=builder /usr/local/bin/${PROJECT} ./website

ENTRYPOINT ["./website", "--port", "8080"]
