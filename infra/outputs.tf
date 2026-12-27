output "table_name" {
  description = "Nome da tabela de segredos"
  value       = aws_dynamodb_table.secrets.name
}

output "table_arn" {
  description = "ARN da tabela de segredos"
  value       = aws_dynamodb_table.secrets.arn
}

output "api_url" {
  description = "URL pública da API"
  value       = aws_apigatewayv2_api.main.api_endpoint
}