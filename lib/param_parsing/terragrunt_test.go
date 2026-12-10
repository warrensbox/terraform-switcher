//nolint:revive // FIXME: don't use an underscore in package name
package param_parsing

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/warrensbox/terraform-switcher/lib"
)

// Test is expected to pick up `terragrunt.hcl` file
func TestGetVersionFromTerragrunt(t *testing.T) {
	var params Params
	logger = lib.InitLogger("DEBUG")
	params = initParams(params)
	params.ChDirPath = "../../test-data/integration-tests/test_terragrunt_hcl"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	v1, v1Err := version.NewVersion("0.13")
	if v1Err != nil {
		t.Fatalf("Error parsing v1 version: %v", v1Err)
	}
	v2, v2Err := version.NewVersion("0.14")
	if v2Err != nil {
		t.Fatalf("Error parsing v2 version: %v", v2Err)
	}
	actualVersion, actualVersionErr := version.NewVersion(params.Version)
	if actualVersionErr != nil {
		t.Fatalf("Error parsing actualVersion version: %v", actualVersionErr)
	}
	t.Logf("Testing whether %q is >= %q and < %q", actualVersion, v1, v2)
	if !actualVersion.GreaterThanOrEqual(v1) || !actualVersion.LessThan(v2) {
		t.Fatalf("Determined version is not between %q and %q", v1, v2)
	}
	t.Logf("The %q is >= %q and < %q (expected)", actualVersion, v1, v2)
}

// Test is expected to pick up `root.hcl` file
func TestGetVersionFromTerragrunt_root_hcl(t *testing.T) {
	var params Params
	logger = lib.InitLogger("DEBUG")
	params = initParams(params)
	params.ChDirPath = "../../test-data/integration-tests/test_terragrunt_root_hcl"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	v1, v1Err := version.NewVersion("0.13")
	if v1Err != nil {
		t.Fatalf("Error parsing v1 version: %v", v1Err)
	}
	v2, v2Err := version.NewVersion("0.14")
	if v2Err != nil {
		t.Fatalf("Error parsing v2 version: %v", v2Err)
	}
	actualVersion, actualVersionErr := version.NewVersion(params.Version)
	if actualVersionErr != nil {
		t.Fatalf("Error parsing actualVersion version: %v", actualVersionErr)
	}
	t.Logf("Testing whether %q is >= %q and < %q", actualVersion, v1, v2)
	if !actualVersion.GreaterThanOrEqual(v1) || !actualVersion.LessThan(v2) {
		t.Fatalf("Determined version is not between %q and %q", v1, v2)
	}
	t.Logf("The %q is >= %q and < %q (expected)", actualVersion, v1, v2)
}

// Test is expected to pick up custom file, specified via env var
func TestGetVersionFromTerragrunt_with_env_var(t *testing.T) {
	var params Params
	logger = lib.InitLogger("DEBUG")
	os.Setenv("TF_TERRAGRUNT_CONFIG_FILE_NAME", "custom.hcl")
	params = initParams(params)
	params.ChDirPath = "../../test-data/integration-tests/test_terragrunt_hcl"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	v1, v1Err := version.NewVersion("1.12")
	if v1Err != nil {
		t.Fatalf("Error parsing v1 version: %v", v1Err)
	}
	v2, v2Err := version.NewVersion("1.13")
	if v2Err != nil {
		t.Fatalf("Error parsing v2 version: %v", v2Err)
	}
	actualVersion, actualVersionErr := version.NewVersion(params.Version)
	if actualVersionErr != nil {
		t.Fatalf("Error parsing actualVersion version: %v", actualVersionErr)
	}
	t.Logf("Testing whether %q is >= %q and < %q", actualVersion, v1, v2)
	if !actualVersion.GreaterThanOrEqual(v1) || !actualVersion.LessThan(v2) {
		t.Fatalf("Determined version is not between %q and %q", v1, v2)
	}
	t.Logf("The %q is >= %q and < %q (expected)", actualVersion, v1, v2)
	os.Unsetenv("TF_TERRAGRUNT_CONFIG_FILE_NAME")
}

