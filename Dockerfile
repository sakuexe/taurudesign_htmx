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
COPY ./assets/static/css/ ./assets/static/css
RUN nix develop -c tailwindcss \
  -i assets/static/css/site.css \
  -o assets/static/css/tailwind.css --minify

# download jq
RUN nix build nixpkgs#pkgsStatic.jq

# Run tests
COPY . .
RUN nix run .#test

# build the project
RUN nix develop -c ./build.sh

# deployment stage
FROM scratch AS deployment

WORKDIR /app

# copy binary owned by non-root UID
COPY --from=builder --chown=10001:10001 /go/src/taurudesign/bin/website .
COPY --from=builder --chown=10001:10001 /go/src/taurudesign/result-bin/bin/jq /jq
COPY --from=builder /etc/ssl/certs/ca-bundle.crt /etc/ssl/certs/ca-certificates.crt

ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt

USER 50007

ENTRYPOINT ["./website", "--port", "8080"]
