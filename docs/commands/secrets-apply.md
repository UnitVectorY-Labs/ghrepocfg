---
layout: default
title: secrets apply
parent: Command Reference
nav_order: 5
permalink: /commands/secrets-apply
---

# ghrepocfg secrets apply
{: .no_toc }

Upload committed, locally encrypted repository secrets for Actions, Agents, Codespaces, and Dependabot.

## Synopsis

```text
ghrepocfg secrets apply [--repo OWNER/REPO] [--config PATH] [--dry-run] [--json] [--strict] [--yes] [--verbose]
```

## Options

| Option | Description |
|---|---|
| `-R`, `--repo OWNER/REPO` | Target repository; see [repository resolution](../USAGE.md#repository-resolution) for defaults |
| `--config PATH` | Literal YAML input; see [configuration resolution](../USAGE.md#configuration-resolution) for defaults |
| `--dry-run` | Validate targets and keys and preview planned uploads without prompting or uploading |
| `--json` | Emit a structured upload plan; requires `--dry-run` |
| `--strict` | Fail without uploading when any secret entries are configured because values cannot be verified (default: off) |
| `-y`, `--yes` | Approve all planned uploads without prompting |
| `-v`, `--verbose` | Emit additional diagnostics |
| `-h`, `--help` | Print command usage |

## Behavior

`secrets apply` validates the configuration, checks that every entry's `repository` matches the target repository, fetches each configured application's repository public key, verifies that every entry's `key_id` matches the current key, and uploads every listed ciphertext entry.

Secret entries are upserts only: omitted names and empty `secrets: {}` maps never delete existing secrets. GitHub keeps secret values write-only, so every configured entry is uploaded on each invocation without value comparison. Other configuration sections in the same YAML file are validated but are applied only by [`apply`](apply.md).

Permission denials on key reads or uploads warn on stderr and skip affected entries while independent applications and uploads continue. Key mismatches, rate limits, validation errors, and other API failures return exit `1`; earlier successful uploads remain applied.

## Examples

```bash
# Validate repository bindings and public keys without uploading.
ghrepocfg secrets apply --repo acme/service --config secrets.yaml --dry-run

# Inspect the structured upload plan.
ghrepocfg secrets apply --repo acme/service --config secrets.yaml --dry-run --json

# Upload configured encrypted secrets non-interactively.
ghrepocfg secrets apply --repo acme/service --config secrets.yaml --yes
```

## Output and exit codes

Plans and upload confirmations go to stdout without printing ciphertext; prompts, warnings, errors, and diagnostics go to stderr. Dry-run JSON includes `repository`, `preflight_complete`, `value_comparison` (`"unavailable"`), `uploads`, and optional `skipped` entries.

| Code | Meaning |
|---:|---|
| `0` | Completed with no planned uploads or all planned uploads processed (default mode may include permission skips) |
| `1` | Invalid input, key or target mismatch, authentication or API error, cancellation, upload failure, or `--strict` with configured secrets |
| `2` | A dry-run planned one or more secret uploads (not detected value drift) |

## Related documentation

See [Encrypted Secrets](../SECRETS.md) for encryption workflows, application permissions, and limitations, and [`apply`](apply.md) for reconciling readable repository settings.
