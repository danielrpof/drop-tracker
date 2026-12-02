resource "azurerm_consumption_budget_subscription" "alerts" {
  name            = "budget-droptracker"
  subscription_id = "/subscriptions/${var.subscription_id}"
  amount          = var.budget_amount
  time_grain      = "Monthly"

  time_period {
    # Azure rejects a start before the current month; ignore_changes keeps it from drifting.
    start_date = formatdate("YYYY-MM-01'T'00:00:00Z", timestamp())
  }

  lifecycle {
    ignore_changes = [time_period[0].start_date]
  }

  notification {
    enabled        = true
    threshold      = 80
    threshold_type = "Actual"
    operator       = "GreaterThanOrEqualTo"
    contact_emails = [var.budget_alert_email]
  }

}

moved {
  from = azurerm_consumption_budget_subscription.main
  to   = azurerm_consumption_budget_subscription.alerts
}
