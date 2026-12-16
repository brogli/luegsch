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
      self,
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
          pnpm = pkgs.pnpm_12;
          treefmt = treefmt-nix.lib.evalModule pkgs ./treefmt.nix;
        };
    in
    {
      packages = forAllSystems (
        system:
        let
          inherit (perSystem system) pkgs pnpm;
          fs = pkgs.lib.fileset;
          frontend = pkgs.stdenvNoCC.mkDerivation (finalAttrs: {
            pname = "luegsch-frontend";
            version = "0";
            src = fs.toSource {
              root = ./.;
              fileset = fs.unions [
                ./api
                ./frontend
              ];
            };
            pnpmRoot = "frontend";
            pnpmDeps = pkgs.fetchPnpmDeps {
              inherit (finalAttrs) pname version src;
              inherit pnpm;
              sourceRoot = "${finalAttrs.src.name}/frontend";
              fetcherVersion = 5;
              hash = "sha256-3LDGuS8ZQ238OgVmCLAwIFlcZXSHz4SHBcZBkgsAb3Q=";
            };
            nativeBuildInputs = [
              pkgs.nodejs
              pkgs.pnpmConfigHook
              pnpm
            ];
            # vite writes to ../backend/web/dist (see vite.config.ts)
            buildPhase = ''
              runHook preBuild
              pnpm --dir frontend build
              runHook postBuild
            '';
            installPhase = "cp -r backend/web/dist $out";
          });
        in
        rec {
          inherit frontend;
          default = luegsch;
          luegsch = pkgs.buildGoModule {
            pname = "luegsch";
            version = "0";
            src = fs.toSource {
              root = ./.;
              fileset = fs.unions [
                ./api
                ./backend
              ];
            };
            modRoot = "backend";
            # Generated ogen code is absent when vendoring, so fetch via the module proxy instead.
            proxyVendor = true;
            vendorHash = "sha256-rJ2PmBHLQIBa1coHFBBtyERHwp6+o2zi3Z+kwikpPxE=";
            preBuild = ''
              go generate ./...
              cp -r ${frontend}/. web/dist/
            '';
            meta.mainProgram = "luegsch";
          };
        }
      );

      apps = forAllSystems (system: {
        default = {
          type = "app";
          program = nixpkgs.lib.getExe self.packages.${system}.default;
        };
      });

      devShells = forAllSystems (
        system:
        let
          inherit (perSystem system) pkgs pnpm treefmt;
        in
        {
          default = pkgs.mkShellNoCC {
            packages = [
              pkgs.go
              pkgs.nodejs_26
              pnpm
              treefmt.config.build.wrapper
            ];
          };
        }
      );

      formatter = forAllSystems (system: (perSystem system).treefmt.config.build.wrapper);
      checks = forAllSystems (system: {
        formatting = (perSystem system).treefmt.config.build.check ./.;
        # catches stale pnpmDeps/vendorHash after lock file changes
        package = self.packages.${system}.default;
      });
    };
}
