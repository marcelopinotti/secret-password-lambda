output "table_name" {
  description = "Nome da tabela de segredos"
  value       = aws_dynamodb_table.secrets.name
}

output "table_arn" {
  description = "ARN da tabela de segredos"
  value       = aws_dynamodb_table.secrets.arn
}
