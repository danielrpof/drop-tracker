---
phase: quick-261203-jxn
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - infra/root/variables.tf
  - .github/workflows/full-pipeline.yml
  - infra/bootstrap/README.md
autonomous: true
requirements: [QUICK-261203-jxn]

estimate:
  tokens: 50000
  raw_tokens: 50000
  tasks: 2
  confidence: low

must_haves:
  truths:
    - "On a push to main where the release job cuts a new tag, a deploy job runs after release and applies infra/root with image_tag set to exactly that tag. It is skipped when release skips (should_release false), on pull requests, and on non-main pushes (decision 2)"
    - "The deploy job refuses to apply, and fails, when the saved plan contains any non-no-op change other than an in-place update of azurerm_container_app.main. It always prints the changed addresses and actions first (decision 2 guard)"
    - "The deploy job fails unless, within about 5 minutes, the active Container App revision runs ghcr.io/danielrpof/drop-tracker:<tag> with healthState Healthy, and GET <app_url>/ready then returns 200 with a body containing \"status\":\"ready\" (decision 2 smoke test)"
    - "A manual terraform plan or apply in infra/root that does not pass image_tag fails on the missing variable instead of silently rolling production back to a stale default (decision 1)"
    - "Azure auth is OIDC only, with no stored Azure credential. id-token: write is granted to the deploy job alone, and the job has no GitHub deployment-environment key, so the immutable federated subject still matches (decision 2)"
    - "Every job other than release is byte-identical to base 01d81b5. release gains only an outputs block and one GITHUB_OUTPUT line (decision 4)"
  artifacts:
    - path: .github/workflows/full-pipeline.yml
      provides: "release job outputs (should_release, version) and the guarded deploy job"
      contains: "needs: [release]"
    - path: infra/root/variables.tf
      provides: "required image_tag variable (no default)"
      contains: "variable \"image_tag\""
    - path: infra/bootstrap/README.md
      provides: "note that CI deploys infra/root and how a manual apply passes image_tag"
      contains: "image_tag"
  key_links:
    - from: .github/workflows/full-pipeline.yml
      to: .github/workflows/full-pipeline.yml
      via: "release job outputs.version (from the svu step's GITHUB_OUTPUT) feeds deploy's VERSION and TF_VAR_image_tag via needs.release.outputs.version"
      pattern: "version: \\$\\{\\{ steps\\.version\\.outputs\\.version \\}\\}"
    - from: .github/workflows/full-pipeline.yml
      to: infra/root/variables.tf
      via: "TF_VAR_image_tag env on the plan step satisfies the now-required image_tag variable"
      pattern: "TF_VAR_image_tag"
    - from: infra/root/variables.tf
      to: infra/root/app.tf
      via: "var.image_tag interpolated into the container image (existing, unchanged)"
      pattern: "drop-tracker:\\$\\{var\\.image_tag\\}"
    - from: .github/workflows/full-pipeline.yml
      to: infra/bootstrap/github_oidc.tf
      via: "azure/login and ARM_USE_OIDC present the GitHub OIDC token; the federated subject accepts only non-environment jobs on refs/heads/main"
      pattern: "ARM_USE_OIDC"
---

<objective>
Automate the Azure deploy: after each release that cuts a new tag, CI plans `infra/root` with that tag, applies it only if the sole change is the Container App image update, and then verifies that the new revision is healthy and the app reports ready. Make `image_tag` a required variable so a manual apply can never roll back by accident.

Purpose: today every release needs a hand-run `terraform apply` (the last one was commit 01d81b5, which deployed v1.17.0). Finishing the release-to-production path in CI is the point of this portfolio project.

Output: one modified workflow (release outputs plus a new `deploy` job), a required `image_tag` variable, and a short README note, delivered as two green commits on branch `ci/auto-deploy-azure` (already checked out; do not switch branches).

Planner corrections and interpretations (read before Task 2):
- Readiness path: the orchestrator's brief named the z-suffixed readiness path. That route is not registered. The real endpoint is `/ready` (internal/httpserver/server.go line 234). Any other path falls through to the SPA fallback, which returns 200 HTML (pinned by `TestReady_ExactPathOnly` in internal/httpserver/ready_test.go), so the brief's path would make the smoke test always pass. The plan uses `/ready` and asserts on its JSON body. The prior infra quick task (261031-qcd) smoke-tested `/ready` as well.
- Empty plan: the decision-2 guard is read as "the set of non-no-op changes is either empty or exactly one in-place update of azurerm_container_app.main". An empty plan only happens on a GitHub "re-run failed jobs" after an earlier apply succeeded. Applying it changes nothing, and the smoke test still asserts the tag, so it passes with a notice instead of failing.
- Input preflight (discretion): if DISCORD_WEBHOOK_URL were empty, the result would be a Container App update that passes the guard and silently blanks the alert webhook in production. A preflight step therefore fails closed on any empty secret-backed input or a malformed version.

