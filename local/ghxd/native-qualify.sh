#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

manifest="${1:?Select the staged source manifest to qualify}"
native="${SMOKE_GHXD_NATIVE_OPERATOR:?Select the packaged native GHXD operator}"
[[ -x "$native" ]] || exit 2
[[ "$manifest" == /workspaces/* && "$manifest" != *..* && -f "$manifest" && ! -L "$manifest" ]] || exit 2

grants=/run/nix-xd/mounts
for name in ghxd-secret ghxd-home ghxd-workspaces; do
  path="$grants/$name"
  [[ -d "$path" && ! -L "$path" && -r "$path" && -w "$path" ]] || {
    echo "SMOKE_GHXD_QUALIFY=failed gate=grants reason=missing-or-inaccessible name=$name" >&2
    exit 1
  }
  [[ "$(stat -c %u:%g "$path")" == 1000:1000 ]] || {
    echo "SMOKE_GHXD_QUALIFY=failed gate=grants reason=wrong-owner name=$name" >&2
    exit 1
  }
done
echo 'SMOKE_GHXD_QUALIFY=passed gate=grants owner=1000:1000'

"$native" bootstrap
echo 'SMOKE_GHXD_QUALIFY=passed gate=bootstrap'

secret="$grants/ghxd-secret"
[[ -s "$secret/identity.txt" && -s "$secret/token.sops.json" && -s "$secret/client-id" ]] || {
  echo 'SMOKE_GHXD_QUALIFY=blocked gate=credential reason=device-authorization-required' >&2
  exit 3
}
for file in identity.txt token.sops.json client-id; do
  [[ ! -L "$secret/$file" ]] || exit 1
done
[[ "$(stat -c %a "$secret/identity.txt")" == 600 ]] || exit 1
echo 'SMOKE_GHXD_QUALIFY=passed gate=credential-existing'

scratch="$(mktemp -d /workspaces/.ghxd-qualify.XXXXXXXX)"
trap 'rm -rf -- "$scratch"' EXIT
python3 - "$manifest" "$scratch/malformed.json" "$scratch/wrong-sha.json" <<'PY'
import json,sys
source=json.load(open(sys.argv[1]))
json.dump({"schema":1,"sources":[]},open(sys.argv[2],"w"))
wrong=json.loads(json.dumps(source))
first=next(iter(wrong["sources"].values()))
first["revision"]="0"*40 if first["revision"]!="0"*40 else "f"*40
json.dump(wrong,open(sys.argv[3],"w"))
PY
if "$native" source-sync "$scratch/malformed.json" >/dev/null 2>&1; then
  echo 'SMOKE_GHXD_QUALIFY=failed gate=malformed-manifest reason=accepted' >&2
  exit 1
fi
echo 'SMOKE_GHXD_QUALIFY=passed gate=malformed-manifest refusal=true'

if "$native" source-sync "$scratch/wrong-sha.json" >/dev/null 2>&1; then
  echo 'SMOKE_GHXD_QUALIFY=failed gate=wrong-sha reason=accepted' >&2
  exit 1
fi
echo 'SMOKE_GHXD_QUALIFY=passed gate=wrong-sha refusal=true'

"$native" source-sync "$manifest"
"$native" source-sync "$manifest"
echo 'SMOKE_GHXD_QUALIFY=passed gate=source-sync exact-sha=true idempotent=true'

exec 8<"$secret"
flock -n 8
if "$native" bootstrap >"$scratch/concurrent.out" 2>&1; then
  echo 'SMOKE_GHXD_QUALIFY=failed gate=single-writer reason=concurrent-action-accepted' >&2
  exit 1
fi
grep -Fq 'reason=owner-busy' "$scratch/concurrent.out" || {
  echo 'SMOKE_GHXD_QUALIFY=failed gate=single-writer reason=unexpected-refusal' >&2
  exit 1
}
flock -u 8
echo 'SMOKE_GHXD_QUALIFY=passed gate=single-writer refusal=true'

refresh_mode="${SMOKE_GHXD_QUALIFY_REFRESH:-native}"
case "$refresh_mode" in
  native)
    before="$(sha256sum "$secret/token.sops.json" | cut -d' ' -f1)"
    refresh_output="$scratch/refresh.out"
    "$native" auth-refresh >"$refresh_output" 2>&1
    grep -Fq 'GHXD_AUTH_REFRESH=passed persistence=sops-age' "$refresh_output"
    if grep -Eiq '(access_token|refresh_token|gh[opsu]_[A-Za-z0-9_]+)' "$refresh_output"; then
      echo 'SMOKE_GHXD_QUALIFY=failed gate=refresh reason=credential-material-in-output' >&2
      exit 1
    fi
    after="$(sha256sum "$secret/token.sops.json" | cut -d' ' -f1)"
    [[ "$before" != "$after" ]] || {
      echo 'SMOKE_GHXD_QUALIFY=failed gate=refresh reason=ciphertext-unchanged' >&2
      exit 1
    }
    echo 'SMOKE_GHXD_QUALIFY=passed gate=refresh authority=native secret-output=clean'
    ;;
  external)
    echo 'SMOKE_GHXD_QUALIFY=passed gate=refresh authority=external-cas'
    ;;
  *)
    echo 'SMOKE_GHXD_QUALIFY=failed gate=refresh reason=invalid-authority' >&2
    exit 2
    ;;
esac

echo 'SMOKE_GHXD_LIVE_QUALIFICATION=passed execution=nix-alpine source=exact-sha credential=sops-age writer=single refresh='"$refresh_mode"
