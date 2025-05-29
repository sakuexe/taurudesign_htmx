{
  # using zsh, enter the shell using: nix develop --command zsh
  description = "Development flake for Go and Templ with hot reloading";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    nixpkgs-stable.url = "github:NixOS/nixpkgs/nixos-24.11";
    utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      nixpkgs-stable,
      utils,
    }:
    utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
          # config.allowUnfree = true; # enable the use of proprietary packages
        };
        pkgs-stable = import nixpkgs-stable {
          inherit system;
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
              # https://search.nixos.org/packages?channel=24.11&show=css-html-js-minify&from=0&size=50&sort=relevance&type=packages&query=minify+css
              pkgs-stable.sqlc # typesafe sql generator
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
              export GMAIL_CODE=$(grep "GMAIL_CODE" .env.local | cut -d"=" -f2)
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
          ${pkgs.git}/bin/git switch prod
          ${pkgs.git}/bin/git rebase main
          ${pkgs.git}/bin/git push origin prod
          ${pkgs.git}/bin/git switch main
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
