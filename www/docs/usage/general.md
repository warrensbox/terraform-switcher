<!-- markdownlint-disable MD041 -->

## Order of Terraform version definition precedence

| Order | Method                                                                    |
| ----- | ------------------------------------------------------------------------- |
| 1     | `$HOME/.tfswitch.toml` (`version` parameter)                              |
| 2     | `.tfswitchrc` (version as a string)                                       |
| 3     | `.terraform-version` (version as a string)                                |
| 4     | Terraform root module (`required_version` constraint)                     |
| 5     | `terragrunt.hcl` or `root.hcl` (`terraform_version_constraint` parameter) |
| 6     | Environment variable (`TF_VERSION`)                                       |
| 7     | Version provided as command line argument                                 |

With 1 being the **lowest** precedence and 7 — the **highest**  
_(If you disagree with this order of precedence, please open an issue)_

When a version is provided as command line argument, version constraints from
Terraform root module or Terragrunt configuration are not resolved against the
list of available versions, so `tfswitch` doesn't fetch that list from the
mirror only to discard the result (e.g. `tfswitch 1.5.7` works offline if that
version is already installed).
