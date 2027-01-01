# GHXD native operator

GHXD is owned by Smoke and executes inside a SHA-pinned Nix-Alpine owner.
The macOS host does not run a recurring GHXD Podman sidecar.

The flake exposes:

- `#ghxd-native`: `bootstrap`, `auth-start`, `auth-finish`,
  `auth-refresh`, and `source-sync <manifest>`.
- `#ghxd-native-qualify`: live credential/source acceptance for an already
  authorized disposable owner.

The runtime requires explicit writable grants at
`/run/nix-xd/mounts/ghxd-secret`, `ghxd-home`, and `ghxd-workspaces`.
nix.xd creates/verifies those grants and owns lifecycle/teardown; Smoke
interprets their GHXD contents.

Credentials are SOPS+age encrypted in the secret grant. Existing credentials
are refreshed in place. Use device authorization only when no refreshable
credential exists. Never place token material in a Nix derivation, source tree,
or log.

Source manifests are schema 1 and use immutable 40-hex revisions. A successful
source sync verifies the worktree revision, creates or reuses an immutable
source generation, and atomically selects the verified generation.

For live acceptance, stage the selected manifest under `/workspaces` and run:

```sh
nix run /workspaces/<smoke-checkout>#ghxd-native-qualify -- /workspaces/<manifest.json>
```

A pass ends with:

```text
SMOKE_GHXD_LIVE_QUALIFICATION=passed execution=nix-alpine source=exact-sha credential=sops-age writer=single
```

The live harness covers GHXD semantics. Cross-principal grant denial and
owner-scoped teardown are separate nix.xd gates.

Retired interfaces such as `project-host-run`, `host-operator.sh`,
`host-actions/*`, and `credential-runtime-adapter` are prohibited from
returning.
