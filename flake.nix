{
  description = "Versioned Smoke executable and optional GitHub runtime adapter";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/1d060086d60cb76a40cf37109f979d88a5bd6396";
  outputs = { self, nixpkgs }:
    let
      systems = [ "aarch64-linux" "x86_64-linux" ];
      eachSystem = nixpkgs.lib.genAttrs systems;
    in {
      packages = eachSystem (system:
        let
          pkgs = import nixpkgs { inherit system; };
          smokeSource = ./.;
          builder = pkgs.writeShellApplication {
            name = "smoke-source-build";
            runtimeInputs = with pkgs; [ go_1_26 git coreutils nix ];
            text = ''
              set -Eeuo pipefail
              source=${smokeSource}
              root="''${HOME}/.local/state/smoke/builds/''${source##*/}"
              mkdir -p "$root/go-build" "$root/go-mod"
              export GOCACHE="$root/go-build" GOMODCACHE="$root/go-mod"
              export GOOS=linux CGO_ENABLED=0
              scratch="$(mktemp -d "$root/build.XXXXXXXX")"
              trap 'rm -rf -- "$scratch"' EXIT
              (cd "$source" && go build -mod=readonly -trimpath -buildvcs=false -ldflags=-buildid= -o "$scratch/smoke" ./cmd/smoke)
              binary="$(nix-store --add "$scratch/smoke")"
              nix-store --realise --add-root "$root/smoke-gcroot" "$binary" >/dev/null
              printf 'SMOKE_GHXD_NATIVE_ARTIFACT=%s\n' "$binary"
              printf 'SMOKE_SOURCE_BUILD=passed source=%s\n' "$source"
            '';
          };
        in {
          source-build = builder;
          ghxd-native = pkgs.writeShellApplication {
            name = "smoke-ghxd-native";
            runtimeInputs = with pkgs; [ bash coreutils gnugrep gnused git gnutar python3 sops age nix util-linux go_1_26 go_1_26 ];
            text = ''
              set -Eeuo pipefail
              output="$("${builder}/bin/smoke-source-build")"
              printf '%s\n' "$output"
              binary="$(printf '%s\n' "$output" | sed -n 's/^SMOKE_GHXD_NATIVE_ARTIFACT=//p')"
              [[ "$binary" =~ ^/nix/store/[a-z0-9]{32}-smoke$ && -x "$binary" ]] || exit 1
              export SMOKE_GHXD_BINARY="$binary"
              exec ${pkgs.bash}/bin/bash ${./local/ghxd}/native-operator.sh "$@"
            '';
          };
          ghxd-native-qualify = pkgs.writeShellApplication {
            name = "smoke-ghxd-native-qualify";
            runtimeInputs = with pkgs; [ bash coreutils gnugrep python3 util-linux ];
            text = ''
              set -Eeuo pipefail
              export SMOKE_GHXD_NATIVE_OPERATOR="${self.packages.${system}.ghxd-native}/bin/smoke-ghxd-native"
              exec ${pkgs.bash}/bin/bash ${./local/ghxd}/native-qualify.sh "$@"
            '';
          };
        });
      apps = eachSystem (system: {
        source-build = {
          type = "app";
          program = "${self.packages.${system}.source-build}/bin/smoke-source-build";
        };
        ghxd-native = {
          type = "app";
          program = "${self.packages.${system}.ghxd-native}/bin/smoke-ghxd-native";
        };
        ghxd-native-qualify = {
          type = "app";
          program = "${self.packages.${system}.ghxd-native-qualify}/bin/smoke-ghxd-native-qualify";
        };
        architecture-check = {
          type = "app";
          program = "${nixpkgs.legacyPackages.${system}.writeShellScript "smoke-architecture-check" ''
            exec ${nixpkgs.legacyPackages.${system}.bash}/bin/bash ${./.}/local/ghxd/architecture-check.sh
          ''}";
        };
      });
    };
}
