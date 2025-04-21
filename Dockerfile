# build stage
FROM golang:alpine AS builder

ENV TEMPL_VERSION=v0.3.819
WORKDIR /go/src/taurudesign/

COPY go.mod go.sum ./

RUN apk add --update npm
RUN apk add coreutils

# Download dependencies
RUN go mod download && go mod verify

# build templ
COPY ./internal/templates/ ./internal/templates/
RUN go install github.com/a-h/templ/cmd/templ@${TEMPL_VERSION}

# generate the modified at times for templates
RUN ls -l --time-style=+'%Y-%m-%dT%H:%M:%S%z' ./internal/templates | \
  grep -e "^d" | \
  awk '{ print $6,$7 }' > modtimes.txt

RUN templ generate
RUN find ./internal/templates/**/*_templ.go

# build tailwind
COPY ./static/css/ ./static/css

RUN npm install tailwindcss @tailwindcss/cli
RUN npx @tailwindcss/cli -i static/css/site.css -o static/css/tailwind.css

COPY . .

# Build the project (x86)
RUN TEMPLATE_MOD_TIME=$(cat modtimes.txt) && \
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build \
  -ldflags "-w -s -X 'github.com/sakuexe/taurudesign/internal/files.RawModTimesList=$TEMPLATE_MOD_TIME'" \
  -o ./website .

# build the arm version
RUN TEMPLATE_MOD_TIME=$(cat modtimes.txt) && \
  CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build \
  -ldflags "-w -s -X 'github.com/sakuexe/taurudesign/internal/files.RawModTimesList=${TEMPLATE_MOD_TIME}'" \
  -o ./website-arm .

# Deploy stage
FROM scratch

WORKDIR /root/

COPY --from=builder /go/src/taurudesign/website .
COPY --from=builder /go/src/taurudesign/website-arm .

ENTRYPOINT ["./website", "--port", "80"]
