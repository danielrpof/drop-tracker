variable "subscription_id" {
  type        = string
  description = "Azure subscription to deploy into."
}

variable "location" {
  type        = string
  description = "Azure region; this subscription can't provision Postgres in eastus2."
  default     = "canadacentral"
}

variable "image_tag" {
  type        = string
  description = "Tag of ghcr.io/danielrpof/drop-tracker to run; CI passes the released tag, manual applies must pass -var image_tag=vX.Y.Z."
}

variable "discord_webhook_url" {
  type        = string
  description = "Discord webhook the app posts release alerts to."
  sensitive   = true
}

variable "budget_amount" {
  type        = number
  description = "Monthly subscription budget in the billing currency."
  default     = 10
}

variable "budget_alert_email" {
  type        = string
  description = "Address that receives budget alerts."
}
