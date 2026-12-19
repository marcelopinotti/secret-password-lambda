#!/bin/bash
set -euo pipefail
TABLE=vanish-secrets-local

awslocal dynamodb describe-table --table-name "$TABLE" >/dev/null 2>&1 || \
  awslocal dynamodb create-table --table-name "$TABLE" \
    --attribute-definitions AttributeName=id,AttributeType=S \
    --key-schema AttributeName=id,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST

awslocal dynamodb update-time-to-live --table-name "$TABLE" \
  --time-to-live-specification "Enabled=true,AttributeName=expiresAt" || true
