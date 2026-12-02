# Lives here, not in infra/root, so destroying the app doesn't reset the running total.
resource "azurerm_consumption_budget_subscription" "credits" {
  name            = "budget-droptracker-credits"
  subscription_id = "/subscriptions/${var.subscription_id}"
  amount          = 20
  time_grain      = "Annually"

  time_period {
    start_date = "2026-12-01T00:00:00Z"
  }

  notification {
    enabled        = true
    threshold      = 100
    threshold_type = "Actual"
    operator       = "GreaterThanOrEqualTo"
    contact_emails = [var.budget_alert_email]
  }
}