Hard limits for the executor: do NOT run `gh secret set`, because the orchestrator sets AZURE_CLIENT_ID, AZURE_TENANT_ID, AZURE_SUBSCRIPTION_ID, DISCORD_WEBHOOK_URL and BUDGET_ALERT_EMAIL separately (decision 3). Do NOT run `terraform plan`, `apply` or a backend `init` against the real state. The deployed instance is the user's live one. Do NOT trigger or re-run workflows. Never use `git commit --no-verify`. Add no AI-attribution trailers.
</objective>

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@.github/workflows/full-pipeline.yml
@infra/root/variables.tf
@infra/root/app.tf
@infra/root/backend.tf
@infra/root/providers.tf
@infra/root/outputs.tf
@infra/bootstrap/github_oidc.tf
@infra/bootstrap/README.md

Grounded facts (verified at plan time, base commit 01d81b5a2ecee2ad7822dff01696c9b755b3bb48 = main = HEAD):
- release job: lines 681-769. Its `Compute next version with svu` step (id `version`) writes `should_release` to GITHUB_OUTPUT and `VERSION` to GITHUB_ENV, and the job declares no `outputs:`.
- Action pins (resolved with `gh api repos/<o>/<r>/git/ref/tags/<tag>`, annotated tag dereferenced):
  - `azure/login@a641126d1b8aa4d1fa005f4f92df94a3a4c4c906 # v3.1.0` (inputs: client-id, tenant-id, subscription-id; node24)
  - `hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1` (inputs: terraform_version, terraform_wrapper; node24)
  - Checkout reuses the file's existing `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`.
