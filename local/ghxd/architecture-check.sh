#!/usr/bin/env bash
set -Eeuo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
test -s "$root/docs/composition-contract-v20261115.md"
grep -Fq 'Host-operated GHXD adapters are retired' "$root/docs/composition-contract-v20261115.md"
grep -Fq 'exec ${pkgs.bash}/bin/bash ${./local/ghxd}/native-operator.sh' "$root/flake.nix"
! grep -Fq 'credential-runtime-adapter' "$root/flake.nix"
grep -Fq 'native-execution-required' "$root/local/ghxd/operator.sh"
grep -Fq 'flock -n 9' "$root/local/ghxd/native-operator.sh"
grep -Fq 'util-linux' "$root/flake.nix"
test ! -e "$root/local/ghxd/host-operator.sh"
if compgen -G "$root/local/ghxd/host-actions/*.sh" >/dev/null; then
  echo 'SMOKE_ARCHITECTURE_CHECK=failed reason=legacy-host-actions-restored' >&2
  exit 1
fi
grep -Fq 'GIT_TERMINAL_PROMPT=0' "$root/local/ghxd/operator.sh"
grep -Fq 'ghxd-native = pkgs.writeShellApplication' "$root/flake.nix"
grep -Fq 'ghxd-native-qualify = pkgs.writeShellApplication' "$root/flake.nix"
bash -n "$root/local/ghxd/native-qualify.sh"
grep -Fq 'SMOKE_GHXD_LIVE_QUALIFICATION=passed' "$root/local/ghxd/native-qualify.sh"
grep -Fq 'SMOKE_GHXD_NATIVE=passed action=$action execution=nix-alpine' "$root/local/ghxd/native-operator.sh"
grep -Fq 'bootstrap|auth-start|auth-finish|source-sync|auth-refresh' "$root/local/ghxd/native-operator.sh"
grep -Fq 'GHXD_WORKSPACE_SYNC=passed' "$root/local/ghxd/native-operator.sh"
grep -Fq 'SMOKE_GHXD_NATIVE:-0' "$root/local/ghxd/operator.sh"
! grep -Fq 'podman ' "$root/local/ghxd/native-operator.sh"
canonical="$root/docs/CANONICAL-ARCHITECTURE.md"
test -s "$canonical"
grep -Fq 'Explicitly denied new patterns' "$canonical"
grep -Fq 'single writer' "$canonical"
grep -Fq 'wrong SHA' "$canonical"
grep -Fq 'docs/CANONICAL-ARCHITECTURE.md' "$root/AGENTS.md"
grep -Fq 'PROHIBITED new paths' "$root/AGENTS.md"
echo 'SMOKE_ARCHITECTURE_CHECK=passed core=go ghxd=smoke-owner host_adapter=removed native_candidate=available'
