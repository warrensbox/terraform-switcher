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

When an exact version is set by a lower precedence method (`$HOME/.tfswitch.toml`,
`.tfswitchrc`, `.terraform-version` or `TF_VERSION`) and it satisfies the
version constraint from Terraform root module or Terragrunt configuration, that
version is kept and the constraint is not resolved against the list of available
versions (e.g. `.terraform-version` with `1.5.7` and `required_version = ">= 1.5"`
installs `1.5.7` and works offline if it is already installed). If the version
does not satisfy the constraint, or is not an exact version (e.g. `1.5` or
`>= 1.5`), the constraint is resolved to the newest matching version as before.
A prerelease version (e.g. `1.6.0-rc1`) only satisfies a constraint that
explicitly mentions a prerelease with the same base version (e.g. `>= 1.6.0-rc1`),
following [`hashicorp/go-version`](https://github.com/hashicorp/go-version) semantics.