- GitHub OIDC sub customization: `use_immutable_subject: true`, prefix `repo:danielrpof@127344630/drop-tracker@1323351282`. The federated credential subject is `<prefix>:ref:refs/heads/main`, so a job with a deployment environment would present a different subject and fail login.
- backend.tf has no auth settings. Auth comes from env: ARM_USE_OIDC=true plus ARM_USE_AZUREAD=true (blob data-plane via the identity's Storage Blob Data Contributor role). backend.tf and providers.tf stay unedited so local `az login` runs keep working.
- providers.tf reads `var.subscription_id`, so TF_VAR_subscription_id is required. Root variables without defaults: subscription_id, discord_webhook_url (sensitive), budget_alert_email, and, after this plan, image_tag.
- `infra/root/.terraform.lock.hcl` is committed. `infra/.gitignore` already ignores `tfplan` and `.terraform/`.
- Local tools: `actionlint` v1.7.7 on PATH (passes on the workflow at HEAD), Terraform 1.17.2 at `C:/Users/danie/AppData/Local/Microsoft/WinGet/Packages/Hashicorp.Terraform_Microsoft.Winget.Source_8wekyb3d8bbwe/terraform.exe`, a running Docker daemon, and the official `ghcr.io/jqlang/jq:1.7.1` image (manifest verified). No local jq or shellcheck. ubuntu-latest runners ship jq and the az CLI.
- `infra/root` already has a live-backend `.terraform/` directory. `terraform validate` works against it without touching state.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: Release-to-apply path: required image_tag, release outputs, and a guarded deploy job through apply</name>
  <files>infra/root/variables.tf, .github/workflows/full-pipeline.yml</files>
  <read_first>.github/workflows/full-pipeline.yml lines 681-769 (release job and its svu step), infra/root/variables.tf, infra/bootstrap/github_oidc.tf</read_first>
  <action>
<!-- planner-discipline-allow: default -->
Per decision 1: in `infra/root/variables.tf`, delete the `default` line from `variable "image_tag"` and change its description to one short sentence saying CI passes the released tag and manual applies must pass `-var image_tag=vX.Y.Z`. Touch no other variable. Keep it one line; CLAUDE.md comment discipline applies.

Per decision 2: edit the release job by adding lines only, with no deletions or rewording.
(a) Add a job-level `outputs:` block between the `permissions:` block and `steps:`, mapping `should_release: ${{ steps.version.outputs.should_release }}` and `version: ${{ steps.version.outputs.version }}`.
(b) In the svu step, directly after the existing `echo "should_release=true" >> "$GITHUB_OUTPUT"` line, add `echo "version=$NEXT" >> "$GITHUB_OUTPUT"`. Keep the existing GITHUB_ENV VERSION line.

Per decision 2: append a new `deploy` job at the end of the file, after release, without editing any other job. Shape:
- `needs: [release]`.
- `if: github.event_name == 'push' && github.ref == 'refs/heads/main' && needs.release.outputs.should_release == 'true'`.
- `runs-on: ubuntu-latest`, `timeout-minutes: 20`.
- `concurrency` with group `deploy-azure` and `cancel-in-progress: false`.
- `permissions` with `id-token: write` and `contents: read`.
- `defaults.run.working-directory: infra/root`.
- Do not add a GitHub deployment-environment key to this job. The federated credential subject only matches non-environment jobs on main. Leave a single short YAML comment saying so, pointing at infra/bootstrap/README.md.
- Job-level `env`:
  - VERSION from `needs.release.outputs.version`
  - ARM_USE_OIDC `'true'`, ARM_USE_AZUREAD `'true'`
  - ARM_CLIENT_ID from `secrets.AZURE_CLIENT_ID`, ARM_TENANT_ID from `secrets.AZURE_TENANT_ID`, ARM_SUBSCRIPTION_ID from `secrets.AZURE_SUBSCRIPTION_ID`
  - TF_IN_AUTOMATION `'true'`

Every `${{ }}` value reaches shell through `env:` and is never interpolated into a `run:` body, following the file's existing T-15-V5 convention.

Steps, in order:
(1) Checkout, using the file's existing pinned actions/checkout SHA.
(2) "Check deploy inputs". Step env DISCORD_WEBHOOK_URL and BUDGET_ALERT_EMAIL from the same-named secrets. Run with `set -euo pipefail`. Fail with `::error::` unless VERSION matches `^v[0-9]+\.[0-9]+\.[0-9]+$`. Loop over the names ARM_CLIENT_ID, ARM_TENANT_ID, ARM_SUBSCRIPTION_ID, DISCORD_WEBHOOK_URL and BUDGET_ALERT_EMAIL using bash indirect expansion, and fail with an `::error::` naming the empty variable. Never echo a value.
(3) Azure login with `azure/login@a641126d1b8aa4d1fa005f4f92df94a3a4c4c906 # v3.1.0`. Pass client-id, tenant-id and subscription-id from the three AZURE_* secrets.
(4) `hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1` with `terraform_version: 1.17.2` and `terraform_wrapper: false`.
(5) Run `terraform init -input=false`.
(6) Run `terraform plan -input=false -out=tfplan`. Step env:
  - TF_VAR_subscription_id from `secrets.AZURE_SUBSCRIPTION_ID`
  - TF_VAR_image_tag from `needs.release.outputs.version`
  - TF_VAR_discord_webhook_url from `secrets.DISCORD_WEBHOOK_URL`
  - TF_VAR_budget_alert_email from `secrets.BUDGET_ALERT_EMAIL`
  These TF_VAR values go on this step only. Apply reads them from the saved plan.
(7) "Guard: only the Container App image may change". Run with `set -euo pipefail`.
  - Set CHANGES to the output of `terraform show -json tfplan` piped directly into `jq -c` with exactly this program: `[(.resource_changes // [])[] | select(.change.actions != ["no-op"]) | {address, actions: .change.actions}]`. Never echo, tee or write the raw plan JSON anywhere: it carries plaintext sensitive values (random_password results, the DB URL).
  - Print one line per entry with jq: the address, then the comma-joined actions. If CHANGES is empty, print a `::notice::` instead.
  - Evaluate CHANGES with exactly this jq program: `. == [] or . == [{"address": "azurerm_container_app.main", "actions": ["update"]}]`. Unless the result is the string true, emit `::error::` saying apply was refused because the plan changes more than the Container App image, then exit 1. The check fails closed: empty or invalid jq output also fails.
(8) Run `terraform apply -input=false tfplan`.

Leave the post-apply smoke test for Task 2. This task ends at a working, guarded apply.
  </action>
  <verify>
    <automated>Run from the repo root as one bash script; every line must succeed:
set -euo pipefail
W=.github/workflows/full-pipeline.yml
actionlint "$W"  # exit status [HEAD=0 EXPECT==0 @01d81b5 GUARD MUTATION: referencing an undeclared needs.release.outputs key]
grep -v '^\s*#' "$W" | grep -qF 'needs: [release]'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'echo "version=$NEXT" >> "$GITHUB_OUTPUT"'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'version: ${{ steps.version.outputs.version }}'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'azure/login@a641126d1b8aa4d1fa005f4f92df94a3a4c4c906 # v3.1.0'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1'  # [HEAD=absent EXPECT==present @01d81b5]
test "$(grep -v '^\s*#' "$W" | grep -cF 'id-token: write')" -eq 1  # [HEAD=0 EXPECT==1 @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'ARM_USE_AZUREAD'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'terraform apply -input=false tfplan'  # [HEAD=absent EXPECT==present @01d81b5]
test "$(grep -cE '^[[:space:]]+environment:' "$W" || true)" -eq 0  # [HEAD=0 EXPECT==0 @01d81b5 GUARD MUTATION: adding a deployment-environment key to the deploy job]
grep -qF 'variable "image_tag"' infra/root/variables.tf  # [HEAD=present EXPECT==present @01d81b5 GUARD MUTATION: deleting the image_tag variable]
test "$(grep -A4 'variable "image_tag"' infra/root/variables.tf | grep -cE '^[[:space:]]*default[[:space:]]*=' || true)" -eq 0  # [HEAD=1 EXPECT==0 @01d81b5]
(cd infra/root && terraform fmt -check && terraform validate)
git diff --exit-code infra/root/.terraform.lock.hcl</automated>
    <automated>Guard fixture test. Write five plan-JSON fixtures to a `mktemp -d` dir outside the repo, then for each run `MSYS_NO_PATHCONV=1 docker run --rm -i ghcr.io/jqlang/jq:1.7.1 "<CHANGES program> | <ALLOWED program>" < fixture`, using the two programs copied verbatim from the workflow's guard step. Expected output: (A) azurerm_container_app.main ["update"] plus random_password.db ["no-op"] gives true; (B) A plus azurerm_postgresql_flexible_server.main ["update"] gives false; (C) azurerm_container_app.main ["delete","create"] gives false; (D) only ["no-op"] entries give true; (E) no resource_changes key gives true. If the image's entrypoint is not jq, prepend `jq` after the image name. If Docker is unavailable, use `go run github.com/itchyny/gojq/cmd/gojq@v0.12.17` with the same programs.</automated>
  </verify>
  <done>image_tag has no default and its description names the CI and manual `-var` paths. release exposes should_release and version as job outputs. The deploy job exists, gated to release-cutting pushes on main, with OIDC login, SHA-pinned actions, Terraform 1.17.2, an input preflight, a fail-closed plan guard and a saved-plan apply. actionlint, terraform fmt -check and validate pass, the lock file is unchanged, and all five guard fixtures give the expected verdict. The work is committed as `ci(deploy): apply infra/root to azure after each release` with no attribution trailer, after the pre-commit hooks pass.</done>
</task>

<task type="auto">
  <name>Task 2: Post-apply smoke test, deploy docs note, and regression gates</name>
  <files>.github/workflows/full-pipeline.yml, infra/bootstrap/README.md</files>
  <read_first>internal/httpserver/server.go lines 227-234 (readiness route registration), the deploy job written in Task 1</read_first>
  <action>
Per decision 2 (smoke test): append two steps to the end of the deploy job, after the apply step. Both run in infra/root, inherit the job env, and use `set -euo pipefail`.

(1) "Wait for the new revision to be healthy".
- Step env: `AZURE_EXTENSION_USE_DYNAMIC_INSTALL: yes_without_prompt`.
- Set IMAGE to `ghcr.io/danielrpof/drop-tracker:$VERSION`.
- Loop up to 30 attempts with a 10-second sleep (about 5 minutes). Each attempt reads HEALTH from `az containerapp revision list -n ca-droptracker -g rg-droptracker --query "[?properties.active && properties.template.containers[0].image=='$IMAGE'].properties.healthState | [0]" -o tsv`, with stderr and failure tolerated (`|| true`) so a transient az error just retries. Print the attempt number and the HEALTH value, or a placeholder when it is empty. Exit 0 as soon as HEALTH equals Healthy.
- On timeout, print `az containerapp revision list -n ca-droptracker -g rg-droptracker -o table` without suppressing errors, emit `::error::` naming IMAGE, and exit 1.

(2) "Check /ready on the public URL".
- Set APP_URL from `terraform output -raw app_url`. The wrapper is off, so the output is clean.
- Loop up to 12 attempts with a 5-second sleep. Each attempt captures both the HTTP status and the body of `curl -sS --max-time 10` against `"$APP_URL/ready"` (for example with `-w` writing the code after a newline), tolerating curl failure.
- Succeed only when the status is 200 and the body contains `"status":"ready"`.
- On timeout, emit `::error::` with the last status and body (the /ready body has no secrets) and exit 1.

Use `/ready` exactly, the route registered at server.go line 234. Do not use any suffixed variant and do not mention one in comments. Comments are optional: at most one short line per step.

Docs (decision 4): neither infra/root nor docs/ has a manual deploy procedure, so add exactly two bullets to the Notes list in `infra/bootstrap/README.md`:
- The `deploy` job in `.github/workflows/full-pipeline.yml` logs in as this identity after each release and applies `infra/root` with the released tag. It must stay free of a GitHub deployment environment, because the federated subject only matches plain jobs on `main`.
- A manual `infra/root` apply must pass `-var image_tag=vX.Y.Z`. The variable has no default, so a stale tag can't roll production back.

Keep both bullets one or two lines each, matching the existing Notes style.

Then run the regression gates in this task's verify. Fix anything they flag in the files above only. Commit as `ci(deploy): smoke-test the azure revision after apply` with no attribution trailer and hooks enabled.
  </action>
  <verify>
    <automated>Run from the repo root as one bash script; every line must succeed:
set -euo pipefail
W=.github/workflows/full-pipeline.yml
actionlint "$W"  # exit status [HEAD=0 EXPECT==0 @01d81b5 GUARD MUTATION: invalid YAML or expression in the smoke steps]
grep -v '^\s*#' "$W" | grep -qF 'properties.healthState'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF '/ready"'  # [HEAD=absent EXPECT==present @01d81b5]
grep -v '^\s*#' "$W" | grep -qF 'terraform output -raw app_url'  # [HEAD=absent EXPECT==present @01d81b5]
test "$(grep -cF 'readyz' "$W" || true)" -eq 0  # [HEAD=0 EXPECT==0 @01d81b5 GUARD MUTATION: smoke-testing the unregistered z-suffixed path]
grep -qF 'image_tag' infra/bootstrap/README.md  # [HEAD=absent EXPECT==present @01d81b5]
D="$(git diff 01d81b5 -- "$W")"
test "$(printf '%s\n' "$D" | grep -E '^-' | grep -vc '^---' || true)" -eq 0  # [HEAD=0 EXPECT==0 @01d81b5 GUARD MUTATION: deleting or rewording any existing workflow line]
H="$(git diff -U0 01d81b5 -- "$W")"
printf '%s\n' "$H" | awk '/^@@/{split($3,a,","); n=substr(a[1],2)+0; if (n < 681) bad=1} END{exit bad}'  # every hunk at new-file line 681+ (release job or later)
N="$(git diff --name-only 01d81b5 -- . ':(exclude).planning')"
test -z "$(printf '%s\n' "$N" | grep -vxE 'infra/root/variables\.tf|\.github/workflows/full-pipeline\.yml|infra/bootstrap/README\.md' || true)"  # only the three planned files changed
go vet ./...
(cd infra/root && terraform fmt -check && terraform validate)</automated>
    <human-check>After merge, the first feat/fix merge to main (this PR's `ci:` type cuts no release, so deploy stays skipped) should show the deploy job green in Actions: the guard prints only `azurerm_container_app.main update`, the revision step reaches Healthy on the new tag, and /ready returns status ready. This is post-merge observation and does not block execution.</human-check>
  </verify>
  <done>The deploy job ends with a bounded (about 5 minute) revision-health poll on the exact new image, followed by a /ready check that requires HTTP 200 and status ready. Both fail the job with diagnostics on timeout. infra/bootstrap/README.md carries the two deploy bullets. Compared with 01d81b5, the workflow diff has zero removed lines and every hunk is inside the release job or the appended deploy job, so migration-check, n1-boot, build-scan and all other jobs are untouched. Only the three planned files changed outside .planning. actionlint, go vet, terraform fmt -check and validate all pass. Committed.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| GitHub Actions to Azure Entra (OIDC) | The runner exchanges a GitHub OIDC token for an Azure token as a Contributor-scoped managed identity |
| Workflow expressions to shell | Release outputs and secrets enter `run:` scripts |
| Terraform plan to live Azure subscription | A saved plan is applied to the user's live production instance |
| Runner logs to public Actions UI | Anything printed in the deploy job is visible in run logs |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-jxn-01 | Elevation of Privilege | deploy job OIDC token | high | mitigate | `id-token: write` lives only on the deploy job, not at workflow level. The job `if:` requires push plus refs/heads/main plus a real release. The federated subject (`ref:refs/heads/main`, immutable IDs) rejects PR, fork, branch and environment tokens. No Azure secret is stored. |
| T-jxn-02 | Tampering | `terraform apply` on live infra | critical | mitigate | Step 7's guard applies only when the non-no-op change set is empty or exactly `[{azurerm_container_app.main, ["update"]}]`. Any replace, destroy or extra resource fails closed before apply. Apply consumes the exact guarded `tfplan`. |
| T-jxn-03 | Information Disclosure | `terraform show -json tfplan` | high | mitigate | The JSON is piped straight into jq, which extracts only address and actions. The raw JSON and `tfplan` are never echoed, tee'd, written to the workspace for upload, or uploaded as artifacts. TF_VAR secrets are GitHub-masked, and the plan's human output redacts sensitive attributes. |
| T-jxn-04 | Tampering | expression injection into `run:` | medium | mitigate | Every `${{ }}` value enters through `env:`, following the file's T-15-V5 convention. VERSION is regex-checked as `^vN.N.N$` before it reaches TF_VAR_image_tag or the az JMESPath query. |
| T-jxn-05 | Denial of Service | empty secret blanks the Discord webhook | medium | mitigate | The "Check deploy inputs" preflight fails the job on any empty ARM_* or TF_VAR-backing secret before login and plan. Empty BUDGET_ALERT_EMAIL would also be caught by the guard (budget change). |
| T-jxn-06 | Tampering | manual apply silently rolls back | medium | mitigate | `image_tag` has no default, so a manual plan without `-var image_tag=...` errors. The README documents the manual path. |
| T-jxn-07 | Tampering | concurrent deploys or state corruption | medium | mitigate | `concurrency: deploy-azure` with `cancel-in-progress: false` serializes CI deploys. The azurerm backend's blob lease locks state against a concurrent local run. |
| T-jxn-08 | Repudiation | unverified rollout | low | mitigate | The smoke test asserts that the active revision's image equals the released tag and is Healthy, and that /ready reports ready. The job log records the changed addresses and every probe attempt. |
| T-jxn-SC | Tampering | third-party actions and Terraform toolchain | high | mitigate | No npm, pip or cargo installs. azure/login and hashicorp/setup-terraform are pinned by full commit SHA (annotated tag dereferenced) with version comments. terraform_version is pinned to 1.17.2. Providers are locked by the committed `.terraform.lock.hcl`. The local fixture test uses the official `ghcr.io/jqlang/jq:1.7.1` image. |
</threat_model>

<verification>
- `actionlint .github/workflows/full-pipeline.yml` exits 0. It also confirms that `needs.release.outputs.should_release` and `needs.release.outputs.version` resolve to declared job outputs.
- `terraform fmt -check` and `terraform validate` pass in infra/root, and `.terraform.lock.hcl` is unchanged.
- The guard jq programs give the expected verdict on all five fixtures (A true, B false, C false, D true, E true).
- Compared with 01d81b5, the workflow diff has zero removed lines and all hunks are at line 681 or later.
- `go vet ./...` passes. There are no Go or web changes, so make test, coverage-gate, sqlc-check and prettier are unaffected. The pre-commit hooks (gitleaks, golangci-lint) still run on each commit.
- The executor did not run `gh secret set`, a live-backend `terraform init`, `plan` or `apply`, or any workflow trigger.
</verification>

<success_criteria>
- A release-cutting push to main deploys the released tag to Azure with no human step. A guard limits the change to the Container App image, and a health and readiness smoke test gates job success.
- Non-release merges, PRs and branches never start a deploy, and never request an Azure token.
- Manual applies require an explicit image_tag.
- Two commits on ci/auto-deploy-azure, both with hooks passing and no attribution trailers.
- Post-merge follow-up (human, non-blocking): the first feat/fix merge after this PR shows a green deploy job.
</success_criteria>

<output>
Create `.planning/quick/261203-jxn-automate-azure-deploy-in-ci-after-releas/261203-jxn-SUMMARY.md` when done
</output>
