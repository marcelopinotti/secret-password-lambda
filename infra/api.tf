resource "aws_apigatewayv2_api" "main" {
  protocol_type = "HTTP"
  name          = "main"

  cors_configuration {
    allow_methods = ["POST", "OPTIONS"]
    allow_headers = ["Content-Type"]
    allow_origins = ["*"]
  }
}

resource "aws_apigatewayv2_integration" "lambda" {
  api_id                 = aws_apigatewayv2_api.main.id
  integration_type       = "AWS_PROXY"
  integration_uri        = aws_lambda_function.lambda.invoke_arn
  payload_format_version = "2.0"
}

resource "aws_apigatewayv2_route" "create_secret" {
  api_id    = aws_apigatewayv2_api.main.id
  route_key = "POST /secrets"
  target    = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_apigatewayv2_route" "reveal_secret" {
  api_id    = aws_apigatewayv2_api.main.id
  route_key = "POST /secrets/{id}/reveal"
  target    = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_lambda_permission" "api_gateway" {
  statement_id  = "AllowAPIGatewayInvoke-${var.env}"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.lambda.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.main.execution_arn}/*/*"
}

resource "aws_apigatewayv2_stage" "lambda" {
  api_id      = aws_apigatewayv2_api.main.id
  name        = "$default"
  auto_deploy = true
  depends_on = [
    aws_apigatewayv2_route.create_secret,
    aws_apigatewayv2_route.reveal_secret,
    aws_lambda_permission.api_gateway,
  ]

  dynamic "default_route_settings" {
    for_each = var.env == "dev" ? [1] : []
    content {
      throttling_rate_limit  = 5
      throttling_burst_limit = 10
    }
  }
}