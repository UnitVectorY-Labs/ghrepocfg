---
layout: default
title: ghrepocfg
nav_order: 1
permalink: /
---

# ghrepocfg

Declaratively export, review, layer, compare, and reconcile GitHub repository settings from portable YAML files.

**ghrepocfg** turns repository governance into a code-reviewable contract. It manages repository behavior, custom properties, security features, GitHub Actions policy, direct collaborators, team access, repository rulesets, deployment environments, Pages, labels, autolinks, and deploy keys while keeping every proposed change visible before it is applied.

Deploy locally encrypted Actions, Agents, Codespaces, and Dependabot secrets from committed YAML with a dedicated upload command. GitHub keeps their values write-only; deployment plans make that limitation explicit. See [Encrypted secrets](SECRETS.md).

Manage deployment approvals, cloud identity claims, build retention, and release controls alongside the settings your team already reviews. Export readable variables and publishing settings with the same explicit management boundary.

## Key Features

- **Desired-state configuration** — only fields present in YAML are managed
- **Layered policy resolution** — materialize ordered literal layers and optional lock constraints locally with [`resolve`](commands/resolve.md)
- **Offline semantic diff** — compare materialized configurations with human or JSON output using [`diff`](commands/diff.md)
- **Permission-aware operation** — keep independent work moving, with clear warnings for inaccessible attributes
- **Optional strict mode** — require complete exports and verify every managed value after apply
- **Reviewable drift plans** — inspect every addition, modification, and removal before applying
- **Safe access management** — reconcile direct collaborators, pending invitations, and team permissions authoritatively
- **Repository rulesets** — manage branch, tag, and push rulesets without converting legacy protections
- **Custom properties** — export and reconcile repository metadata, including multi-select values
- **Strict validation** — unknown and intentionally unsupported YAML keys fail before GitHub is changed
- **Idempotent apply** — a compliant repository produces no mutation requests, including explicit default values that GitHub omits from ruleset responses
- **Automation friendly** — dry-run JSON and distinct success, failure, and drift exit codes
- **Readable terminal output** — semantic colors distinguish additions, changes, removals, warnings, and errors while honoring `NO_COLOR`
- **Single binary** — calls GitHub directly with no runtime dependency on the GitHub CLI

{: .highlight }
`export`, `apply`, and `secrets apply` manage exactly one GitHub.com repository per invocation; `resolve` and `diff` operate strictly on local files. Use a shell loop or CI matrix when applying the same configuration to multiple repositories.

See the [Command Reference](USAGE.md) for every command, [Layered Policy](POLICY.md) for layer composition and constraints, and [Permissions and partial access](PERMISSIONS.md) for token requirements and `--strict` behavior.
