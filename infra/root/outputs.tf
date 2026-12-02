output "app_url" {
  value = "https://${azurerm_container_app.main.ingress[0].fqdn}"
}

output "instance_passphrase" {
  value     = random_password.passphrase.result
  sensitive = true
}
