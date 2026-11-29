//nolint:revive // FIXME: don't use an underscore in package name
package param_parsing

import (
	"os"
	"reflect"
	"strconv"

	"github.com/warrensbox/terraform-switcher/lib"
)

//nolint:gocyclo
func GetParamsFromEnvironment(params Params, getParamsFromEnvironmentHasErrored bool) (Params, bool) {
	reflectedParams := reflect.ValueOf(&params)
	for _, envVar := range paramMappings {
		description := envVar.description
		env := envVar.env
		param := envVar.param
		ptype := envVar.ptype
		toml := envVar.toml

		if len(env) == 0 {
			if !getParamsFromEnvironmentHasErrored {
				logger.Warnf("Internal error: environment variable name is empty for parameter %q mapping, skipping assignment", param)
			}
			getParamsFromEnvironmentHasErrored = true
			continue
		}
		if len(param) == 0 {
			if !getParamsFromEnvironmentHasErrored {
				logger.Warnf("Internal error: parameter name is empty for environment variable %q mapping, skipping assignment", env)
			}
			getParamsFromEnvironmentHasErrored = true
			continue
		}
		if len(description) == 0 {
			description = param
		}

		paramKey := reflect.Indirect(reflectedParams).FieldByName(param)
		if !paramKey.CanSet() {
			if !getParamsFromEnvironmentHasErrored {
				logger.Warnf("Internal error: parameter %q cannot be set, skipping assignment from environment variable %q", param, env)
			}
			getParamsFromEnvironmentHasErrored = true
			continue
		}

		envVarValue, envVarDefined := os.LookupEnv(env)
		if !envVarDefined {
			// Skip unset environment variables, as they are not required to be set
			continue
		} else if envVarValue == "" {
			logger.Fatalf("Environment variable %q must not be empty when set", env)
		}

		logger.Debugf("%s (%q) from environment variable %q: %q", description, toml, env, envVarValue)

		switch ptype {
		case reflect.Bool:
			// Inherit `gookit/color` lib's behavior: whatever the value is, set it to true
			// E.g. NO_COLOR: https://github.com/gookit/color/blob/master/color.go#L49
			paramKey.SetBool(true)
		case reflect.Int64:
			// Convert string to int64 (base 10, 64-bit size)
			parsedInt, err := strconv.ParseInt(envVarValue, 10, 64)
			if err != nil {
				logger.Fatalf("Failed to parse environment variable %q value %q as integer", env, envVarValue)
			}
			if env == "TF_HTTP_TIMEOUT" && !lib.IsValidHTTPTimeoutValue(parsedInt) {
				logger.Fatalf("Environment variable %q value %q must be a non-negative valid integer", env, envVarValue)
			}
			paramKey.SetInt(parsedInt)
		case reflect.String:
			paramKey.SetString(envVarValue)
		default:
			if !getParamsFromEnvironmentHasErrored {
				logger.Warnf(
					"Internal error: unhandled switch case for \"%T\" type of %q parameter (env var %q)",
					ptype, param, toml,
				)
			}
			getParamsFromEnvironmentHasErrored = true
			continue
		}
	}
	return params, getParamsFromEnvironmentHasErrored
}
