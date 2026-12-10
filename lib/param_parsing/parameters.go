//nolint:revive // FIXME: don't use an underscore in package name
package param_parsing

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"time"

	"github.com/gookit/slog"
	semver "github.com/hashicorp/go-version"
	"github.com/pborman/getopt/v2"
	"github.com/warrensbox/terraform-switcher/lib"
)

type Params struct {
	Arch                    string
	ChDirPath               string
	CustomBinaryPath        string
	DefaultVersion          string
	DryRun                  bool
	ForceColor              bool
	HelpFlag                bool
	HTTPTimeout             int64
	InstallPath             string
	LatestFlag              bool
	LatestPre               string
	LatestStable            string
	ListAllFlag             bool
	LogLevel                string
	MatchVersionRequirement string
	MirrorURL               string
	MirrorDownloadURL       string
	NoColor                 bool
	ProductEntity           lib.Product
	Product                 string
	ShowLatestFlag          bool
	ShowLatestPre           string
	ShowLatestStable        string
	ShowRequiredFlag        bool
	TomlDir                 string
	Version                 string
	VersionFlag             bool
	VersionRequirement      string

	// versionFromCLI is set when a version is given as the single positional
	// command line argument. That version takes highest precedence, so version
	// constraints found in config files don't need to be resolved against the
	// list of available versions (which requires a request to the mirror).
	versionFromCLI bool

	// versionSource names the lower precedence source (TOML config, env var,
	// `.tfswitchrc` or `.terraform-version`) that set Version. It is empty when
	// Version was not set by any of these or was resolved from a version
	// constraint. See `pinnedVersionSatisfies()`.
	versionSource string
}

// This is used to automatically instantiate Environment variables and TOML keys
var paramMappings = []struct {
	description string
	env         string
	param       string
	ptype       reflect.Kind
	toml        string
}{
	{param: "Arch", ptype: reflect.String, env: "TF_ARCH", toml: "arch", description: "CPU architecture"},
	{param: "CustomBinaryPath", ptype: reflect.String, env: "TF_BINARY_PATH", toml: "bin", description: "Custom binary path"},
	{param: "DefaultVersion", ptype: reflect.String, env: "TF_DEFAULT_VERSION", toml: "default-version", description: "Default version"},
	{param: "ForceColor", ptype: reflect.Bool, env: "FORCE_COLOR", toml: "force-color", description: "Force color output if terminal supports it"},
	{param: "HTTPTimeout", ptype: reflect.Int64, env: "TF_HTTP_TIMEOUT", toml: "http-timeout", description: "HTTP client timeout in seconds"},
	{param: "InstallPath", ptype: reflect.String, env: "TF_INSTALL_PATH", toml: "install", description: "Custom install path"},
	{param: "LogLevel", ptype: reflect.String, env: "TF_LOG_LEVEL", toml: "log-level", description: "Log level"},
	{param: "NoColor", ptype: reflect.Bool, env: "NO_COLOR", toml: "no-color", description: "Disable color output"},
	{param: "Product", ptype: reflect.String, env: "TF_PRODUCT", toml: "product", description: "Product"},
	{param: "Version", ptype: reflect.String, env: "TF_VERSION", toml: "version", description: "Version"},
}

var logger *slog.Logger

func GetParameters() Params {
	var params Params
	params = initParams(params)
	params = populateParams(params)
	return params
}

func setupProductParam(params *Params) {
	// Set defaults based on product
	// This must be performed after TOML file, to obtain product.
	// But the mirror URL, if set to default product URL,
	// is used by some of the version getter methods, to
	// obtain list of versions.
	product := lib.GetProductById(params.Product)
	if product == nil {
		logger.Fatalf("Invalid \"product\" configuration value: %q", params.Product)
	} else { // Use else as there is a warning that params maybe nil, as it does not see Fatalf as a break condition
		if params.MirrorURL == "" {
			params.MirrorURL = product.GetDefaultMirrorUrl()
			logger.Debugf("Default mirror URL: %q", params.MirrorURL)
		}

		if params.MirrorDownloadURL == "" {
			params.MirrorDownloadURL = product.GetDefaultDownloadMirrorURL()
			logger.Debugf("Default download URL: %q", params.MirrorDownloadURL)
		}

		// Set default bin directory, if not configured
		if params.CustomBinaryPath == "" {
			if runtime.GOOS == "windows" {
				params.CustomBinaryPath = filepath.Join(lib.GetHomeDirectory(), "bin", lib.ConvertExecutableExt(product.GetExecutableName()))
			} else {
				params.CustomBinaryPath = filepath.Join("/usr/local/bin", product.GetExecutableName())
			}
		}
		params.ProductEntity = product
	}
}

