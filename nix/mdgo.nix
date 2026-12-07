# Single source of truth for the md-go-validator build.
#
# Both the root flake and website/flake.nix import this file, so the
# vendored-dependency hash exists exactly once in the repository. The
# upstream flake is not consumed as a package: its committed vendorHash is
# stale, so it cannot build. Each consuming flake passes its own pinned
# input source, which keeps the fixed-output hash identical.
{
  pkgs,
  lib ? pkgs.lib,
  src,
  version ? "dev",
}:
pkgs.buildGo127Module {
  pname = "md-go-validator";
  inherit version src;
  # Go module dependencies fetched through the proxy; the hash covers
  # exactly the go.mod/go.sum of the pinned source.
  vendorHash = "sha256-OMG4a/eZxfPBeuIBucon8DSNkBPFV88J6OWhyLdJRGc=";
  proxyVendor = true;
  GOEXPERIMENT = "jsonv2";
  # Upstream's src fileset omits testdata/, so its integration test cannot
  # pass inside the store by construction.
  doCheck = false;
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];
  meta = {
    description = "Validate code blocks embedded in Markdown and MDX documentation files";
    homepage = "https://github.com/LarsArtmann/md-go-validator";
    license = lib.licenses.mit;
    mainProgram = "md-go-validator";
    platforms = lib.platforms.all;
    maintainers = [
      {
        name = "Lars Artmann";
        email = "git@lars.software";
        github = "LarsArtmann";
        githubId = 23587853;
      }
    ];
  };
}
