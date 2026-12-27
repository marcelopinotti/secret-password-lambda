# criado antes da função: se a Lambda criasse sozinha, ficaria sem prazo de retenção
resource "aws_cloudwatch_log_group" "lambda" {
  name              = "/aws/lambda/vanish-${var.env}"
  retention_in_days = 7
}

resource "aws_lambda_function" "lambda" {
  role          = aws_iam_role.lambda.arn
  function_name = "vanish-${var.env}"
  architectures = ["arm64"]
  handler       = "bootstrap"
  runtime       = "provided.al2023"

  filename         = "${path.module}/lambda.zip"
  source_code_hash = filebase64sha256("${path.module}/lambda.zip")

  memory_size = 128
  timeout     = 10

  environment {
    variables = {
      TABLE_NAME = aws_dynamodb_table.secrets.name
    }
  }

  depends_on = [aws_cloudwatch_log_group.lambda, aws_iam_role_policy.logs]

}