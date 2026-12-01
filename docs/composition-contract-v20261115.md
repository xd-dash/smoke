# Smoke composition contract — consolidated

Smoke owns reusable Go workflow behavior and the executable semantics of GHXD:
GitHub device authorization, SOPS+age credential persistence and refresh,
exact-SHA source materialization, and reusable qualification primitives.

nix.xd owns generic Nix-Alpine lifecycle, stores, grants, execution transport,
logging and teardown. Agni owns topology, application source selection,
CoreOS/service policy and acceptance. The macOS host is bootstrap/operator
surface only.

## Canonical GHXD path

Host-operated GHXD adapters are retired. `project-host-run`,
`local/ghxd/host-operator.sh`, `local/ghxd/host-actions/*`, and the
credential runtime adapter must not be restored.

The selected, immutable Smoke flake exports `#ghxd-native`. It runs inside the
authorized Nix-Alpine owner and consumes only the explicit pregranted
`ghxd-secret`, `ghxd-home`, and `ghxd-workspaces` mounts. The operator
requires UID 1000, exact mount ownership, a Nix-store Smoke binary, and a
nonblocking owner lock. It never receives a Podman socket.

`#ghxd-native` supports `bootstrap`, `auth-start`, `auth-finish`,
`auth-refresh`, and `source-sync`. Device authorization is an explicit
operator/browser action and is used only when an existing encrypted credential
cannot refresh.

## Live qualification

`#ghxd-native-qualify <manifest>` is the Smoke-owned live acceptance harness.
It requires an already bootstrapped owner and an existing authorized
SOPS+age credential. It verifies grant ownership, bootstrap, credential shape,
malformed-manifest refusal, wrong-SHA refusal, exact-SHA source synchronization,
repeat idempotence, cooperative single-writer exclusion, refresh, and
credential-output redaction.

The harness intentionally does not create or destroy Podman volumes, prove
cross-principal SELinux isolation, or tear down the owner. Those are generic
nix.xd grant/lifecycle responsibilities and must be qualified around the Smoke
harness. Static checks are not evidence of authenticated live acceptance.

The source manifest is schema 1, nonempty, exact 40-hex revisions only, and
uses date-versioned checkouts. Source generations remain immutable and are
activated only after revision verification.

## Security boundary

The trusted Nix-Alpine owner has writable access to the GHXD secret grant.
That is deliberate authority, not an accidental compatibility behavior.
Exactly one cooperative native GHXD writer is allowed. Tokens, identities and
ephemeral OAuth material must never enter Nix derivations, git, or logs.

No migration/failover compatibility machinery is required for the disposable
macOS qualification environment.
