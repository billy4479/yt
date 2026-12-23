{
  lib,
  stdenv,
  pnpm_12,
  pnpmConfigHook,
  fetchPnpmDeps,
  nodejs,
}:
let
  packageJson =
    if builtins.pathExists ./web/package.json then
      builtins.fromJSON (builtins.readFile ./web/package.json)
    else
      {
        name = "web";
        version = "0.1.0";
      };
in
stdenv.mkDerivation (finalAttrs: {
  pname = packageJson.name;
  version = packageJson.version or "0.1.0";

  src = lib.fileset.toSource {
    root = ./web;
    fileset = lib.fileset.unions (
      [
        ./web/index.html
        ./web/package.json
        ./web/pnpm-lock.yaml
        ./web/src
        ./web/svelte.config.js
        ./web/tsconfig.json
        ./web/vite.config.ts
      ]
      ++ lib.optional (builtins.pathExists ./web/tsconfig.app.json) ./web/tsconfig.app.json
      ++ lib.optional (builtins.pathExists ./web/tsconfig.node.json) ./web/tsconfig.node.json
      ++ lib.optional (builtins.pathExists ./web/public) ./web/public
      ++ lib.optional (builtins.pathExists ./web/pnpm-workspace.yaml) ./web/pnpm-workspace.yaml
    );
  };

  nativeBuildInputs = [
    nodejs
    pnpm_12
    pnpmConfigHook
  ];

  strictDeps = true;

  pnpmDeps = fetchPnpmDeps {
    inherit (finalAttrs) pname version src;
    pnpm = pnpm_12;
    hash = "sha256-HdPvh4H+1/TCPeI65vYhgtBjJddTPitd6wGWp8yvZGQ=";
    fetcherVersion = 4;
  };

  buildPhase = ''
    runHook preBuild
    pnpm run --if-present check
    pnpm build
    runHook postBuild
  '';

  doCheck = true;
  checkPhase = ''
    runHook preCheck
    pnpm run --if-present test
    runHook postCheck
  '';

  installPhase = ''
    runHook preInstall
    cp -r dist "$out"
    runHook postInstall
  '';
})
