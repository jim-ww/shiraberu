{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts.url = "github:hercules-ci/flake-parts";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    inputs@{
      self,
      nixpkgs,
      flake-parts,
      flake-utils,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = flake-utils.lib.defaultSystems;
      perSystem = { pkgs, ... }: {
        packages.default = pkgs.buildGoModule {
          pname = "shiraberu";
          version = "1.4.0";
          src = pkgs.lib.cleanSource ./.;
          vendorHash = "sha256-oZdvckxrjsP2N70JAwyqZawN8hqDt5y6MgN2GFkDinQ=";
          meta.mainProgram = "shiraberu";
        };
      };
      flake.homeManagerModules.default = import ./nix/hm-module.nix self;
    };
}
