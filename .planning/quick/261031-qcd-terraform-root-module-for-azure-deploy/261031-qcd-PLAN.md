---
quick_id: 261031-qcd
phase: 999.1 slice (b)
mode: learning (pair-executed, no planner or executor subagent)
---

# Terraform root module (infra/root)

Ephemeral app environment: Container App, Postgres Flexible B1ms, budget alert. Applied locally.
Source: ROADMAP Phase 999.1 slice (b); notes `2026-10-17-terraform-azure-ephemeral-deploy.md`.

## Constraints

- Region `canadacentral`: on 2026-10-31 `az postgres flexible-server list-skus` reported this subscription restricted in eastus2 and southcentralus. State storage stays in eastus2.
- Postgres 16, matching `docker-compose.yml`. No migration needs an allow-listed extension.
- One replica only: the in-process scheduler has no lock, so a second replica would double-poll.
- The gate passphrase is set because ingress is public.
- Commits on a feature branch; no AI attribution.

## Division of labor

| File | Author | Concept taught |
|---|---|---|
| `versions.tf`, `providers.tf`, `backend.tf`, `variables.tf`, `secrets.tf`, `environment.tf`, `budget.tf`, `outputs.tf` | Claude | provider pins, secrets in state |
| `main.tf` (resource group) | User | first predict-then-run plan |
| `database.tf` (server, database, firewall rule) | User | references between resources, values known after apply |
| `app.tf` (Container App) | User | nested blocks, secrets |

## Tasks

1. **Scaffold (Claude):** boilerplate; `fmt`, `init`.
2. **Core resources (User):** write and predict each plan.
3. **Apply:** apply, hit `/health` and `/ready`, confirm a clean follow-up plan.
4. **Live lessons:** a real label rename (destroy+create, then `moved`), and an unmanaged portal resource that `plan` ignores.
5. **Destroy and wrap up:** `terraform destroy`, confirm the state storage survives, commit on the branch.

## Done when

- A plan after apply reports no changes.
- `/health` and `/ready` return 200 from the public URL.
- `terraform destroy` leaves `rg-droptracker-tfstate` intact.
