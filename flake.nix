{
  # using zsh, enter the shell using: nix develop --command zsh
  description = "Development flake for Go and Templ";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, utils }:
    utils.lib.eachDefaultSystem(system:
      let
        pkgs = import nixpkgs { 
          inherit system; 
          # config.allowUnfree = true; # enable the use of proprietary packages
        };
      in
      {
        devShell = with pkgs; mkShell {
          buildInputs = [
            go
            air # hot reload of the go server
            templ # templating engine
            # nodePackages.browser-sync # hot reload of the browser
          ];
          shellHook = ''
            clear
            VIOLET='\033[0;35m'
            CLEAR='\033[0m'
            echo -e "💽$VIOLET Go development shell (with Templ) $CLEAR"
          '';
        };
      });
}
