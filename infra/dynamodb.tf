resource "aws_dynamodb_table" "secrets" {
  name         = "vanish-secrets-${var.env}"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "id"


  attribute {
    name = "id"
    type = "S"
  }

  ttl {
    attribute_name = "expiresAt"
    enabled        = true
  }
}
