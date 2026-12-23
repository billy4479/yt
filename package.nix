{
  lib,
  buildGoModule,
  frontend,
}:
let
  pname =
    if builtins.pathExists ./go.mod then
      let
        moduleLine = builtins.head (lib.splitString "\n" (builtins.readFile ./go.mod));
        modulePath = lib.removePrefix "module " moduleLine;
      in
      builtins.baseNameOf modulePath
    else
      "app";
in
buildGoModule {
  inherit pname;
  version = "0.1.0";

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.fileFilter (
      file:
      file.hasExt "go"
      || builtins.elem file.name [
        "go.mod"
        "go.sum"
      ]
    ) ./.;
  };
  subPackages = [ "." ];

  # Set to lib.fakeHash when adding Go dependencies.
  vendorHash = null;

  preBuild = ''
    rm -rf web/dist
    mkdir -p web
    cp -r ${frontend} web/dist
  '';

  ldflags = [
    "-s"
    "-w"
  ];

  meta = {
    mainProgram = pname;
  };
}
