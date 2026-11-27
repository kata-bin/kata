{ nixpkgs, package, vendorHash }:
let
  inherit (nixpkgs) lib;
  name = builtins.baseNameOf package;
  systems = [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ];
in
{
  packages = lib.genAttrs systems (system: {
    default = nixpkgs.legacyPackages.${system}.buildGoModule {
      pname = name;
      version = "0.0.0";
      src = lib.fileset.toSource {
        root = ./.;
        fileset = lib.fileset.unions [ ./go.mod ./go.sum (./. + "/${package}") ];
      };
      subPackages = [ package ];
      inherit vendorHash;
      # A command using only the standard library can build offline in module mode.
      proxyVendor = vendorHash == null;
      meta.mainProgram = name;
    };
  });
}
