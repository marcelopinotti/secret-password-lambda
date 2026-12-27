variable "env" {
  type = string
  validation {
    condition     = contains(["dev", "prod"], var.env)
    error_message = "The env variable must be one of: dev, prod."
  }
}

variable "aws_region" {
  type    = string
  default = "us-east-1"
}