//nolint:gocyclo
func populateParams(params Params) Params {
	var productIds []string
	var defaultMirrors []string
	var defaultMirrorsDownload []string
	for _, product := range lib.GetAllProducts() {
		productIds = append(productIds, product.GetId())
		defaultMirrors = append(defaultMirrors, fmt.Sprintf("%s: %s", product.GetName(), product.GetDefaultMirrorUrl()))
		defaultMirrorsDownload = append(defaultMirrorsDownload, fmt.Sprintf("%s: %s", product.GetName(), product.GetDefaultDownloadMirrorURL()))
	}

	// String params
	getopt.FlagLong(&params.Arch, "arch", 'A', "Override CPU architecture type for downloaded binary. Ex: `tfswitch --arch amd64` will attempt to download the amd64 version of the binary. Default:", "ARCH")
	getopt.FlagLong(&params.ChDirPath, "chdir", 'c', "Switch to a different working directory before executing the given command. Ex: `tfswitch --chdir terraform_project` will run tfswitch in the `terraform_project` directory. Default:", "DIR")
	getopt.FlagLong(&params.CustomBinaryPath, "bin", 'b', fmt.Sprintf("Custom binary path. Ex: `tfswitch -b %s`", lib.ConvertExecutableExt("/Users/username/bin/terraform")), "PATH")
	getopt.FlagLong(&params.DefaultVersion, "default", 'd', "Default to this version in case no other versions could be detected. Ex: `tfswitch --default 1.2.4`", "VERSION")
	getopt.FlagLong(&params.MatchVersionRequirement, "match-version-requirement", 'n', "Check if the requested version matches the requirement mandated by the configuration (env var, module version constraint, config files). Exit successfully if it does (or if there's no requirement found), otherwise exit with a code of `2` (code of `1` denotes a general error).", "VERSION")
	getopt.FlagLong(&params.InstallPath, "install", 'i', fmt.Sprintf("Custom install path. Ex: `tfswitch -i /Users/username`. The binaries will be in the sub installDir directory e.g. `/Users/username/%s`. Default:", lib.InstallDir), "PATH")
	getopt.FlagLong(&params.LatestPre, "latest-pre", 'p', "Latest pre-release implicit version. Ex: `tfswitch --latest-pre 0.13` downloads 0.13.0-rc1 (latest).", "VERSION")
	getopt.FlagLong(&params.LatestStable, "latest-stable", 's', "Latest implicit version based on a constraint. Ex: `tfswitch --latest-stable 0.13.0` downloads 0.13.7 and 0.13 downloads 0.15.5 (latest).", "VERSION")
	getopt.FlagLong(&params.LogLevel, "log-level", 'g', fmt.Sprintf("Set tfswitch logging level. One of (in the order of increasing level of verbosity): %s. Use `OFF` to disable (suppress) logging. Default:", strings.Join(lib.LogLevels(), ", ")), "LEVEL")
	getopt.FlagLong(&params.MirrorURL, "mirror", 'm', fmt.Sprintf("Install from a remote API other than the default.\nDefault (based on value of `--product`):\n  - %s", strings.Join(defaultMirrors, "\n  - ")), "URL")
	getopt.FlagLong(&params.MirrorDownloadURL, "mirror-download", 'M', fmt.Sprintf("Download artifacts from a URL other than the default.\nDefault (based on value of `--product`):\n  - %s", strings.Join(defaultMirrorsDownload, "\n  - ")), "URL")
	getopt.FlagLong(&params.ShowLatestPre, "show-latest-pre", 'P', "Show latest pre-release implicit version. Ex: `tfswitch --show-latest-pre 0.13` prints 0.13.0-rc1 (latest).", "VERSION")
	getopt.FlagLong(&params.ShowLatestStable, "show-latest-stable", 'S', "Show latest implicit version. Ex: `tfswitch --show-latest-stable 0.13` prints 0.13.7 (latest).", "VERSION")
	getopt.FlagLong(&params.Product, "product", 't', fmt.Sprintf("Specify which product to use. Ex: `tfswitch --product opentofu` will install OpenTofu. Options: %s. Default:", strings.Join(productIds, ", ")), "PRODUCT")

	// Bool params
	getopt.FlagLong(&params.DryRun, "dry-run", 'r', "Only show what tfswitch would do. Don't download anything.", "BOOL")
	getopt.FlagLong(&params.ForceColor, "force-color", 'K', "Force color output if terminal supports it.", "BOOL")
	getopt.FlagLong(&params.HelpFlag, "help", 'h', "Display help message.", "BOOL")
	getopt.FlagLong(&params.LatestFlag, "latest", 'u', "Get latest stable version.", "BOOL")
	getopt.FlagLong(&params.ListAllFlag, "list-all", 'l', "List all versions of product (see `--product`), including Beta and RC versions.", "BOOL")
	getopt.FlagLong(&params.NoColor, "no-color", 'k', "Disable color output. Useful for piping output to a file or when the terminal does not support colors.", "BOOL")
	getopt.FlagLong(&params.ShowLatestFlag, "show-latest", 'U', "Show latest stable version.", "BOOL")
	getopt.FlagLong(&params.ShowRequiredFlag, "show-required", 'R', "Show required (or explicitly requested) version. Defaults to latest version if no constraints found.", "BOOL")
	getopt.FlagLong(&params.VersionFlag, "version", 'v', "Display the version of tfswitch.", "BOOL")

	// Int params
	getopt.FlagLong(&params.HTTPTimeout, "http-timeout", 'T', "Set HTTP client timeout in seconds. Default:", "SECONDS")

	// Parse the command line parameters to fetch stuff like chdir
	getopt.Parse()
	cliHTTPTimeout, cliHTTPTimeoutSet := params.HTTPTimeout, getopt.IsSet("http-timeout")

	isNotShortRun := !params.VersionFlag && !params.HelpFlag

	// Version provided on command line as arg overrides any version resolved from config files (see below)
	params.versionFromCLI = isNotShortRun && len(getopt.Args()) == 1

	if isNotShortRun {
		if params.ForceColor && params.NoColor {
			os.Setenv("NO_COLOR", "true") // Prefer no color in this case
			logger = lib.InitLogger(params.LogLevel)
			logger.Fatal("(init) Cannot force color and disable color at the same time. Please choose either of them.")
		}

		if params.ForceColor {
			os.Setenv("FORCE_COLOR", "true")
		} else if params.NoColor {
			os.Setenv("NO_COLOR", "true")
		}

		oldForceColor := params.ForceColor
		oldNoColor := params.NoColor

		oldLogLevel := params.LogLevel
		logger = lib.InitLogger(params.LogLevel)

		var err error
		// Read configuration files
		// TOML from Homedir
		if tomlFileExists(params) {
			version := params.Version
			params, err = getParamsTOML(params)
			if err != nil {
				logger.Fatalf("Failed to obtain settings from TOML config in home directory: %v", err)
			}
			params.trackVersionSource(version, tfSwitchTOMLFileName)

			if params.ForceColor && params.NoColor {
				logger.Fatal("(toml) Cannot force color and disable color at the same time. Please choose either of them.")
			}

			if !oldForceColor && params.ForceColor {
				os.Setenv("FORCE_COLOR", "true")
			} else if !oldNoColor && params.NoColor {
				os.Setenv("NO_COLOR", "true")
			}
			// Re-init logger
			logger = lib.InitLogger(params.LogLevel)

			// Update assignment in case values changed by TOML
			oldForceColor = params.ForceColor
			oldNoColor = params.NoColor
		}

		// First pass to obtain environment variables to override product
		version := params.Version
		params = GetParamsFromEnvironment(params)
		params.trackVersionSource(version, "TF_VERSION environment variable")

		if cliHTTPTimeoutSet {
			params.HTTPTimeout = cliHTTPTimeout
		}
		if !lib.IsValidHTTPTimeoutValue(params.HTTPTimeout) {
			logger.Fatalf("HTTP timeout value must be a non-negative valid integer (got \"%d\")", params.HTTPTimeout)
		}

		valHTTPTimeout := "seconds"
		if params.HTTPTimeout == 1 {
			valHTTPTimeout = "second"
		}
		// Set custom HTTP client timeout since `http.Get()` defaults to no timeout
		logger.Debugf("Setting HTTP client timeout to %d %s", params.HTTPTimeout, valHTTPTimeout)
		http.DefaultClient = &http.Client{
			Timeout: time.Duration(params.HTTPTimeout) * time.Second,
		}

		setupProductParam(&params)

		if params.ForceColor && params.NoColor {
			logger.Fatal("(env) Cannot force color and disable color at the same time. Please choose either of them.")
		}

		if !oldForceColor && params.ForceColor {
			os.Setenv("FORCE_COLOR", "true")
		} else if !oldNoColor && params.NoColor {
			os.Setenv("NO_COLOR", "true")
		}
		// Re-init logger
		logger = lib.InitLogger(params.LogLevel)

		// Fail fast if params.ChDirPath (defaults to current dir) is not readable
		if !lib.CheckDirIsReadable(params.ChDirPath) {
			logger.Fatalf("Cannot read working directory: %q", params.ChDirPath)
		}

		if tfSwitchFileExists(params) {
			version = params.Version
			params, err = GetParamsFromTfSwitch(params)
			if err != nil {
				logger.Fatalf("Failed to obtain settings from \".tfswitch\" file: %v", err)
			}
			params.trackVersionSource(version, tfSwitchFileName)
		}

		if terraformVersionFileExists(params) {
			version = params.Version
			params, err = GetParamsFromTerraformVersion(params)
			if err != nil {
				logger.Fatalf("Failed to obtain settings from \".terraform-version\" file: %v", err)
			}
			params.trackVersionSource(version, terraformVersionFileName)
		}

		params, err = GetVersionFromVersionsTF(params)
		if err != nil {
			logger.Fatalf("Failed to obtain settings from Terraform module: %v", err)
		}

		params, err = GetVersionFromTerragrunt(params)
		if err != nil {
			logger.Fatalf("Failed to obtain settings from Terragrunt configuration: %v", err)
		}

		params = GetParamsFromEnvironment(params)

		// Logger config was changed by the config files. Reinitialise.
		if params.LogLevel != oldLogLevel {
			logger = lib.InitLogger(params.LogLevel)
		}
	}

	// Parse again to overwrite anything that might be defined on the command line AND in any config file (CLI always wins)
	getopt.Parse()
	args := getopt.Args()
	if len(args) == 1 && isNotShortRun { // Disregard args if "short" run (version or help)
		/* version provided on command line as arg */
		logger = lib.InitLogger(params.LogLevel)
		logger.Infof("Reading version provided on command line: %s", args[0])
		params.Version = args[0]
		params.VersionRequirement = params.Version // version from cmdline takes highest precedence
	}

	if isNotShortRun {
		if params.DryRun {
			logger.Info("[DRY-RUN] No changes will be made")
		} else {
			logger.Debugf("Resolved dry-run: %t", params.DryRun)
		}

		logger.Debugf("Resolved CPU architecture: %q", params.Arch)
		if params.DefaultVersion != "" {
			logger.Debugf("Resolved fallback version: %q", params.DefaultVersion)
		}
		logger.Debugf("Resolved binary path: %q", params.CustomBinaryPath)
		logger.Debugf("Resolved download URL: %q", params.MirrorDownloadURL)
		logger.Debugf("Resolved force color: %t", params.ForceColor)
		logger.Debugf("Resolved HTTP timeout: %d", params.HTTPTimeout)
		logger.Debugf("Resolved install path: %q", filepath.Join(params.InstallPath, lib.InstallDir))
		logger.Debugf("Resolved install version: %q", params.Version)
		logger.Debugf("Resolved log level: %q", params.LogLevel)
		logger.Debugf("Resolved mirror URL: %q", params.MirrorURL)
		logger.Debugf("Resolved no color: %t", params.NoColor)
		logger.Debugf("Resolved product name: %q", params.Product)
		logger.Debugf("Resolved working directory: %q", params.ChDirPath)
	}

	return params
}

