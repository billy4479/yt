{
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            gopls
            gotools
            golangci-lint
            air

            yt-dlp
            ffmpeg

            typescript-language-server
            svelte-language-server
            tailwindcss-language-server

            (pkgs.writeShellScriptBin "prettier" ''
              exec pnpm --dir web exec prettier "$@"
            '')
          ];

          nativeBuildInputs = with pkgs; [
            go
            nodejs_latest
            pnpm_12
          ];
        };

        packages = rec {
          frontend = pkgs.callPackage ./frontend.nix { };
          app = pkgs.callPackage ./package.nix { inherit frontend; };
          default = app;
        };
      }
    );
}
