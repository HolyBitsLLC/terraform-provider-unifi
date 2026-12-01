# Changelog

Dated entries, newest first. Add yours under today's date in the PR that makes the change. Versions come from git, not this file: every push to `main` releases a patch, and a `next → main` merge commit releases a minor ([`docs/releasing.md`](docs/releasing.md)). Each GitHub Release lists its commits. Sections tagged `[vX.Y.Z]` predate the date-based convention.

## 2026-12-01

### Changed

- **Access resources are write-once on read.** `unifi_access_door_group`, `unifi_access_policy`, `unifi_access_holiday_group`, `unifi_access_door` and `unifi_access_door_guard` now record each configuration field into state once — on import, or on the apply that set it — and never overwrite it from a later read. Only the computed fields refresh. An out-of-band change therefore produces no diff and no write, so a controller (Crossplane/Upjet) cannot rewrite door access without a change to the human-authored spec. The cost is that `terraform plan` no longer reports drift on a managed field.
- **`unifi_access_policy` updates omit an unchanged `configs`.** Update compares the desired `enabled` with the live `is_active` and leaves `configs` off the PUT when they agree. The endpoint replaces a nested object wholesale, so a rename that re-sent `configs` would drop `is_leave_unlock` and the other flags the provider does not model.

### Fixed

- **Access not-found detection requires the response envelope.** A 404 or 400 whose body is not an Access `{code,msg,data}` envelope — an uninstalled app, a changed proxy path, a role that cannot see the app — is returned as an error instead of `access.ErrNotFound`. Previously `Read` removed the resource from state on any 404, and Crossplane/Upjet then re-created it: a write caused by a read failure.

## 2026-11-27

### Added

- **`unifi_network_firewall_policy`**: zone-based firewall policies (v2 `firewall-policies`). Update GETs the live policy, overlays the configured fields and PUTs it back, so ordering (`index`), the schedule and unmodeled fields are never changed. Endpoint match operands are exactly what the config says. Creating one on a site without zones fails at plan time. Predefined policies are refused. Import by `_id` or `name=<name>`. Writes are HIL-unverified.
- **`data.unifi_network_firewall_zone`**: look up a zone by `zone_key` or `name`, so policies reference zones without ids.

### Fixed

