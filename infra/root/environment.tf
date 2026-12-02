resource "azurerm_log_analytics_workspace" "main" {
  name                = "log-droptracker"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_container_app_environment" "main" {
  name                       = "cae-droptracker"
  resource_group_name        = azurerm_resource_group.main.name
  location                   = azurerm_resource_group.main.location
  log_analytics_workspace_id = azurerm_log_analytics_workspace.main.id

  # Azure adds a Consumption profile that config doesn't declare.
  lifecycle {
    ignore_changes = [workload_profile]
  }
}
