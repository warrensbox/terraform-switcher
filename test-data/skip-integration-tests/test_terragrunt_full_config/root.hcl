terragrunt_version_constraint = ">= 0.36.2"
terraform_version_constraint  = ">= 0.13, < 0.14"

locals {
  environment = "test"
}

remote_state {
  backend = "local"
  config = {
    path = "terraform.tfstate"
  }
}

inputs = {
  environment = local.environment
}
