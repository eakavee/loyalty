{ pkgs }:

{
  # Sets the build inputs, i.e. what will be available in our local environment.
  buildInputs = with pkgs; [
    # common languages and runtimes
    go_1_21
    nodejs_20

    # Generic tools
    jq

    # Build tools
    gnumake
    yarn
  ];
  nativeBuildInputs = with pkgs; [
    direnv
  ];

  shellHook = "echo setting up shared env";
}
