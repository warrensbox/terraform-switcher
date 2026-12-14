<!-- markdownlint-disable MD041 -->

## Environment variables

You can set environment variables for `tfswitch` to override some configurations:

### `FORCE_COLOR`

`tfswitch` defaults to color output if the terminal supports it and if the TTY
is allocated (interactive session).  
`FORCE_COLOR` environment variable can be set to force color output even if the
TTY is **not** allocated (non-interactive session).

- Any non-empty value enables color output.
- Is mutually exclusive with `NO_COLOR` environment variable (see
  [`NO_COLOR`](#no_color)).

### `NO_COLOR`

`tfswitch` defaults to color output if the terminal supports it and if the TTY
is allocated (interactive session).  
`NO_COLOR` environment variable can be set to disable color output forcefully.

- Can be useful in CI/CD pipelines or other non-interactive sessions where ANSI
  color (escape) codes are not desired or are not supported.
- Any non-empty value disables color output.
- Is mutually exclusive with `FORCE_COLOR` environment variable (see
  [`FORCE_COLOR`](#force_color)).

### `TF_ARCH`

`TF_ARCH` environment variable can be set to override default CPU architecture
of downloaded binaries.

- This can be set to any string, though incorrect values will result in
  download failure.
- Suggested values: `amd64`, `arm64`, `386`.
- Check available Arch types at:
  - [Terraform Downloads](https://releases.hashicorp.com/terraform/)
  - [OpenTofu Downloads](https://get.opentofu.org/tofu/)

For example:

```bash
export TF_ARCH="amd64"
tfswitch # Will install binary for amd64 architecture
```

### `TF_BINARY_PATH`

`tfswitch` defaults to install to the `/usr/local/bin/` directory (and falls
back to `$HOME/bin/` otherwise). The target filename is resolved automatically
based on the `product` parameter.  
`TF_BINARY_PATH` environment variable can be set to specify a **full
installation path** (directory + filename). If target directory does not exist,
`tfswitch` falls back to `$HOME/bin/` directory.

For example:

```bash
export TF_BINARY_PATH="$HOME/bin/terraform" # Path to the file
tfswitch # Will install binary as $HOME/bin/terraform
```

### `TF_DEFAULT_VERSION`

`TF_DEFAULT_VERSION` environment variable can be set to the desired product/tool
version that will be used as a fallback version, if not other sources are
found.

For example:

```bash
export TF_DEFAULT_VERSION="0.14.4"
tfswitch # Will automatically switch to terraform version 0.14.4
```

### `TF_INSTALL_PATH`

`tfswitch` defaults to download binaries to the `$HOME/.terraform.versions/`
directory.  
`TF_INSTALL_PATH` environment variable can be set to specify the parent
directory for `.terraform.versions` directory. Current user must have write
permissions to the target directory. If the target directory does not exist,
`tfswitch` will create it.

For example:

```bash
export TF_INSTALL_PATH="/var/cache" # Path to the directory where `.terraform.versions` directory resides
tfswitch # Will download actual binary to /var/cache/.terraform.versions/
```

### `TF_LOG_LEVEL`

`TF_LOG_LEVEL` environment variable can be set to override default log level.

- Supported log levels:
  - `OFF`: Disable (suppress) logging
  - `PANIC`: High severity, unrecoverable errors
  - `FATAL`: Fatal, unrecoverable errors + previous log level
  - `ERROR`: Runtime errors that should definitely be noted + previous log levels
  - `WARN`: Non-critical entries that deserve eyes + previous log levels
  - `INFO`: Default logging level, messages that highlight the progress + previous log levels
  - `NOTICE`: Normal operational entries, but not necessarily noteworthy + previous log levels
  - `DEBUG`: Verbose logging, useful for development + previous log levels
  - `TRACE`: Finer-grained informational events than DEBUG + previous log levels
  - Any other log level value results in a warning message
  <!-- TODO: see `lib/logging.go` for a planned switch to fatal error
  - Any other log level value results in error and `tfswitch` will exit with
    non-zero exit code.
    -->

For example:

```bash
export TF_LOG_LEVEL="DEBUG"
tfswitch # Will output debug logs
```

### `TF_MIRROR`

`TF_MIRROR` environment variable can be set to the URL of a custom mirror to
fetch the list of available versions from.

This is the same as the `-m`/`--mirror` command line parameter. See [Use custom
mirror](commandline.md#use-custom-mirror) for the requirements to the mirror.

For example:

```bash
export TF_MIRROR="https://example.jfrog.io/artifactory/terraform/versions.json"
tfswitch # Will fetch the list of available versions from the custom mirror
```

**NOTE**: `TF_MIRROR` does not change where the binaries are downloaded from.
Set [`TF_MIRROR_DOWNLOAD`](#tf_mirror_download) for that.

### `TF_MIRROR_DOWNLOAD`

`TF_MIRROR_DOWNLOAD` environment variable can be set to the URL of a custom
mirror to download the binaries from.

This is the same as the `-M`/`--mirror-download` command line parameter. See
[Use custom mirror](commandline.md#use-custom-mirror) for the requirements to
the mirror.

For example:

```bash
export TF_MIRROR_DOWNLOAD="https://example.jfrog.io/artifactory/downloads/terraform"
tfswitch # Will download binaries from the custom mirror
```

### `TF_PRODUCT`

`TF_PRODUCT` environment variable can be set to the desired product/tool.

This can either be set to:

- `terraform`
- `opentofu`

For example:

```bash
export TF_PRODUCT="opentofu"
tfswitch # Will install opentofu instead of terraform
```

### `TF_TERRAGRUNT_CONFIG_FILE_NAME`

`TF_TERRAGRUNT_CONFIG_FILE_NAME` environment variable can be set to the custom
Terragrunt config filename.  
When looking up `terraform_version_constraint` parameter, custom Terragrunt
config file takes precedence over default `terragrunt.hcl` file, which in its
turn takes precedence over `root.hcl` file.

For more information, see [Migrating from root
terragrunt.hcl](https://terragrunt.gruntwork.io/docs/migrate/migrating-from-root-terragrunt-hcl).

> To simplify Terragrunt usage and make it more clear what the root
> configuration is, it is now recommended that users rename the root
> `terragrunt.hcl` file to something else (e.g. `root.hcl`).

For example:

```bash
export TF_TERRAGRUNT_CONFIG_FILE_NAME="tgconfig.hcl"
tfswitch # Will look up `terraform_version_constraint` from `tgconfig.hcl` file
```

### `TF_VERSION`

`TF_VERSION` environment variable can be set to the desired product/tool version.

For example:

```bash
export TF_VERSION="0.14.4"
tfswitch # Will automatically switch to terraform version 0.14.4
```

### `TF_HTTP_TIMEOUT`

`TF_HTTP_TIMEOUT` environment variable can be set to override the default
timeout for HTTP requests, in seconds.

Default value is 300 seconds.

For example:

```bash
export TF_HTTP_TIMEOUT="600"
tfswitch # Will set HTTP timeout to 600 seconds
```

**NOTE**: Setting `TF_HTTP_TIMEOUT` to `0` disables this overall request
timeout; it does not make requests fail instantly. A request to a server that
accepts the connection but then stops responding will wait indefinitely.
Establishing the connection is still limited by Go's built-in connect
(30 seconds) and TLS handshake (10 seconds) timeouts, which this setting does
not control.
