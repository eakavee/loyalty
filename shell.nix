# This defines a function taking `pkgs` as parameter, and uses
# `nixpkgs` by default if no argument is passed to it.
{ pkgs ? import (fetchTarball
  "https://github.com/oolio-group/nixpkgs/archive/nixpkgs-unstable.tar.gz") {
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
