---
phase: quick-261203-jxn
plan: 01
subsystem: infra/ci
tags: [ci, deploy, azure, terraform, oidc]
status: complete
requires: [infra/root, infra/bootstrap OIDC identity]
provides: [automated azure deploy after each release]
affects: [.github/workflows/full-pipeline.yml, infra/root/variables.tf, infra/bootstrap/README.md]
key-files:
  modified:
    - .github/workflows/full-pipeline.yml
    - infra/root/variables.tf
    - infra/bootstrap/README.md
decisions:
  - "image_tag has no default; manual applies must pass -var image_tag"
  - "Smoke test uses /ready (the registered route), asserting 200 and status ready"
  - "Empty plan passes the guard with a notice (GitHub re-run after a prior successful apply)"
commits: 2
plan_head_before: 01d81b5a2ecee2ad7822dff01696c9b755b3bb48
plan_head_after: 0a3985a072dfdc6453df8c610169459ef96d1987
actuals:
  tokens: 5500
  tasks: 2
  commits: 2
---

# Quick 261203-jxn: Automate Azure deploy in CI after release

After each release that cuts a tag, a new `deploy` job logs in to Azure via OIDC, plans `infra/root` with that tag, applies only if the sole change is an in-place update of `azurerm_container_app.main`, then confirms the new revision is Healthy and `/ready` reports ready.

## Commits

- 56795e0 `ci(deploy): apply infra/root to azure after each release` (variables.tf, release outputs, deploy job through apply)
- 0a3985a `ci(deploy): smoke-test the azure revision after apply` (revision health poll, /ready check, README bullets)

## What changed

- `infra/root/variables.tf`: `image_tag` default removed, description names the CI and manual `-var` paths.
- `release` job: added `outputs` (`should_release`, `version`) and one `GITHUB_OUTPUT` line; no deletions.
- New `deploy` job: gated to release-cutting pushes on main, no `environment:` key, `id-token: write` on this job only, SHA-pinned `azure/login` v3.1.0 and `setup-terraform` v4.0.1, Terraform 1.17.2, input preflight, fail-closed jq guard, saved-plan apply, bounded revision-health poll (30x10s), `/ready` check (12x5s).
- `infra/bootstrap/README.md`: two Notes bullets.

## Verification

- actionlint passes on the workflow; `terraform fmt -check` and `validate` pass in infra/root; `.terraform.lock.hcl` unchanged.
- Guard fixtures run with `ghcr.io/jqlang/jq:1.7.1`: A true, B false, C false, D true, E true (all as expected).
- Workflow diff vs 01d81b5 has zero removed lines, all hunks at line 681 or later; only the three planned files changed.
- `go vet ./...` passes. Pre-commit hooks ran on both commits and passed.
- Not run (out of scope, no Go/web changes): `make test`, `make coverage-gate`, `make sqlc-check`, golangci-lint (hook only), prettier.
- Not run by constraint: live-backend `terraform init/plan/apply`, `gh secret set`, workflow triggers, push. The deploy job has therefore not been exercised end to end; first real run happens on the first feat/fix merge to main after this PR (human, non-blocking).

## Deviations from Plan

None - plan executed as written.

## Known Stubs

None.

## Threat Flags

None.

## Self-Check: PASSED

- Commits 56795e0 and 0a3985a present on ci/auto-deploy-azure.
- All three modified files exist and are committed.
