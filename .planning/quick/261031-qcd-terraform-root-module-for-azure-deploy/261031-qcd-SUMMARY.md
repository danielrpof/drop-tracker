---
quick_id: 261031-qcd
status: complete
commit: pending
---

# Summary: Terraform root module (Phase 999.1 slice b)

Built `infra/root` pair-style: the user wrote the resource group, database and Container App; Claude wrote the scaffold, environment, secrets, budget and outputs. Since 2026-12-02 the deployed instance is the user's live one, not a throwaway.

## Delivered

- Container App (`v1.16.2`, one replica because the scheduler has no lock), Postgres 16 B1ms, Log Analytics, $10/month budget. Region `canadacentral`: the subscription can't provision Postgres in eastus2.
- Secrets from `random_password`; `DISCORD_WEBHOOK_URL` from a sensitive variable in the gitignored `terraform.tfvars`.
- `$20` annual credit budget in `infra/bootstrap`, so a root destroy doesn't reset the running total.

## Deviations found by running it

- Azure sets `zone`, a Consumption workload profile, and ingress/scale defaults after create, so plans proposed reverting them; fixed with targeted `ignore_changes`.
- A hardcoded November budget start was rejected in December; it now uses the current month via `timestamp()` with `ignore_changes`.
- `depends_on` on the firewall rule, which the app reaches over the network but never references.

## Verified

- Second plan after apply reports no changes; `/health`, `/ready` and `/` return 200.
- `terraform destroy` (2026-11-16) left `rg-droptracker-tfstate` and both state blobs intact.
- Discord delivery not yet observed: newly added artists seed silently, so the first alert waits for a new release.

## Follow-ups

- Learning: Q21 (`moved` after apply) and the unmanaged-resource exercise.
- A destroy wipes the watchlist now that this instance is in real use.
- `github_oidc.tf` warns that `parent_id` is deprecated.
