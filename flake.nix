{
  # using zsh, enter the shell using: nix develop --command zsh
  description = "Development flake for Go and Templ with hot reloading";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.05";
    utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      utils,
    }:
    utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
          # config.allowUnfree = true; # enable the use of proprietary packages
        };
      in
      {
        devShell =
          with pkgs;
          mkShell {
            buildInputs = [
              go
              sqlite
              air # hot reload of the go server
              templ # templating engine
              tailwindcss_4 # css framework

              # db related
              sqlc # typesafe sql generator
              goose # go database migrations

              # go static checking tools
              go-tools # staticcheck
              govulncheck # vulnerability checking
              gosec # security checker
            ];
            shellHook = ''
              # to make the email sending work locally the `.env.local` file 
              # should include the following variables (no quotes)
              # GMAIL_CODE=aa bb cc dd
              # EMAIL_SENDER=email.sender@gmail.com
              export SECRET_KEY=$(grep "SECRET_KEY" .env.local | cut -d"=" -f2)
              export PROJECT_ID=$(grep "PROJECT_ID" .env.local | cut -d"=" -f2)
              export EMAIL_SENDER=$(grep "EMAIL_SENDER" .env.local | cut -d"=" -f2)
              export EMAIL_RECIEVERS=$(grep "EMAIL_RECIEVERS" .env.local | cut -d"=" -f2)
            '';
            # non-secret env variables for development
            DEVELOPMENT = true;
            SECRET_TOKEN = "mcxDEK1RraGkuHVn6STOt-9OnOhRFC3l";
            ALLOWED_ORIGINS = [
              "http://localhost:8080"
              "https://localhost:8080"
            ];
            # db
            GOOSE_DRIVER = "sqlite3";
            GOOSE_DBSTRING = "./db/taurudesign.db";
            GOOSE_MIGRATION_DIR = "./db/migrations";
          };

        # a quick script for merging the main branch into prod
        # to run it do `nix run #deploy`
        packages.deploy = pkgs.writeShellScriptBin "prod" ''
          set -e # exit on errors
          nix run .#test
          ${pkgs.git}/bin/git switch prod
          ${pkgs.git}/bin/git rebase main
          ${pkgs.git}/bin/git push origin prod
          ${pkgs.git}/bin/git switch main
        '';

        # build the healthcheck program that can be easily used
        # to check the health of the page and send an email if it fails.
        # the credentials are already baked in so that I don't need to include
        # another .env file on the server of the checker
        packages.healthcheck = pkgs.writeShellScriptBin "healthcheck" ''
          set -e # exit on errors

          CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
          go build \
            -ldflags "-w -s
              -X 'github.com/sakuexe/taurudesign/internal/email.EmailSender=$EMAIL_SENDER'
              -X 'github.com/sakuexe/taurudesign/internal/email.PassCode=$GMAIL_CODE'
              -X 'github.com/sakuexe/taurudesign/internal/email.EmailRecievers=$EMAIL_RECIEVERS'" \
            -o ./tmp/healthcheck ./cmd/healthcheck
        '';

        # testings
        packages.test = pkgs.writeShellApplication {
            name = "test";
            runtimeInputs = [ pkgs.go pkgs.go-tools pkgs.gosec ];
            text = ''
              set -e # exit on errors

              export GMAIL_CODE="dummycode"
              export EMAIL_SENDER="dummy@example.com"
              export EMAIL_RECIEVERS="test@example.com"
              export ALLOWED_ORIGINS="http://localhost:8080 http://localhost:8080"
              export PROJECT_ID=30c03b6c-9616-4f3c-873e-423f647d42a7
              export SECRET_KEY=bcfd5bc0-e358-4ef5-b0b7-406294006ccc

              # run security tests
              staticcheck . ./internal/...
              gosec -terse . ./internal/...
              # run my own tests
              readarray -t TEST_DIRS < <(find . -type f -name '*_test.go' -exec dirname {} \; | sort -u)
              go test -v "''${TEST_DIRS[@]}"
            '';
        };
      }
    );
}
