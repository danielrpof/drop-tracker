resource "azurerm_container_app" "main" {
  name                         = "ca-droptracker"
  resource_group_name          = azurerm_resource_group.main.name
  container_app_environment_id = azurerm_container_app_environment.main.id
  revision_mode                = "Single"
  depends_on                   = [azurerm_postgresql_flexible_server_firewall_rule.main]
  lifecycle {
    ignore_changes = [
      workload_profile_name,
      ingress[0].transport,
      ingress[0].traffic_weight,
      template[0].cooldown_period_in_seconds,
      template[0].polling_interval_in_seconds,
    ]
  }

  secret {
    name  = "database-url"
    value = "postgres://droptracker:${random_password.db.result}@${azurerm_postgresql_flexible_server.main.fqdn}:5432/${azurerm_postgresql_flexible_server_database.main.name}?sslmode=require"
  }
  secret {
    name  = "instance-passphrase"
    value = random_password.passphrase.result
  }
  secret {
    name  = "discord-webhook-url"
    value = var.discord_webhook_url
  }

  ingress {
    external_enabled = true
    target_port      = 8080
    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }
  template {
    min_replicas = 1
    max_replicas = 1
    container {
      name   = "drop-tracker"
      image  = "ghcr.io/danielrpof/drop-tracker:${var.image_tag}"
      cpu    = 0.25
      memory = "0.5Gi"
      env {
        name        = "DATABASE_URL"
        secret_name = "database-url"
      }
      env {
        name        = "INSTANCE_PASSPHRASE"
        secret_name = "instance-passphrase"
      }
      env {
        name        = "DISCORD_WEBHOOK_URL"
        secret_name = "discord-webhook-url"
      }
      env {
        name  = "TRUST_PROXY_HEADERS"
        value = "true"
      }
    }
  }
}