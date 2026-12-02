resource "azurerm_resource_group" "main" {
  name     = "rg-droptracker"
  location = var.location
}