- **`unifi_network_wan_sla`** can now create SLAs. The monitor `type` takes the controller's values, `ICMP`, `DNS` and `SPEED_LIMIT`; the v2 API rejected the lowercase `icmp`, `dns` and `speedLimit` the provider used to send. Breaking: configs with the lowercase values now fail validation, so uppercase them. No such config ever applied. The controller also requires `interval` and `time_period` on every monitor.
- **`unifi_network_wan`**: updates no longer fail with `api.err.InvalidPayload`. The controller omits unset `wan_type_v6` and `ipv6_wan_delegation_type`, and the update PUT sent them back as `""`, which fails their enum check. Empty enums are now left out. The `ipv6_type` and `ipv6_delegation_type` descriptions list the values the controller accepts.
- `unifi_network_client_ap_lock` and `unifi_network_mdns` now carry the `HIL-unverified` marker, `unifi_network_threat_management` and `unifi_network_firewall_policy` word it like the rest, and `unifi_protect_liveview` limits it to `slots`.
- `unifi_network_firewall_policy` sends `create_allow_respond = false` on create into the Gateway zone when unset. Omitted, the create failed with `HTTP 400: Firewall policy create respond traffic not allowed` ([#8](https://github.com/dovys/terraform-provider-unifi/issues/8)). Other zone pairs keep the controller's default.
- After the zone-based firewall migration re-keys every object to a UUID, `unifi_network_device`, `unifi_network_dns_record` and `unifi_network_wan_sla` no longer drop out of state and plan a re-create. Read falls back to the MAC, a unique name and type, or the name, and adopts the new id. The name fallbacks run only for a legacy ObjectID.

### Security

- Go toolchain → `go1.26.11` (stdlib `net/http` GO-2026-6859).
- `golang.org/x/net` → v0.63.0 (GO-2026-6866, GO-2026-6860) and `golang.org/x/crypto` → v0.59.0 (GO-2026-5932).

### Testing

- Tier-2 Docker stack: Network Application 10.3.58 → 10.6.109, MongoDB 7.0.34 → 8.0.38, nginx bridge 1.27 → 1.30.8. Run `./test-extended.sh --fresh` once: the harness reuses a stack that is already serving, so a stack left up keeps running the old images and their MongoDB 7.0 data dir.

### Dependencies

- `github.com/oapi-codegen/runtime` → v1.9.1, plus every other minor/patch bump in the module graph.
- Go → 1.27 (`go 1.27.0`, toolchain `go1.27.4`). Builds from source need Go 1.27.
- `oapi-codegen` → v2.9.0 and every remaining indirect module to its latest release. `wire` is not regenerated with it; the blockers are in [TODO.md](TODO.md#wire-regeneration).
- CI: golangci-lint → v2.15.0, govulncheck → v1.10.0.

### Changed

- `unifi_network_firewall_rule` refuses to create a rule on a site that runs the zone-based firewall (a recorded migration, or any zones), pointing to `unifi_network_firewall_policy`. A failed probe only warns. Read and destroy are unchanged.
- Invariants 9 and 10 list the firewall policy GET-merge-PUT as the second raw-JSON passthrough: the generated wire type lacks the polymorphic endpoint fields (`ips`, `network_ids`, `ip_group_id`, `match_mac`, `match_opposite_*`).

## 2026-10-26

### Added
- `CODE_OF_CONDUCT.md` and a pull request template.

### Changed
- Published on the Terraform Registry as [`dovys/unifi`](https://registry.terraform.io/providers/dovys/unifi/latest). `terraform init` now installs it directly; the README's offline install from a GitHub Release still works.

## 2026-10-25

### Security

- Clear every open `govulncheck` advisory: Go toolchain → `go1.26.10` (stdlib
  GO-2026-6218/6090/5972/5026), `google.golang.org/grpc` → v1.84.0 (GO-2026-6061),
  `golang.org/x/text` (GO-2026-5970), `kin-openapi` → v0.152.0 and
  `oapi-codegen` → v2.8.1 (Dependabot alerts); also `terraform-plugin-log`
  v0.11.0, `oapi-codegen/runtime` v1.8.0, `x/time` v0.16.0. Supersedes Dependabot #130–#137,
  which each failed CI on the advisories the others fixed.
- `TF_LOG=debug` wire logging no longer prints a body that fails JSON parsing
  (it bypassed field redaction); it logs the body's length and content type.
- `SECURITY.md`: report vulnerabilities through GitHub private vulnerability
  reporting.

### Changed

- CI: the release job moved to GitHub-hosted runners; nothing runs self-hosted.
  `checks` runs on every PR (no `paths-ignore`) so it can be a required status.
- CI: PR checks run GitHub-hosted; only the main-branch release stays on the
  self-hosted runner (image digest-pinned, no persisted write token).
- Dependabot Go-module minor/patch PRs auto-merge on green CI and cut a patch
  release (7-day cooldown); majors are grouped separately for review.
- Generated wire types no longer carry the API spec's field descriptions; the
  codegen pipeline (`scripts/wire-gen.sh`) strips them first and reads the spec
  root from `UNIFI_SPECS`.
- `examples/provider.tf` moved to `examples/provider/provider.tf`, so the
  registry index page shows it as Example Usage.
- `scripts/check-secrets.sh` reads extra forbidden strings from an optional,
  gitignored `scripts/secret-denylist.local`.
- `make vulncheck` scans with the go.mod toolchain; `make lint` covers the
  `acc`/`hil` build tags, as CI does.
- `CLAUDE.md` invariant 9 now documents the existing GET-overlay-PUT exception
  for replace-style surfaces (`unifi_network_mdns`) and device `port_overrides`.

## 2026-06-22

### Added

- **`unifi_protect_automation`** — manage one webhook header on an existing
  Protect automation's sole `HTTP_REQUEST` action (issue #117), for a rotating
  write-only auth header sourced from a secret manager (rotate via `-replace`).
  Import/update-only by `<id>/<header_name>` (the automation is created in-app);
  `destroy` is state-removal only — the route has no per-id delete (`DELETE`
  wipes all automations). **Writes are HIL-unverified.**

## 2026-06-09

### Added

- **`unifi_network_device` — administratively disable a switch port** via a new
  `port_overrides[*].disabled` boolean (issue #108). A UniFi switch has no direct
  "disable port" field: the controller *derives* `forward = "disabled"` from
  `tagged_vlan_mgmt = "block_all"` with an **empty** native VLAN, and the switch
  firmware maps that to `switch.port.<idx>.status = disabled` (a real admin
  shutdown). Setting `disabled = true` writes exactly that pair — including the
  native VLAN as a literal empty string, which an absent value can't express
  (the controller would otherwise inject the default network and derive
  `forward = "native"`). It reads back from the derived `forward`, and the
  configured intent survives a lagging read-back so a known `disabled` value
  round-trips on apply. Setting `disabled = false` re-enables a disabled port to
  the default trunk (to land it on a specific VLAN instead, omit `disabled` and set
  the VLAN fields). `disabled` is mutually exclusive with `port_profile_id` and the
  inline VLAN fields (rejected at plan time). Mechanism confirmed against the
  controller's port-override normalizer and the USW-Pro-Max firmware. `forward`'s
  documented derived values now include `disabled`.

### Changed

- **Release automation: the version bump is now read from git topology, not the PR
  API.** `auto-release.yml` derived the bump by reading the merged PR's head branch
  via `gh api .../commits/<sha>/pulls`. That endpoint is eventually-consistent — a
  few seconds after a merge it can return `[]`, and the bump silently fell through to
  *patch*. It mis-released the `next → main` merge that shipped #90/#91 + the
  `port_overrides.forward` change as a **patch** (`v0.7.5`) instead of a minor. The
  decision now comes from the commit graph: a `next → main` release is the only merge
  commit whose second parent (`HEAD^2`) is contained in `next` → **minor**; anything
  else (a squash-merged fix, a direct push, or a fix merged as a merge commit whose
  `HEAD^2` isn't in `next`) → **patch**. No PR API, no merge-message parsing, no
  association race. **`next → main` must be merged with a real merge commit** (a
  squash would read as a patch).
- **Every push to `main` now cuts a release** — the release trigger's `paths-ignore`
  and the `release:skip`/`release:major`/`release:minor` labels are gone (simple =
  solid). A docs/CI/dependency merge ships a patch with refreshed artifacts. A major
  bump has no path yet (added when v1.0 nears).
- **Action pinning split by trust.** GitHub's own `actions/*` (checkout, setup-go,
  cache) ride a floating major tag (`@v6`/`@v4`); every 3rd-party action
  (goreleaser, the GPG import, golangci-lint, setup-terraform) stays pinned to a full
  commit SHA — the ones near the release's `contents: write` + signing key never
  float.

## 2026-06-08

### Fixed

- **`unifi_network_device` no longer errors on apply when renaming a port.**
  Setting a `port_overrides` entry's `name` could fail with *"Provider produced
  inconsistent result after apply: .port_overrides["N"].name: was "…", but now
  "…"*, leaving every later plan re-proposing the rename. The controller accepts
  the write into `/rest/device`, but the `/stat/device` list the read maps from can
  lag a refresh and echo the *pre-rename* name — so the known, configured value
  read back as the old one and contradicted the plan. Apply-time state now restores
  the configured verbatim-stored fields (the port `name`, the `port_profile_id`
  binding, and the VLAN *intent* — `native_network_id`, `voice_network_id`,
  `tagged_vlan_mgmt`) from the plan when the read lags, so a known value round-trips;
  once the controller catches up the next plan is clean. These are the fields the
  controller stores verbatim, verified live and against the controller's config
  code. The one field NOT restored is `forward`, which the controller *derives* from
  the intent — see the `port_overrides` change below. (#101)

### Changed

- **`unifi_network_device` — `port_overrides[*].forward` is now read-only
  (Computed).** The controller does not store `forward` as written: it *derives* it
  from the port's VLAN intent (the native network + `tagged_vlan_mgmt` + excluded
  set) and rewrites it on every write — verified live (HIL on a switch port), where
  every value we wrote was recomputed on read-back. A configured `forward` could
  therefore never round-trip cleanly. Practitioners
  now express VLAN intent via `native_network_id`, `tagged_vlan_mgmt`, and
  `excluded_network_ids` and read `forward` back as the controller's computed result.
  **Breaking** for configs that set `forward` inline on a device port — remove it
  (the intent fields already determine it). This applies to `unifi_network_device`
  port overrides only; `unifi_network_port_profile` still stores `forward` verbatim
  (a profile is a template, derivation runs when it's bound to a port). (#101)
- **CI now caches the goinstall-built tool binaries and the release cross-compile.**
  Building `golangci-lint` from source was ~80s of every `checks` run, and
  GoReleaser rebuilt all six `GOOS/GOARCH` targets from scratch each release
  (~290s) — both because `setup-go`'s shared cache key is set native-arch-only and
  "not saved" on a key hit, so those artifacts never persisted. `checks` now caches
  the `golangci-lint`/`govulncheck` binaries (keyed tool-version × `go.mod`
  toolchain; run via `install-mode: none`), and `release` keeps a release-scoped
  cache of the build + module caches that survives release→release. Saves ~1 billed
  min on warm `checks` runs and most of the second-and-later release's compile.
- **CI restructured to cut GitHub Actions minutes (~half per run).** The `test`
  workflow's six parallel jobs — each re-installing Go and recompiling the module
  from scratch, and each billed a full minute — collapse into one `checks` job
  that shares a single `setup-go` and warm build cache across build, vet, gofmt,
  `go mod tidy`, docs, golangci-lint, govulncheck, terraform-fmt and secret-hygiene.
  Added `concurrency` with `cancel-in-progress` so a new push to a PR branch
  cancels the stale in-flight run. **Unit tests now run only on PRs targeting
  `main`** (the release-bound merges); feature PRs into `next` skip them. Dropped
  the redundant full `test` re-run on push-to-`main` — `pull_request` checks
  already validate the merge result, and the release job independently builds and
  tests before tagging. The `auto-release` workflow folds its `gate` job into the
  single `release` job (one runner instead of two; the insurance build's cache is
  reused by GoReleaser's cross-compile).
- **CI now pins Go to the `go.mod` toolchain** (`go-version-file: go.mod`) instead
  of `go-version: stable`. `stable` is a moving target whose version is part of
  `setup-go`'s cache key, so every new Go release silently invalidated the entire
  module + build cache (and the golangci-lint goinstall build) and forced a full
  recompile. Pinning keeps the cache warm until we deliberately raise the floor
  (e.g. for a stdlib CVE), and makes CI build on the same toolchain as the release.

### Documentation

- **`unifi_network_device.mgmt_network_id`** — rewrote the schema description (and
  the `data.unifi_network_device` mirror) plus the `devices-and-ports.md` prose to
  state what the field actually does: it's the device's **management VLAN**. An
  infrastructure device 802.1Q-tags its own control-plane traffic (inform,
  adoption) onto that network's VLAN, so it reaches the controller and gets its IP
  on that subnet **regardless of the upstream switch port's native/untagged VLAN**
  — which is why an AP on a port whose `native_network_id` is `iot` still lands on
  the management subnet. Also clarified that it is distinct from the device's
  `config_network` (dhcp/static IP-addressing mode), which the provider does not
  model. Verified read-only against a live UCG Max. Docs-only; no behavior change.

### Added

- **`unifi_network_mdns`** — the site's mDNS (Bonjour) reflector scope (issue #91),
  a singleton on the v2 global network-config document. `mode` is `all` (reflect
  across every network), `none` (off), or `some` (only the VLANs in `network_ids`).
  The v2 surface is replace-style with required IGMP/multicast fields, so the
  resource GET-merges — it overlays only `mdns_enabled_for[_network_ids]` and PUTs
  the whole document back, leaving the controller's other multicast knobs intact.
  Destroy is state-removal only (the document always exists); a console without the
  surface (older firmware) is rejected with a plan-time diagnostic.
- **`unifi_network_threat_management`** — manages UniFi Threat Management (IDS/IPS),
  the `ips` settings singleton (issue #90): `mode` (`disabled`/`ids` detection /
  `ips`/`ipsInline` prevention), `enabled_categories` (the controller's 59-member
  signature-category Set, validated), `enabled_networks`, and the engine flags
  (`restrict_torrents`, `honeypot_enabled`, `memory_optimized`,
  `content_filtering_blocking_page_enabled`). Rides the dedicated settings verbs
  (`get`/`set/setting/ips`) with a shallow-merge write of the owned fields, so
  unmodeled fields (per-network `honeypot` entries) survive. Like
  `unifi_network_settings` it is a singleton: destroy is state removal only, and
  import seeds the fixed `ips` id. **Enabling IDS/IPS requires a gateway with an
  active CyberSecure subscription** — the resource gates on the console's `IPS`
  capability at plan time and, because the controller silently keeps the engine
  off without an active subscription (it accepts the write but stores `disabled`),
  verifies at apply time that the requested mode actually took and fails with a
  clear diagnostic rather than looping on drift. The `disabled`/inert path works
  everywhere. **The enabled write path is modeled from the reverse-engineered
  controller spec and is NOT verified against live IDS/IPS hardware** — no
  CyberSecure-licensed console was available (see TODO).
- **`unifi_network_network.dhcp_guard_servers`** — the trusted-DHCP-server list
  (up to three, mapped to `dhcpd_ip_1`..`dhcpd_ip_3`) that rogue-DHCP guarding
  needs. Verified live against UniFi Network 10.4.57: enabling
  `dhcp_guard_enabled` with no trusted server is rejected by the controller as
  `api.err.MissingIPAddress` — the missing address is the **trusted DHCP server**,
  not `ip_subnet`. Without this field, `dhcp_guard_enabled = true` was unusable.
  A plan-time `ValidateConfig` now requires at least one server when guard is on,
  turning the opaque apply-time 400 into a clear diagnostic on the attribute. The
  earlier hypothesis (issue #89 / PR #92) that the failure was a sparse-PUT
  dropping `ip_subnet` did not hold: a plain non-subnet update applies fine, and a
  full-document PUT carrying `ip_subnet` still fails when guard is on with no
  trusted server.

## 2026-06-06

### Added

- **`unifi_network_client_ap_lock`** — pin a Wi-Fi client (by MAC) to a specific
  access point so the controller never roams or band-steers it away (the
  per-client *fixed AP* / "Lock to AP" setting). Like
  `unifi_network_dhcp_reservation`, it's a client-record attribute, not a
  standalone object: **find-or-create by MAC**, import by MAC, and a **sparse PUT**
  of just the `fixed_ap_enabled`/`fixed_ap_mac` fields (the legacy `/rest/user`
  PUT shallow-merges server-side), so a lock and a reservation can both manage the
  same client. `terraform destroy` clears the lock (`fixed_ap_enabled = false`)
  rather than deleting the client; `ap_mac` is mutable (re-pin in place). Both MAC
  fields are case-insensitive — normalized to lower-case at plan time.

## 2026-06-05

### Fixed

- **`unifi_network_device` no longer errors on apply when a port binds to a port
  profile.** Setting a `port_overrides` entry's `port_profile_id` could fail with
  *"Provider produced inconsistent result after apply: .port_overrides[N].port_profile_id:
  was "…", but now null"*. The controller accepts the binding into `/rest/device`,
  but the `/stat/device` list the reader maps from can lag a refresh before it
  reflects `portconf_id` — so the configured, known `port_profile_id` read back as
  null and contradicted the plan. Apply-time state now restores a configured
  binding the read document omits, so it round-trips; once the controller catches
  up, the next plan is clean. (The inline VLAN fields the profile governs —
  `forward`, `native_network_id`, `tagged_vlan_mgmt` — correctly read back null.)

- **`unifi_network_traffic_rule` no longer errors on apply when match criteria are
  omitted.** The controller echoes empty arrays (`[]`) for unset optional criteria
  — `domains`, `ip_addresses`, `ip_ranges`, `regions`, `app_ids`,
  `app_category_ids`, `network_ids` — and returns a disabled default
  `bandwidth_limit` on rules that don't speed-limit. The reader mapped those back
  to empty sets / a phantom object, so any rule leaving them unset failed with
  *"Provider produced inconsistent result after apply"* (planned null vs. an empty
  value). Empty/disabled now round-trips to `null`, matching the plan. (Surfaced by
  HIL write-verification W1.)

### Changed

- **Auth no longer hammers the controller's login limiter.** UniFi OS rate-limits
  `/api/auth/login` (a handful per window → HTTP 429); building a fresh session
  per operation tripped it (back-to-back `terraform import`s, and the acceptance
  suite spinning up a provider per test). Two provider-level guards now prevent
  the burst:
  - **Client reuse** — `NewClient` caches the authenticated `Client` by config, so
    identical configs share one login + one capability probe. A normal `apply`
    configures once (a no-op), but repeated configures in one process — imports,
    the test harness, the sweepers — reuse the session instead of re-logging in.
    Disable with `UNIFI_DISABLE_CLIENT_CACHE=1`.
  - **Login throttle** — a per-controller minimum spacing between login POSTs
    (default 1s; the first login to a host never waits), so the logins that *do*
    happen can't burst. Tune with `UNIFI_LOGIN_MIN_INTERVAL` (Go duration; `0`
    disables). Whatever still hits a 429 rides the existing `Retry-After` backoff.

## 2026-06-04

### Added

- **`unifi_console_certificate`** — install a TLS certificate on the **UniFi OS
  console itself** (the unifi-core management UI), replacing the self-signed
  default. Sources: `letsEncrypt` (native ACME with automated DNS-01) and
  `upload` (bring-your-own). The DNS provider is the console's full **generic**
  union — `cloudflare`, `route53`, `godaddy`, `digitalocean`, `porkbun`,
  `duckdns`, `dynu`, `ovh`, plus `manual` — each with its own credential fields.
  This is a new **UniFi OS surface**: unifi-core `/api/userCertificates` (a peer
  of `/api/system`), reached over the existing one cookie+CSRF session via a new
  `c.Console()` substruct client — no `api_key`.
  - **The console owns renewal; Terraform installs the machinery once.** Create
    runs the ACME challenge a single time; a plain `apply` never re-issues, and
    expiry drift never produces a plan diff (the device renews under the same
    `id`).
  - **DNS credentials and the BYO private key are write-only** (Terraform ≥ 1.11
    / OpenTofu ≥ 1.9): never stored in state, never diffed. Set the token once;
    a re-apply stays empty. Rotate by recreating the resource
    (`terraform apply -replace=...`) — there is no imperative re-issue knob.
  - **Activation is handled.** A freshly issued or uploaded certificate is
    installed inactive; the resource activates it (`active`, default `true`) so
    the console actually serves it. Set `active = false` to stage one without
    serving. Destroy removes the certificate (the console reverts to its
    self-signed default) without a permanent CA revocation.

### Security

- **Go toolchain floored at 1.26.4** (`go.mod` `toolchain` directive) so local
  builds, every CI job, and the goreleaser release binary ship the security-
  patched standard library — clearing `GO-2026-5037` (crypto/x509) and
  `GO-2026-5039` (net/textproto). `govulncheck` is clean. (Policy: we fix every
  advisory we find, stdlib included — see `CLAUDE.md`.)
- **Broadened wire-debug redaction** so the console-certificate secrets never
  reach the `TF_LOG` debug stream: the camelCase DNS-provider credentials
  (`apiKey`, `applicationKey`, `consumerKey`, `accessKeyId`) are masked by field
  name, and a PEM **private key** (the BYO-upload `key`) is now masked by value
  regardless of its field name. Public certificates stay visible.

## 2026-06-03

### Added

- **`unifi_network_settings`** — manage site-wide UniFi Network settings as one
  resource with an **optional nested block per `setting/<key>`**, declared à la
  carte. A block you omit is left unmanaged (Terraform never reads or writes that
  section), and writes shallow-merge the fields you set over the controller's
  stored section so unmodeled fields are preserved. Ships the `ntp`, `country`,
  and `locale` sections; more keys grow the same resource over time.
- **`radius_profile_id` on `unifi_network_wlan`** — bind a WPA-Enterprise SSID to
  a `unifi_network_radius_profile` directly.
- **Friendlier resource imports.** `unifi_network_network`, `unifi_network_wan`,
  and `unifi_network_wan_sla` now accept a `name=<name>` import key (e.g.
  `terraform import unifi_network_wan.primary name=WAN1`) and resolve it to the
  controller id — no more hunting for the 24-character `_id`. The raw `_id` still
  works and remains the state `id`.
- **Wire-level HTTP debug logging.** Every request/response — method, URL, exact
  JSON body — is logged through `tflog` at DEBUG (message `wire HTTP`) with
  secret-bearing fields masked. The tool for reverse-engineering which fields a
  surface accepts on PUT/POST vs only returns on GET. Capture with
  `TF_LOG_PROVIDER=debug tofu apply 2>&1 | grep 'wire HTTP'`. See
  [`docs/development.md`](docs/development.md).

### Changed

- **Network writes are now sparse PUTs; GET-merge-PUT is gone.** The legacy
  `/rest` PUT shallow-merges server-side — verified against a live controller, a
  `{_id, field}` body returns 200 and preserves every omitted field — so
  `networkconf` updates now send only the provider-owned fields instead of
  fetching the controller's full document, stripping a denylist of
  controller-managed fields, and PUTting the whole thing back. This removes a
  class of `InvalidPayload` / `InvalidValue` failures where the controller
  rejected fields it returns on GET but won't accept on PUT (`attr_no_delete`,
  `site_id`, `routing_table_id`, …). The device `port_overrides` array — which
  the controller replaces wholesale rather than merging — keeps its targeted
  per-port merge; the `unifi_network_settings` sections already wrote sparsely.
- **UniFi Protect resources now capability-gate at plan time.** The provider
  probes the console for Protect on configure; a Protect resource used on a
  console without Protect (and per-camera, a field the camera's hardware doesn't
  support — HDR, microphone, status light, smart detections, LCD screen) now
  surfaces a clear plan-time diagnostic instead of a raw API error on apply.
- **Releases now follow a two-branch model.** `main` holds only released code;
  features are staged on a `next` branch that never releases. CI only tags and
  builds the release — it never merges or pushes a branch. The bump is derived
  from how a commit reached `main`: a fix PR merged straight in → **patch**; a
  `next → main` PR merged in → **minor** (or **major** with the `release:major`
  label), with the lower parts reset to zero so features land on `vX.Y.0`. A
  feature ships by merging a `next → main` PR (its CI tests the merged result
  first), stopping multi-PR features from emitting a release per PR. See
  [`docs/releasing.md`](docs/releasing.md).
- **Release skipping is now a PR label, not a commit string.** Add the
  `release:skip` label to a PR to land its change on `main` without cutting a
  release — replacing the old `[skip release]` merge-commit marker. Skip now lives
  on the same axis as the bump (`release:major`/`release:minor`): both are PR
  labels read off the merged PR, so there are no magic commit messages to remember.
- **Slimmed the release build matrix** to the platforms real Terraform users run —
  linux, macOS, and Windows on `amd64` (x86-64) and `arm64`. Dropped `freebsd`,
  `386`, and 32-bit `arm`, taking the matrix from 13 archives to 6 (the repo isn't
  on the Terraform Registry, so there's no platform-coverage requirement).

### Fixed

- **Login now backs off on a rate-limit (HTTP 429).** The classic session's login
  request previously had no retry, so back-to-back `terraform import` runs — each a
  fresh provider process that logs in — tripped the controller's per-window login
  limit and failed with `classic login failed: HTTP 429`. Login now honors
  `Retry-After` (falling back to exponential backoff) and retries up to
  `max_retries`, matching the normal request path.
- **`unifi_network_wan` no longer churns after import.** The Optional+Computed
  uplink knobs (load balancing, failover, smart-queue, IGMP proxy, IPv6, PPPoE
  username, …) now use `UseStateForUnknown`, so a partially-configured imported
  WAN reaches a clean second plan instead of ~10 fields flipping to `known after
  apply` on every plan. These are user-set knobs the controller doesn't mutate on
  its own, and `Read` still reconciles drift.
- **`unifi_network_wan` update no longer blanks a stored PPPoE password.**
  `pppoe_password` is write-only; an update that left it unset previously sent an
  empty `x_wan_password`, which the controller would store and could drop a live
  PPPoE uplink. The field is now omitted when unset (set it to `""` to clear it)
  and is never read back into state.
- **`unifi_network_wan` apply no longer fails with `api.err.InvalidValue`, and a
  PPPoE WAN no longer returns an "inconsistent result after apply".** A non-static
  WAN sent empty `wan_ip` / `wan_netmask` / `wan_gateway` / `igmp_proxy_for`,
  which the controller validates and rejects — these are now omitted when unset
  (and read back as null, not `""`). `pppoe_username` is now `Computed` so an
  imported PPPoE WAN round-trips its login, and `pppoe_password` is no longer
  adopted from the controller's echo (keeping the secret out of state).
- **`unifi_network_device` import now captures live port overrides.** Importing a
  switch (or `terraform plan -generate-config-out`) previously produced
  `port_overrides = {}`, dropping every per-port VLAN/profile/PoE assignment and
  risking a wipe on the next apply. Import now reads the device's full
  `port_overrides` from the controller so generated config mirrors the switch.
  Every captured port becomes Terraform-managed — keep the ones you want in
  config (dropping a port reverts it, as does `destroy`).
- **`unifi_protect_nvr_settings` now reads on real Protect firmware.** Decoding
  the NVR singleton failed against a live Protect 7.1.69 console because the
  vendor's own OpenAPI mistypes fields under `systemInfo` (it declares
  `storage.devices[].healthy` a boolean and `ustorage.disks[].size` a string,
  but firmware returns a string and a number respectively). `systemInfo` is
  device telemetry no resource models, so it's now decoded as an opaque value —
  fixing the read/import of the NVR settings resource and making it robust to
  further firmware drift in that block. Caught by the new live read smoke test.

### Security

- **CI supply-chain hardening.** Every GitHub Action is pinned to a full commit
  SHA — a mutable `@vN` tag can be re-pointed at malicious code, and the release
  job runs with `contents: write` and (once configured) the GPG signing key in
  memory. The acceptance Mongo + controller service-container images are pinned
  by digest. Dependabot bumps both. The release build now runs with
  `GOFLAGS=-mod=readonly` and no longer runs `go mod tidy`, so a tampered or
  stale module graph fails the build instead of being rewritten mid-release.
- **New PR gates** (`make check` runs the full set locally): `go mod tidy`
  cleanliness, **govulncheck** (dependencies **and** the build toolchain's
  standard library), and **terraform fmt** on `examples/` — alongside the
  existing build/vet, gofmt, docs-freshness, golangci-lint and unit checks.
- The govulncheck gate scans under the security-patched Go standard library
  (1.26.4), pinned via `GOTOOLCHAIN` in the job until setup-go's `stable`
  manifest reaches it — it flagged two stdlib advisories (GO-2026-5037
  `crypto/x509`, GO-2026-5039 `net/textproto`) fixed there. The build/release
  toolchain stays on `stable` and picks up the fix automatically.

## 2026-06-02

### Added

- **UniFi Access app — substruct client foundation + read-only data source
  (`c.Access()…`).** The console `unifi.Client` gained an `Access()` accessor
  exposing the Access application over the **same cookie session** as Network and
  Protect (the private web-UI API at `/proxy/access/api/...`, no `api_key`,
  console-global). Responses are unwrapped from Access's `{code,msg,data}`
  envelope inside the client. Object types are generated `wire` structs
  (`internal/unifi/access/wire`, oapi-codegen types-only) projected from the
  maintainer's Access 4.2.27 API spec by a projection shared with Protect
  (closure-trim/hoist/widen). Ships `data.unifi_access_door_group`
  (look up a door group by `id` or `name`) and the managed
  `unifi_access_door_group` resource (create/update/delete a named set of doors;
  membership read back from the dedicated `/door_ids` endpoint). Its CRUD paths +
  `{code,msg,data}` envelope contract are **HIL-unverified** (no live Access
  console) — see `TODO.md`. The remaining Access objects follow in P7c.
- **UniFi Access — policies, holidays, doors & door guards (P7c).** An RE capture
  added the missing write DTOs to the spec (`access_policy_bo_*`, `holiday_bo_*`,
  `location_bo_UpdateDoorParams`, `door_guard_bo_UpdateDoorGuard`) and the `wire`
  regen picked them up, completing the Access app:
  - `unifi_access_policy` — a named grant of `resources` (typed door / door-group
    references) gated on an optional `schedule_id`, with `enabled`; the controller
    manages the subject/rule graph, surfaced as computed counts. The write and
    read shapes diverge, so `Read` reconciles the read view and **preserves**
    write-only fields (`schedule_id`, `resources`) from the prior model.
  - `unifi_access_holiday_group` — a named set of holidays (`holiday_ids`, existing
    holiday `unique_id`s) used to scope unlock schedules; reads back member and
    default-group state.
  - `unifi_access_door` — configures an existing **discovered** door (name, floor
    association, type) — update/import-only, keyed by `door_id`; destroy is a
    no-op state removal (never-forget), exposing live `is_open`/`dps_connected`.
  - `unifi_access_door_guard` — the per-door guard `user_ids` set, update/import-only
    keyed by `door_id` (set `user_ids = []` to clear; destroy is a no-op). Users are
    opaque references — the provider models **infrastructure, not Access users**.
  - Each ships a read-only data source. All four write surfaces are
    **HIL-unverified** (no live Access console; X-API-KEY is Network-only) —
    tracked in `TODO.md`.
- **UniFi Protect app — first resources on a new substruct client
  (`c.Protect()…`).** The console `unifi.Client` gained a `Protect()` accessor
  exposing the Protect application over the **same cookie session** as Network
  (the private REST API at `/proxy/protect/api/...`, no `api_key`). Its object
  types are generated `wire` structs (`internal/unifi/protect/wire`,
  oapi-codegen types-only) projected from the spec Protect itself ships
  (v7.1.69); a deterministic 3.1→3.0 + closure-trim + enum/object-hoist
  projection feeds codegen. New: `unifi_protect_camera` (configure-existing, doorbells
  included; owned-field PATCH merge) + `data.unifi_protect_camera`, and
  `unifi_protect_nvr_settings` (the NVR singleton, import/update-only).
  **Config writes are HIL-unverified** (the recon console is read-only) — see
  `TODO.md`.
- **UniFi Protect — remaining device + live-view resources (P5b).**
  `unifi_protect_light`, `unifi_protect_sensor`, `unifi_protect_chime`, and
  `unifi_protect_viewer` are configure-existing resources keyed by MAC (full
  settings surface; `forget_on_destroy` unadopts), and `unifi_protect_liveview`
  is a full-CRUD multi-camera grid (its `slots` modeled as a nested block from
  the well-known shape). All over the existing `c.Protect()` groups; **all
  HIL-unverified** — see `TODO.md`. Chime per-doorbell `ringSettings` are
  deferred (they reference unmodeled ringtone objects).

### Changed

- **Network client rebuilt on a substruct + codegen design (no resource-surface
  change).** The flat `internal/unifi` method-per-operation client is replaced by
  a substruct `network.Client` (`c.Network().WAN().SLAs()…`) whose object types
  are generated `wire` structs (`internal/unifi/network/wire`, oapi-codegen
  types-only) regenerated from the maintainer's version-pinned API spec. `internal/unifi` is now just the console session
  (transport, capabilities, site management, and the `Network()` accessor).
  Generic collections (`LegacyCollection`, `V2Collection`) carry the per-surface
  CRUD contract; custom collections handle id-in-body GET-merge-PUT and
  List-filter Read. Every resource and data source moved over; the legacy flat
  client and its types were removed. Schemas, resource names, and behavior are
  unchanged. Updated invariant 1 + the resource recipe in `CLAUDE.md`,
  `docs/architecture.md`, and `docs/development.md` accordingly.
- The `device` object spec gained the read-only stat/identity fields
  (`mac`/`model`/`type`/`version`/`ip`/`state`/`adopted`) so `wire.Device`
  surfaces them; the device config write merges `port_overrides` per-port (the
  ported replace-semantics merge) instead of a whole-array PUT.

## [0.1.0] - 2026-06-02

First tagged release: the complete network app (Phases 0–4), plus the Protect
**design** and the reverse-engineering workstream. Ships as private GoReleaser
artifacts — not published to the Terraform Registry.

### Added

- **Project, docs & tooling.**
  - Protect app **design** (`docs/apps/protect.md`): the `unifi_protect_*`
    resources target the private REST API (`/proxy/protect/api/...`) over the
    same cookie session as Network — one session, no `api_key`.
  - **Reverse-engineering workstream** (`docs/reverse-engineering.md`): a
    clean-room method for modeling the private UniFi APIs from the observed
    contract, plus `scripts/redact-capture.py` to strip secrets/MAC/IP/PII from
    captures while preserving field names, enums, and structure.
  - **Dependabot** weekly updates for Go modules and GitHub Actions
    (`.github/dependabot.yml`).

- **Phase 4 — long tail & release prep.** No new resources; the remaining P4
  candidates are deferred against the live-network bar (invariant 7):
  - `vpn_server`/`vpn_client` **deferred** — the live console has no configured
    VPN (no `networkconf` VPN `purpose`; the `openvpn`/`ipsec`/`teleport`/
    `magic_site_to_site_vpn` settings are near-empty global toggles), so the
    per-VPN field surface isn't discoverable and there's no gateway hardware to
    create one. Build on a HIL rig with a real VPN configured (see `TODO.md`).
  - `bgp` **deferred** — no REST/v2 surface or `usg` field exposes BGP here; it's
    an FRR-config feature on specific gateways. Build on BGP-capable hardware.
  - `device_port` **not built** — switch ports are managed inline via
    `unifi_network_device.port_overrides`; a standalone per-port resource would
    race the device write.
  - The Terraform Registry publish + public flip remain **out of scope** (the repo
    stays private); the `0.1.0` network release is a private git tag + GoReleaser
    artifacts only.

- **Phase 3 — Parity & long tail.** Filling out the remaining configurable
  object types:
  - `unifi_network_user_group` — a bandwidth/QoS group (`usergroup`, legacy
    `/rest`) that caps the up/down rate (kbps) of the clients assigned to it.
    Rate caps are `Optional+Computed` (omit, or set `0`, for unlimited).
    GET-merge-PUT preserves controller-managed fields. The controller's
    protected default group (`attr_no_delete`) is destroy-as-state-removal,
    never a real delete. Imports by `_id`.
  - `unifi_network_radius_profile` — a RADIUS profile (`radiusprofile`, legacy
    `/rest`) for WPA-Enterprise/802.1X: ordered `auth_servers`/`acct_servers`
    lists (`{ip, port, x_secret}`, full-replace so removing a server drops it;
    `x_secret` is `Sensitive`), the gateway built-in toggles
    (`use_usg_auth_server`/`use_usg_acct_server`), accounting interim updates,
    and RADIUS-assigned-VLAN behavior. GET-merge-PUT preserves controller-managed
    fields; the protected default profile is destroy-as-state-removal. Imports
    by `_id`.
  - `unifi_network_radius_account` — a RADIUS user (`account`, legacy `/rest`)
    served by the gateway's built-in server: username + write-only `password`
    (`x_password`) and the dynamic-VLAN tunnel attributes (`tunnel_type`,
    `tunnel_medium_type`, `vlan`). Modeled from documented behavior — the field
    set is **HIL-unverified** (no live RADIUS users to confirm against; see
    `TODO.md`). Imports by `_id`.
  - `unifi_network_static_route` — a gateway static route (`routing`, legacy
    `/rest`): a destination `network` reached via a `next_hop` gateway
    (`nexthop-route`), out an `interface` (`interface-route`), or dropped
    (`blackhole`), with an administrative `distance`. GET-merge-PUT preserves
    controller-managed fields. Field set **HIL-unverified** (no live routes; see
    `TODO.md`). Imports by `_id`.
  - `unifi_network_port_forward` — a destination-NAT rule (`portforward`, legacy
    `/rest`): forward a WAN `destination_port` to an internal `forward_ip`/
    `forward_port`, scoped by `interface` (`wan`/`wan2`/`both`), `protocol`, and
    a `source` filter. GET-merge-PUT preserves controller-managed fields. Field
    set **HIL-unverified** (no live rules; see `TODO.md`). Imports by `_id`.
  - `unifi_network_dynamic_dns` — a dynamic-DNS updater (`dynamicdns`, legacy
    `/rest`): publish a WAN `interface`'s IP to a DDNS `service` for a
    `hostname`, with `login` + write-only `password` (`x_password`, preserved
    from config on read) and an optional custom `server`. Field set
    **HIL-unverified** (no live configs; see `TODO.md`). Imports by `_id`.
  - `unifi_network_wlan_group` — a WLAN group (`wlangroup`, legacy `/rest`), the
    older SSID-grouping unit that predates AP groups. Only `name` is configurable
    (confirmed live); the controller's protected default group
    (`attr_no_delete`) is destroy-as-state-removal. Imports by `_id`.
  - `unifi_network_traffic_rule` — a traffic-management rule (v2 `trafficrules`):
    `BLOCK`/`ALLOW`/`SPEED_LIMIT` traffic matched by destination (`INTERNET`,
    `DOMAIN`, `IP`, `REGION`, `APP`, `APP_CATEGORY`) for a set of `target_devices`
    (all clients / a client MAC / a network), with a nested `bandwidth_limit` for
    speed limits. v2 write contract (`_id` in URL + body). Field set
    **HIL-unverified** (no live rules; see `TODO.md`). Imports by `_id`.
  - `unifi_network_traffic_route` — a policy route (v2 `trafficroutes`): send
    traffic matched by destination (`DOMAIN`/`IP`/`REGION`/`INTERNET`) out a
    specific interface/VPN (`network_id`) for a set of `target_devices`, with an
    optional `kill_switch_enabled`. Field set **HIL-unverified** (no live routes;
    see `TODO.md`). Imports by `_id`.
  - The zone-based firewall resources (`firewall_zone`/`firewall_policy`) are
    **deferred**: the test controller runs the classic firewall, so the v2 zone
    endpoints are empty and the classic-vs-zone capability gate can't be verified
    (see `TODO.md`).

- **Phase 2 — Wi-Fi.** SSIDs and the AP groups they broadcast on:
  - `unifi_network_wlan` — a Wi-Fi network/SSID (`wlanconf`, legacy `/rest`),
    modeling the configurable surface: security suite (`open`/`wpapsk`/`wpaeap`)
    with WPA3 + Protected-Management-Frames refinement, the network/VLAN it
    bridges onto, AP groups and bands, MAC filtering, minimum data rates
    (2.4/5 GHz), DTIM, fast roaming, multicast/broadcast handling, and guest
    policies. Updates are GET-merge-PUT so controller-managed fields (inter-AP
    key, per-client PSKs, schedules) are preserved. The `passphrase` is
    `Sensitive` and write-preserved when the controller echoes it empty. Imports
    by `_id`.
  - `unifi_network_ap_group` — the named set of APs a WLAN broadcasts on (v2
    `/apgroups`), honoring the v2 write contract (`_id` in URL and body) and
    sending an explicit empty `device_macs` array so clearing members empties the
    group. The controller's protected default group (`attr_no_delete`) is
    destroy-as-state-removal, never a real delete. Imports by `_id`.
  - `unifi_network_firewall_group` — a reusable address/port group
    (`firewallgroup`, legacy `/rest`): `address-group`, `port-group`, or
    `ipv6-address-group`. Sends an explicit empty `group_members` array so a
    group can be emptied; `type` is immutable. Imports by `_id`.
  - `unifi_network_firewall_rule` — a classic firewall rule (`firewallrule`,
    legacy `/rest`): ruleset/chain, evaluation index, action, protocol,
    source/destination addresses, ports, networks and firewall groups, and
    connection-state matching. The provider rejects a `rule_index` already used
    within the same ruleset (uniqueness guard). GET-merge-PUT preserves
    controller-managed fields. Imports by `_id`.
  - `unifi_network_dhcp_reservation` — a DHCP fixed-IP reservation (legacy
    `/rest/user`), the one client-level object the provider manages. Find-or-create
    by MAC (attaches to a client the controller already tracks); `terraform
    destroy` clears the reservation rather than deleting the client record. Models
    the address, network, alias, and an optional local-DNS companion record.
    Imports by MAC (or `_id`).
  - `unifi_network_port_profile` — a reusable switch-port profile (`portconf`,
    legacy `/rest`): VLAN behavior (`forward`, native/voice network, tagged-VLAN
    management with per-network exclusions), PoE mode, link (autoneg/speed/duplex),
    port security and 802.1X, egress rate limiting, STP (port mode, BPDU guard,
    edge state), LLDP-MED, and multicast routing. GET-merge-PUT preserves
    controller-managed fields. Imports by `_id`. (Enum values for `forward`/
    `poe_mode`/`dot1x_ctrl` are modeled from documented behavior pending
    hardware verification — see `TODO.md`.)
  - `unifi_network_device` — the single per-device resource (AP/switch/gateway),
    keyed by MAC: it adopts the device if it's pending, manages its config (name,
    LED override + color/brightness, management network, and per-port
    `port_overrides` as a map keyed by port number), and exposes read-only
    telemetry (model, type, version, ip, state, adopted). `port_overrides` does a
    per-port GET-merge: Terraform manages only the declared ports — each is merged
    onto the controller's existing override (unmodeled keys preserved), undeclared
    ports are left untouched, and dropping a port reverts it. `terraform destroy`
    reverts the managed port overrides by default; `forget_on_destroy = true`
    unadopts the device instead. The read shape is recon-confirmed; **adoption,
    forget, and the config write are HIL-unverified** (see `TODO.md`). Imports by
    MAC (or `_id`). A read-only `data.unifi_network_device` (look up by `mac` or
    `id`) exposes the full device including every `port_overrides` entry.
  - Examples (all under `examples/network/`): a smart-home scenario (`wifi.tf`)
    with a WPA3-only home SSID, a WPA2/WPA3 guest SSID, and a 2.4 GHz IoT SSID
    bound to the networks in `guest.tf`; `firewall.tf` blocking the IoT VLAN from
    the trusted LAN via a firewall group + rule; `reservation.tf` pinning a NAS;
    `port-profile.tf` with an IoT-access and an AP-trunk port profile; `device.tf`
    managing a switch's name/LED/ports (one port bound to a profile); and the
    per-ISP WAN configs. Passphrases/secrets via `Sensitive` variables.

## [0.0.1]

First development release: the provider base and the core of the network app.

### Added

- **Phase 1 — core networking.** First resources and data sources, modeling the
  **full configurable field surface** of each object type (confirmed against a
  live controller, not just commonly-used fields):
  - `unifi_network_network` — LAN/VLAN/guest networks (`networkconf`, legacy
    `/rest`): `purpose` (immutable), VLAN, subnet, NAT/internet-access, IGMP
    snooping, mDNS, UPnP, DHCP-guard; the full DHCP server (pool, lease time,
    DNS, gateway, NTP, WINS, TFTP/PXE boot, option-43/WPAD, conflict checking,
    relay); and IPv6/DHCPv6 (RA, prefix delegation, pools). Updates are
    GET-merge-PUT so controller-managed fields are preserved. Imports by `_id`.
  - `unifi_network_wan` — WAN uplinks (`networkconf`, `purpose=wan`): DHCP/PPPoE
    (write-only `pppoe_password`)/static, WAN/WAN2 group, IPv4 + IPv6 DNS,
    dual-WAN load-balance role + weight + failover priority, smart-queue QoS,
    advertised ISP bandwidth, MAC clone, VLAN tag, and IPv6 delegation.
  - `unifi_network_dns_record` — local DNS records via the v2 `/static-dns`
    surface (A/AAAA/CNAME/MX/TXT/SRV/NS).
  - Data sources: `unifi_network_network` (look up by `id` or `name`),
    `unifi_network_networks` (list), `unifi_network_site` (slug → site), and
    `unifi_network_application_info` (probed controller version).
  - The `Client` gained typed networkconf, static-DNS, and site methods, with
    legacy-envelope and v2-bare-JSON helpers and a shared `ErrNotFound` mapped to
    remove-from-state on Read.
  - Unit tests (client CRUD over `httptest` incl. the GET-merge-PUT and v2
    write-contract assertions, model wire shapes, schema validation, conversion
    round-trips) and Tier-2 acceptance tests (create → update → import → destroy
    with a second empty plan, `CheckDestroy`, and `tfacc-` sweepers).
    Hand-written real-use-case examples under `examples/` (a guest-network
    scenario, per-ISP WAN configs using Terraform `import` blocks, local DNS,
    and data-source lookups), plus generated schema-reference docs.
  - The `unifi_network_site` **resource** is deferred past this phase: its
    `/cmd/sitemgr` write shapes can't be verified against a single-site fixture.
    The client carries the write methods; the read-only data source ships now.

- **Phase 0 — base / bootstrap.** The provider scaffold and client foundation:
  - `terraform-plugin-framework` provider (Terraform protocol v6) with a
    configuration schema (`host`, `username`, `password`, `site`,
    `allow_insecure`, `timeout`, `max_retries`) and environment-variable
    fallbacks for each.
  - A local-admin cookie+CSRF session (`classic` transport, with `exp`-driven
    re-auth and a clear 2FA/cloud-account error), honoring HTTP 429 with
    `Retry-After` backoff.
  - The `internal/unifi` client: the legacy `/rest` and v2 surfaces — both over
    the single classic session — sit behind one `Client` interface, each method
    targeting its surface directly via the `legacy*`/`v2*` helpers.
  - A `Configure`-time capability probe: Network application version detection
    from legacy `/stat/sysinfo`.
  - Build & release tooling: `Makefile`, GoReleaser config, Terraform
    Registry manifest, `tfplugindocs` tool dependency, golangci-lint config, and
    GitHub Actions for build/lint/unit plus a gated Docker-controller acceptance
    harness and an HIL stub.

- **Toolchain & repo hardening.** Go floor raised to **1.26.3** (CI runs the
  latest stable Go); dependencies updated to latest. The lint job builds
  golangci-lint from source (`install-mode: goinstall`) so its Go always
  satisfies the module directive. `main` is protected: PRs required, the
  build/lint/unit checks are mandatory before merge.
