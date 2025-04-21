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
              air # hot reload of the go server
              templ # templating engine
              # tailwindcss # css framework - use this when 4.0 comes to flakes
              # https://search.nixos.org/packages?channel=24.11&show=css-html-js-minify&from=0&size=50&sort=relevance&type=packages&query=minify+css
              pkgs-stable.sqlc # typesafe sql generator
              goose # go database migrations
            ];
            shellHook = ''
              clear
              # email env variables
              # the `.env.gmail` file should include the code on the first line
              # and the sender email on the second. Like so:
              # aa bb cc dd
              # email.sender@gmail.com
              export GMAIL_CODE=$(head -n 1 .env.gmail | tail -n 1)
              export EMAIL_SENDER=$(head -n 2 .env.gmail | tail -n 1)
              export TEMPLATE_MOD_TIME=$(ls -l --time-style=long-iso internal/templates | grep -e "^d" | awk '{ print $6$7,$8 }')
              echo $TEMPLATE_MOD_TIME
              ls -l --time-style=long-iso internal/templates | grep -e "^d"
              VIOLET='\033[0;35m'
              CLEAR='\033[0m'
              # echo -e "💽$VIOLET Go development shell (with Templ) $CLEAR"
            '';
            # env variables
            SECRET_TOKEN = "mcxDEK1RraGkuHVn6STOt-9OnOhRFC3l";
            DEVELOPMENT = true;
            ALLOWED_ORIGINS = [
              "http://localhost:8080"
              "https://localhost:8080"
            ];
            # db
            GOOSE_DRIVER="sqlite3";
            GOOSE_DBSTRING="./db/taurudesign.db";
            GOOSE_MIGRATION_DIR="./db/migrations";
          };
      }
    );
}
