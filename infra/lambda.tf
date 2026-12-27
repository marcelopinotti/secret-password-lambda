# criado antes da função: se a Lambda criasse sozinha, ficaria sem prazo de retenção
resource "aws_cloudwatch_log_group" "lambda" {
  name              = "/aws/lambda/vanish-${var.env}"
  retention_in_days = 7
}
