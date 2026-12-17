//nolint:revive // FIXME: don't use an underscore in package name
package param_parsing

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/zclconf/go-cty/cty"

	"github.com/warrensbox/terraform-switcher/lib"
)

// Order of precedence for Terragrunt file names: first has highest precedence
var terragruntFileNames = []string{"terragrunt.hcl", "root.hcl"}

const (
	paramTypeTerragrunt                = "Terragrunt"
	terragruntConfigEnvVarName         = "TF_TERRAGRUNT_CONFIG_FILE_NAME"
	terraformVersionConstraintAttrName = "terraform_version_constraint"
)

// Only the attribute we care about is declared, everything else in the Terragrunt
// configuration (other attributes, blocks) is ignored by `PartialContent`
var terragruntBodySchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: terraformVersionConstraintAttrName},
	},
}

// getTerraformVersionConstraintFromTerragrunt returns the value of the top-level
// `terraform_version_constraint` attribute, or an empty string if it is absent.
// Diagnostics are returned when the attribute cannot be evaluated to a known string.
func getTerraformVersionConstraintFromTerragrunt(body hcl.Body) (string, hcl.Diagnostics) {
	content, _, diags := body.PartialContent(terragruntBodySchema)
	if diags.HasErrors() {
		return "", diags
	}

	attr, exists := content.Attributes[terraformVersionConstraintAttrName]
	if !exists {
		return "", nil
	}

	val, valDiags := attr.Expr.Value(nil)
	if valDiags.HasErrors() {
		return "", valDiags
	}

	if !val.IsKnown() || val.IsNull() || !val.Type().Equals(cty.String) {
		return "", hcl.Diagnostics{{
			Severity: hcl.DiagError,
			Summary:  "Invalid attribute value",
			Detail:   fmt.Sprintf("The %q attribute must be a known string value.", terraformVersionConstraintAttrName),
			Subject:  attr.Expr.Range().Ptr(),
		}}
	}

	return val.AsString(), nil
}

func terragruntFileNamesNew() []string {
	terragruntFileNamesNew := terragruntFileNames

	// Allow custom Terragrunt file name via env var
	if terragruntFileName := os.Getenv(terragruntConfigEnvVarName); terragruntFileName != "" {
		logger.Infof("Found %q env var: %q", terragruntConfigEnvVarName, terragruntFileName)

		// Take only the base name of the value to avoid path injection
		terragruntFileNameBase := filepath.Base(terragruntFileName)
		if terragruntFileNameBase != terragruntFileName {
			logger.Warnf("Stripping path from %q -> %q", terragruntFileName, terragruntFileNameBase)
			terragruntFileName = terragruntFileNameBase
		}

		// Prepend to the list to make custom file have highest precedence if it exists
		logger.Debugf("Prepending %q to the list of legit %s configuration files", terragruntFileName, paramTypeTerragrunt)
		terragruntFileNamesNew = append([]string{terragruntFileName}, terragruntFileNamesNew...)
	}

	// Deduplicate while preserving order, `lib.RemoveDuplicateStrings` keeps the first occurrence and drops later ones
	terragruntFileNamesNew = lib.RemoveDuplicateStrings(terragruntFileNamesNew)

	return terragruntFileNamesNew
}

func GetVersionFromTerragrunt(params Params) (Params, error) {
	relPath, errRelPath := lib.GetRelativePath(params.ChDirPath)
	if errRelPath != nil {
		return params, errRelPath
	}

	var terraformVersionConstraint string

	// Iterate over possible Terragrunt files and break on first found version constraint
	for _, terragruntFileName := range terragruntFileNamesNew() {
		filePath := filepath.Join(relPath, terragruntFileName)
		if !lib.IsRegularFile(filePath) {
			if lib.CheckFileExist(filePath) {
				logger.Warnf("Skipping non-regular %s configuration file %q", paramTypeTerragrunt, filePath)
			} else {
				logger.Tracef("Skipping non-existing %s configuration file %q", paramTypeTerragrunt, filePath)
			}
			continue
		}

		logger.Infof("Reading %s configuration from %q", paramTypeTerragrunt, filePath)
		parser := hclparse.NewParser()
		hclFile, diagnostics := parser.ParseHCLFile(filePath)
		if diagnostics.HasErrors() {
			logger.Errorf("Unable to parse %s HCL file %q", paramTypeTerragrunt, filePath)
			continue
		}
		constraint, diagnostics := getTerraformVersionConstraintFromTerragrunt(hclFile.Body)
		// Do not fail execution if the attribute cannot be evaluated (e.g. it references
		// locals or functions, which are not supported here), just skip this file
		if diagnostics.HasErrors() {
			logger.Warnf("Unable to read %q from %s configuration %q: %s", terraformVersionConstraintAttrName, paramTypeTerragrunt, filePath, diagnostics.Error())
			continue
		}

		if constraint != "" {
			terraformVersionConstraint = constraint
			params.VersionRequirement = constraint
			logger.Debugf("Version requirement from %s configuration at %q: %q", paramTypeTerragrunt, filePath, params.VersionRequirement)
			break
		}

		logger.Debugf("No terraform version constraint found in %s configuration at %q", paramTypeTerragrunt, filePath)
	}

	// No version constraint found in any Terragrunt file, return as is
	if terraformVersionConstraint == "" {
		return params, nil
	}

	// Resolve version from the found version constraint, if version match arg was not supplied
	if params.MatchVersionRequirement == "" {
		version, err := lib.GetSemver(params.ProductEntity, params.VersionRequirement, params.MirrorURL)
		if err != nil {
			return params, fmt.Errorf("no version found matching %q", params.VersionRequirement)
		}
		params.Version = version
		logger.Debugf("Using version from %s configuration: %q", paramTypeTerragrunt, params.Version)
	}

	return params, nil
}
