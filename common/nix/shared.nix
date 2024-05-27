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
    protobuf
    protoc-gen-go
    protoc-gen-go-grpc

    # Language servers
  ];
  nativeBuildInputs = with pkgs; [
    direnv
    # overmind # TODO: maybe use overmind instead of nodemon and write procfile for each stacks (eg: payfac.Procfile)
  ];

  shellHook = "echo setting up shared env";
}


#protobuf
#protoc-gen-go
#protoc-gen-go-grpc
