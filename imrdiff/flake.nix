{
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { nixpkgs, ... }: import ../go-command.nix {
    inherit nixpkgs;
    package = "imrdiff";
    vendorHash = "sha256-VXCsoGNmno0l1w1SJuoaFRAH8W2xVlWrffHM8A4chpo=";
  };
}
