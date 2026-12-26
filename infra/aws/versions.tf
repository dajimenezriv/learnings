terraform {
  required_version = ">= 1.17"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.0"
    }
  }
}

provider "aws" {
  region = "us-east-1"

  # Development setup
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_requesting_account_id  = true

  # MiniStack serves buckets at <endpoint>/<bucket>, not <bucket>.<endpoint>.
  s3_use_path_style = true

  endpoints {
    secretsmanager = "http://localhost:4566"
    s3             = "http://localhost:4566"
    rds            = "http://localhost:4566"
    cognitoidp     = "http://localhost:4566"
  }
}
