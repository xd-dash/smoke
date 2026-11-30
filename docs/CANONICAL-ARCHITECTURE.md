# Smoke canonical execution contract (2026-11-16)

Status: normative consolidated CalVer `v20261129` contract. Host-operated GHXD compatibility is retired. Credential-bearing native GHXD was qualified on Huram Blacksmith ARM64 (runs `46355305130` and `46355858855`); subsequent cross-repository static regression passed (run `46504210220`). The checkpoint was resolved by Huram's external refresh-capable action, but the evidence does not establish an actual refresh-token rotation. Read `SMOKE_IDIOMS.md`, `docs/composition-contract-v20261115.md` and this file before changing GHXD.

## Ownership and entrypoint

Smoke owns reusable Go executable composition and business workflows: GitHub device authorization, SOPS+age secrets, bounded refresh and retry, SHA-locked source materialization, and generic process/stream qualification primitives. Agni owns topology, application selection and acceptance. nix.xd owns Nix-Alpine execution transport, stores and provider grants. macOS is a one-time bootstrap and operator surface, not a GHXD runtime.

Go package imports define optional command composition. Keep dependency footprint low; do not add PATH-based plugin discovery, a new service daemon, or a parallel Python/Bash implementation of GitHub auth and source reconciliation. Nix packages expose a pinned binary and required tools; they must not own credential logic.

Canonical target: Agni selects an exact Smoke SHA and invokes a Nix-Alpine `#ghxd-native` or a narrower replacement through nix.xd's generic `run` interface; Smoke operates on pregranted runtime mounts. Never invoke GHXD from a recurring host-side Podman script as a new path.

## Explicitly denied new patterns

- **DENY** new `local/*/host-actions`, host `project-host-run`, `host-operator.sh` callers, macOS Podman sidecars, or ad hoc tar uploads as source authority. Live GHXD qualification has passed for the pinned candidate; production activation remains a separate Agni-owned decision.
- **DENY** credentials or private keys in `/nix/store`, Nix build environment, source archives, command line output and logs.
- **DENY** mutable branch/tag resolution as final execution identity; commit SHA must be verified before and after materialization.
- **DENY** multiple concurrently writable credential controllers or unconditional refresh loops; acquire a single writer, tolerate invalidation races with reread-latest and bounded retry.
- **DENY** a broad Podman socket or privileged container as a solution to mount access, and do not silently assume UID or SELinux labels.
- **DENY** static string matching as a substitute for an observed live grant, credential or source-sync test.

## Native GHXD operator actions

The retired `credential-runtime-adapter` flake package and standalone non-native operator mode have been deleted. The native operator holds a nonblocking Linux `flock` on the trusted secret-grant directory across credential and source operations. If the backing filesystem does not support advisory locking, qualification must fail closed; do not substitute an unlocked execution path. This fence covers cooperative native operators, not arbitrary external writers.

The single native Nix-Alpine entrypoint supports `bootstrap`, `auth-start`, `auth-finish`, `auth-refresh`, and `source-sync`. The initial device authorization requires an explicit operator/browser approval; it must not be automated through a host-side compatibility dispatcher. Each action requires the trusted Linux owner and the declared grants. Static grant-denial tests are not evidence of successful authenticated refresh or source synchronization.

## Native GHXD live acceptance

On a disposable, independently bootstrapped Nix-Alpine owner, inspect/read/write the three declared GHXD volumes; verify UID/GID and SELinux denial from an unauthorized principal. Test the precise declared security model: writable secret grant to the selected trusted owner is a deliberate change from the sidecar isolation boundary.

Confirm: valid SOPS+age state, device authentication availability without logging a token, a successful bounded credential refresh, invalid/stale credential behavior, exact-SHA materialization and revision evidence, wrong SHA and malformed manifest failure, idempotent repeat, clean owner-scoped teardown, and absence of a concurrent host adapter. Each real command must return zero and emit stable evidence; negative cases must return nonzero.

The host operator and host-actions are retired and must not be restored as fallback paths. The passing Huram acceptance used externally coordinated checkpoint refresh; do not misreport it as an observed native refresh-token rotation. `#ghxd-native-qualify` is the Smoke-owned live acceptance harness; grant isolation and owner teardown remain nix.xd-owned. Do not present `SMOKE_ARCHITECTURE_CHECK=passed` as live GHXD approval.

## Consumer interface and evidence

Provide bounded, typed commands and stable markers with source SHA, action, mode and evidence location. Exit nonzero on failure and preserve stderr. The application selects acceptance gates; Smoke provides reusable mechanism. Historical `#architecture-check` is structural; actual end-to-end credential and source evidence must come from a separate live command. CalVer workspace names aid development only; SHA pins establish runtime identity.
