# No special characters: the database password goes inside a URL.
resource "random_password" "db" {
  length  = 32
  special = false
}

resource "random_password" "passphrase" {
  length  = 32
  special = false
}