// Test is expected to pick up `terragrunt.hcl` file because
// the one specified via env var does not exist
func TestGetVersionFromTerragrunt_with_env_var_non_existing_file(t *testing.T) {
	var params Params
	logger = lib.InitLogger("TRACE")
	os.Setenv("TF_TERRAGRUNT_CONFIG_FILE_NAME", "nonexisting_file.hcl")
	params = initParams(params)
	params.ChDirPath = "../../test-data/integration-tests/test_terragrunt_hcl"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	v1, v1Err := version.NewVersion("0.13")
	if v1Err != nil {
		t.Fatalf("Error parsing v1 version: %v", v1Err)
	}
	v2, v2Err := version.NewVersion("0.14")
	if v2Err != nil {
		t.Fatalf("Error parsing v2 version: %v", v2Err)
	}
	actualVersion, actualVersionErr := version.NewVersion(params.Version)
	if actualVersionErr != nil {
		t.Fatalf("Error parsing actualVersion version: %v", actualVersionErr)
	}
	t.Logf("Testing whether %q is >= %q and < %q", actualVersion, v1, v2)
	if !actualVersion.GreaterThanOrEqual(v1) || !actualVersion.LessThan(v2) {
		t.Fatalf("Determined version is not between %q and %q", v1, v2)
	}
	t.Logf("The %q is >= %q and < %q (expected)", actualVersion, v1, v2)
	os.Unsetenv("TF_TERRAGRUNT_CONFIG_FILE_NAME")
}

func TestGetVersionTerragrunt_with_no_terragrunt_file(t *testing.T) {
	var params Params
	logger = lib.InitLogger("DEBUG")
	params = initParams(params)
	params.ChDirPath = "../../test-data/skip-integration-tests/test_no_file"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if params.Version != "" {
		t.Fatalf("Version should be empty")
	}
}

func TestGetVersionTerragrunt_with_no_version(t *testing.T) {
	var params Params
	logger = lib.InitLogger("DEBUG")
	params = initParams(params)
	params.ChDirPath = "../../test-data/skip-integration-tests/test_terragrunt_no_version"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if params.Version != "" {
		t.Fatalf("Version should be empty")
	}
}

func TestGetVersionFromTerragrunt_erroneous_file(t *testing.T) {
	var params Params
	logger = lib.InitLogger("DEBUG")
	params = initParams(params)
	params.ChDirPath = "../../test-data/skip-integration-tests/test_terragrunt_error_hcl"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromTerragrunt(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	expected := ""
	if params.Version != expected {
		t.Fatalf("Expected version %q, got %q", expected, params.Version)
	}
}

func TestGetVersionFromTerragrunt_exact_installed_version_skips_list_fetch(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	tests := []struct {
		name        string
		installed   bool
		wantFetches int32
	}{
		{"exact version installed", true, 0},
		{"exact version not installed", false, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fetches atomic.Int32
			mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fetches.Add(1)
				if _, err := w.Write([]byte(`<a href="/terraform/1.17.3/">terraform_1.17.3</a><a href="/terraform/1.17.2/">terraform_1.17.2</a>`)); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
			}))
			defer mirror.Close()

			moduleDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(moduleDir, "terragrunt.hcl"), []byte("terraform_version_constraint = \"= 1.17.2\"\n"), 0o600); err != nil {
				t.Fatalf("Could not write terragrunt.hcl: %v", err)
			}
			installPath := t.TempDir()
			if tt.installed {
				binPath := lib.ConvertExecutableExt(filepath.Join(installPath, lib.InstallDir, "terraform_1.17.2"))
				if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
					t.Fatalf("Could not create install dir: %v", err)
				}
				if err := os.WriteFile(binPath, []byte("fake"), 0o600); err != nil {
					t.Fatalf("Could not write fake binary: %v", err)
				}
			}

			var params Params
			params = initParams(params)
			params.ChDirPath = moduleDir
			params.InstallPath = installPath
			params.Product = "terraform"
			setupProductParam(&params)
			params.MirrorURL = mirror.URL
			params, err := GetVersionFromTerragrunt(params)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if params.Version != "1.17.2" {
				t.Errorf("Expected version %q, got %q", "1.17.2", params.Version)
			}
			if got := fetches.Load(); got != tt.wantFetches {
				t.Errorf("Expected %d version list fetch(es), got %d", tt.wantFetches, got)
			}
		})
	}
}
