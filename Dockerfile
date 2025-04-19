# build stage
FROM golang:alpine AS builder

ENV TEMPL_VERSION=v0.3.819
WORKDIR /go/src/taurudesign/

COPY go.mod go.sum ./

RUN apk add --update npm

# Download dependencies
RUN go mod download && go mod verify

# build templ
COPY ./internal/templates/ ./internal/templates/

RUN go install github.com/a-h/templ/cmd/templ@${TEMPL_VERSION}
RUN templ generate
RUN find ./internal/templates/**/*_templ.go

# build tailwind
COPY ./static/css/ ./static/css

RUN npm install tailwindcss @tailwindcss/cli
RUN npx @tailwindcss/cli -i static/css/site.css -o static/css/tailwind.css

COPY . .

# Build the project
RUN CGO_ENABLED=0 GOOS=linux \
go build -o ./website .

# Deploy stage
FROM scratch

WORKDIR /root/

COPY --from=builder /go/src/taurudesign/website .

ENTRYPOINT ["./website", "--port", "80"]
