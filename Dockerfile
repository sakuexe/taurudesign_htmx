# build stage
FROM nixos/nix AS builder

WORKDIR /go/src/taurudesign/
ENV NIX_CONFIG='experimental-features = nix-command flakes'

COPY go.mod go.sum ./
COPY flake.nix flake.lock ./

# Download dependencies
RUN nix develop -c go mod download
RUN nix develop -c go mod verify

# build templates
COPY ./internal/templates/ ./internal/templates/
RUN nix develop -c templ generate

# build tailwind
COPY ./static/css/ ./static/css
RUN nix develop -c tailwindcss -i static/css/site.css -o static/css/tailwind.css

COPY . .

# build the project
RUN nix develop -c ./build.sh

# deployment stage
FROM scratch AS deployment

WORKDIR /root/

COPY --from=builder /go/src/taurudesign/bin/website .
COPY --from=builder /go/src/taurudesign/bin/website-arm .

ENTRYPOINT ["./website", "--port", "80"]