// trackVersionSource records source as the origin of Version if it differs from previous
func (params *Params) trackVersionSource(previous, source string) {
	if params.Version != previous {
		params.versionSource = source
	}
}

// pinnedVersionSatisfies reports whether Version was set to an exact version by a
// lower precedence source (see `versionSource`) and satisfies the given version
// constraint. This is checked locally, without fetching the list of versions.
// Following `hashicorp/go-version` semantics, a pre-release version (e.g. `1.6.0-rc1`)
// only satisfies a constraint that mentions a pre-release with the same base version.
func pinnedVersionSatisfies(params Params, constraint string) bool {
	if params.versionSource == "" || !lib.IsValidVersionFormat(params.Version) {
		return false
	}

	version, err := semver.NewVersion(params.Version)
	if err != nil {
		return false
	}

	constraints, err := semver.NewConstraint(constraint)
	if err != nil {
		return false
	}

	return constraints.Check(version)
}

func initParams(params Params) Params {
	params.Arch = runtime.GOARCH
	params.ChDirPath = lib.GetCurrentDirectory()
	params.CustomBinaryPath = ""
	params.DefaultVersion = lib.DefaultLatest
	params.DryRun = false
	params.ForceColor = false
	params.HelpFlag = false
	params.HTTPTimeout = 300
	params.InstallPath = lib.GetHomeDirectory()
	params.LatestFlag = false
	params.LatestPre = lib.DefaultLatest
	params.LatestStable = lib.DefaultLatest
	params.ListAllFlag = false
	params.LogLevel = "INFO"
	params.MirrorURL = ""
	params.MirrorDownloadURL = ""
	params.NoColor = false
	params.ShowLatestFlag = false
	params.ShowLatestPre = lib.DefaultLatest
	params.ShowLatestStable = lib.DefaultLatest
	params.ShowRequiredFlag = false
	params.TomlDir = lib.GetHomeDirectory()
	params.Version = lib.DefaultLatest
	params.Product = lib.DefaultProductId
	params.VersionFlag = false
	return params
}
