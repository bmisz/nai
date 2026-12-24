{
  description = "Nai flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
  };

  outputs = { nixpkgs, ... }: {
    packages = builtins.mapAttrs (system: pkgs: {
      default = pkgs.buildGoModule.override { go = pkgs.go_1_27; } {
        pname = "nai";
        version = "0.1.0";

        src = ./.;

        # Leave this dummy hash on your first `nix build` to get the real vendorHash
        vendorHash = "sha256-7K17JaXFsjf163g5PXCb5ng2gYdotnZ2IDKk8KFjNj0=";
      };
    }) nixpkgs.legacyPackages;
    devShells = builtins.mapAttrs (system: pkgs: {
      default = pkgs.mkShell {
        packages = with pkgs; [
          go_1_27
          gopls
          delve
          goreleaser
          cobra-cli
        ];
        # For debugging with VS Code
        hardeningDisable = [ "fortify" ];
      };
    }) nixpkgs.legacyPackages;
  };
}
