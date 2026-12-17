{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      nixpkgs,
      treefmt-nix,
      ...
    }:
    let
      forAllSystems = nixpkgs.lib.genAttrs nixpkgs.lib.systems.flakeExposed;
      perSystem =
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          inherit pkgs;
          # Nix supplies the tools only; Task builds the app (TECH-1).
          tools = [
            pkgs.go
            pkgs.nodejs_26
            pkgs.pnpm_12
            pkgs.go-task
            pkgs.git # Go stamps the commit from it (VER-3)
          ];
          treefmt = treefmt-nix.lib.evalModule pkgs ./treefmt.nix;
        };
    in
    {
      apps = forAllSystems (
        system:
        let
          inherit (perSystem system) pkgs tools;
        in
        {
          default = {
            type = "app";
            program = pkgs.lib.getExe (
              pkgs.writeShellApplication {
                name = "luegsch";
                runtimeInputs = tools;
                # exec: the app is the only process left, so signals reach it directly.
                text = ''
                  # The repo root only: the app reads config.toml from the working directory (CFG-1).
                  [ -f Taskfile.yml ] || { echo "luegsch: run 'nix run .' in the repo root" >&2; exit 1; }
                  task build
                  exec ./bin/luegsch "$@"
                '';
              }
            );
            meta.description = "Build what changed and start luegsch (RUN-1)";
          };
        }
      );

      devShells = forAllSystems (
        system:
        let
          inherit (perSystem system) pkgs tools treefmt;
        in
        {
          default = pkgs.mkShellNoCC {
            packages = tools ++ [ treefmt.config.build.wrapper ];
          };
        }
      );

      formatter = forAllSystems (system: (perSystem system).treefmt.config.build.wrapper);
    };
}
