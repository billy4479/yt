{
  lib,
  buildGoModule,
  makeWrapper,
  yt-dlp,
  ffmpeg,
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

  nativeBuildInputs = [ makeWrapper ];

  # Set to lib.fakeHash when adding Go dependencies.
  vendorHash = null;

  preBuild = ''
    rm -rf web/dist
    mkdir -p web
    cp -r ${frontend} web/dist
  '';

  postInstall = ''
    wrapProgram "$out/bin/${pname}" \
      --prefix PATH : "${lib.makeBinPath [ yt-dlp ffmpeg ]}"
  '';

  ldflags = [
    "-s"
    "-w"
  ];

  meta = {
    mainProgram = pname;
  };
}
