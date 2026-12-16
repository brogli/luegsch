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
              hash = "sha256-NjrogpIKWMZ+O9UYm3cfGEGKOaxAY6Zqq/+zrscYsnQ=";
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
            doCheck = true;
            # no --fix, unlike the lint scripts; the generated API client must exist first
            checkPhase = ''
              runHook preCheck
              pnpm --dir frontend generate
              pnpm --dir frontend exec oxlint --ignore-pattern node_modules .
              pnpm --dir frontend exec eslint .
              pnpm --dir frontend exec vitest --run
              runHook postCheck
            '';
            installPhase = "cp -r backend/web/dist $out";
          });
        in
        rec {
          inherit frontend;
          default = luegsch;
          luegsch = pkgs.buildGoModule {
            pname = "luegsch";
            version = pkgs.lib.trim (builtins.readFile ./backend/VERSION);
            # The source copy has no .git for Go to read the commit from (VER-3).
            ldflags = [ "-X main.commit=${self.shortRev or self.dirtyShortRev or "unknown"}" ];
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
              cp -r --no-preserve=mode ${oas} oas
              cp -r ${frontend}/. web/dist/
            '';
            # The module download needs neither the frontend nor generated code, so it runs in parallel.
            # Its name leaves out the version, so a version bump does not invalidate the CI cache.
            overrideModAttrs = _: {
              name = "luegsch-go-modules";
              preBuild = "";
            };
            meta.mainProgram = "luegsch";
          };
          # Generated API code in its own derivation: rebuilt only when the API or Go deps change.
          oas = pkgs.stdenvNoCC.mkDerivation {
            name = "luegsch-oas";
            src = fs.toSource {
              root = ./.;
              fileset = fs.unions [
                ./api/openapi.yaml
                ./backend/go.mod
                ./backend/go.sum
                ./backend/ogen.yml
              ];
            };
            nativeBuildInputs = [ pkgs.go ];
            buildPhase = ''
              export HOME=$TMPDIR GOCACHE=$TMPDIR/go-cache GOFLAGS=-mod=mod GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
              export GOPROXY=file://${luegsch.goModules}
              cd backend
              go tool ogen --package oas --target $out --clean --config ogen.yml ../api/openapi.yaml
            '';
            dontInstall = true;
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
