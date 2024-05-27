# This defines a function taking `pkgs` as parameter, and uses
# `nixpkgs` by default if no argument is passed to it.
{ pkgs ? import (fetchTarball
  "https://github.com/oolio-group/nixpkgs/archive/e7f38be3775bab9659575f192ece011c033655f0.tar.gz") {
    overlays = [ ];
  }
}:

let
  shared = import ./common/nix/shared.nix { inherit pkgs; };
  shell = pkgs.mkShell {
    buildInputs = shared.buildInputs;
    nativeBuildInputs = shared.nativeBuildInputs;
    shellHook = shared.shellHook;
  };
in shell
