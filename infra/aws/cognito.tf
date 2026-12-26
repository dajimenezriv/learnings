resource "aws_cognito_user_pool" "main" {
  name = "learnings"
}

resource "aws_cognito_resource_server" "api" {
  user_pool_id = aws_cognito_user_pool.main.id
  identifier   = "learnings-api"
  name         = "learnings-api"

  scope {
    scope_name        = "actors.read"
    scope_description = "Read actors"
  }
  scope {
    scope_name        = "actors.write"
    scope_description = "Create, update and delete actors"
  }
}

# Users log in with a password: what tests and attack scripts use to get user tokens.
resource "aws_cognito_user_pool_client" "users" {
  name                = "users"
  user_pool_id        = aws_cognito_user_pool.main.id
  explicit_auth_flows = ["ALLOW_USER_PASSWORD_AUTH", "ALLOW_REFRESH_TOKEN_AUTH"]
}

# Service-to-service calls (client credentials).
resource "aws_cognito_user_pool_client" "m2m" {
  name                                 = "m2m"
  user_pool_id                         = aws_cognito_user_pool.main.id
  generate_secret                      = true
  allowed_oauth_flows                  = ["client_credentials"]
  allowed_oauth_flows_user_pool_client = true
  allowed_oauth_scopes                 = aws_cognito_resource_server.api.scope_identifiers
}

resource "aws_secretsmanager_secret" "auth" {
  name                    = "learnings/auth"
  recovery_window_in_days = 0
}

# Not secret, but the pool ID changes every time MiniStack is recreated, so the
# server reads it from AWS like the database settings instead of from Git.
resource "aws_secretsmanager_secret_version" "auth" {
  secret_id = aws_secretsmanager_secret.auth.id
  secret_string = jsonencode({
    issuer   = "https://${aws_cognito_user_pool.main.endpoint}"
    jwks_url = "http://ministack:4566/${aws_cognito_user_pool.main.id}/.well-known/jwks.json"
  })
}

output "users_client_id" {
  value = aws_cognito_user_pool_client.users.id
}

output "m2m_client_id" {
  value = aws_cognito_user_pool_client.m2m.id
}

output "m2m_client_secret" {
  value     = aws_cognito_user_pool_client.m2m.client_secret
  sensitive = true
}
