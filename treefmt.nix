{
  projectRootFile = "flake.nix";
  programs = {
    gofmt.enable = true;
    nixfmt.enable = true;
    # nixpkgs' oxfmt may drift from the version in frontend/pnpm-lock.yaml; the config is frontend/.oxfmtrc.json.
    oxfmt.enable = true;
  };
  settings.global.excludes = [
    "pnpm-lock.yaml"
    "LICENSE"
    "docs/spec/*" # owned by the user; never reformatted
  ];
}
