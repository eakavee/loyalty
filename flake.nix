{
  description = "loyalty";

  inputs = {
    nixpkgs.url = "github:oolio-group/nixpkgs/nixpkgs-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      # System types to support.
      supportedSystems = [ "x86_64-linux" "x86_64-darwin" "aarch64-linux" "aarch64-darwin" ];

      # Helper function to generate an attrset '{ x86_64-linux = f "x86_64-linux"; ... }'.
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;

      # Nixpkgs instantiated for supported system types.
      nixpkgsFor = forAllSystems (system: import nixpkgs { inherit system; });

    in
    {
      # Add dependencies that are only needed for development
      devShells = forAllSystems (system:
        let
          pkgs = nixpkgsFor.${system};
        in
        {
          default = pkgs.mkShell {
            buildInputs = with pkgs; [
              # common languages and runtimes
              go_1_22
              bun
              gotools

              # build sdk
              openapi-generator-cli

              # Generic tools
              jq
              gnumake

              # infrastructure tools
              awscli2
              tilt

              #OPA
              open-policy-agent
            ];
            shellHook = "echo setting up loyalty env";
          };
        });
    };
}
