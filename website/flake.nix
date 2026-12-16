{
  description = "gogenfilter website — Astro + Starlight";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };

    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    md-go-validator = {
      url = "github:LarsArtmann/md-go-validator";
      inputs.nixpkgs.follows = "nixpkgs";
      # Only the source is consumed (md-go-validator's own package hash is
      # stale), so its build helpers follow this flake's instead of adding a
      # second flake-parts pin to the lock.
      inputs.flake-parts.follows = "flake-parts";
    };
  };

  outputs =
    inputs@{ self, flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [ inputs.treefmt-nix.flakeModule ];

      perSystem =
        {
          config,
          pkgs,
          ...
        }:
        let
          # Shared with the root flake so the vendored-dependency hash has a
          # single home (../nix/mdgo.nix relative to the website directory).
          mdgo = pkgs.callPackage ../nix/mdgo.nix {
            src = inputs.md-go-validator.outPath or inputs.md-go-validator;
            version = inputs.md-go-validator.shortRev or "dev";
          };

          mkApp = name: runtimeInputs: text: {
            type = "app";
            program = "${
              pkgs.writeShellApplication {
                inherit name runtimeInputs text;
              }
            }/bin/${name}";
          };
        in
        {
          packages.md-go-validator = mdgo;

          apps = {
            dev = mkApp "dev" [ pkgs.nodejs pkgs.pnpm ] "pnpm run dev";
            build = mkApp "build" [ pkgs.nodejs pkgs.pnpm ] "pnpm run build";
            preview = mkApp "preview" [ pkgs.nodejs pkgs.pnpm ] "pnpm run preview";
            deploy =
              mkApp "deploy"
                [
                  pkgs.nodejs
                  pkgs.pnpm
                  pkgs.firebase-tools
                ]
                ''
                  pnpm run build
                  firebase deploy --only hosting
                '';
            validate-docs = mkApp "validate-docs" [
              pkgs.nodejs
              pkgs.pnpm
              mdgo
            ] "md-go-validator -f table src/content/docs/";
          };

          devShells.default = pkgs.mkShellNoCC {
            packages = [
              pkgs.nodejs
              pkgs.pnpm
              pkgs.firebase-tools
              # BuildFlow's tsconfig-check runs `tsc --showConfig` through
              # this shell; astro check (pnpm run typecheck) pins its own
              # TypeScript 6 via package.json.
              pkgs.typescript
              mdgo
            ];
          };

          treefmt = {
            programs = {
              nixfmt.enable = true;
            };
          };

          checks.format = config.treefmt.build.check self;
        };
    };
}
