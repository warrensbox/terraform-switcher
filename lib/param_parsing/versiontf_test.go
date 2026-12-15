//nolint:revive // FIXME: don't use an underscore in package name
package param_parsing

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/warrensbox/terraform-switcher/lib"
)

func TestGetVersionFromVersionsTF_matches_version(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	var params Params
	var getVerErr error
	params = initParams(params)
	params.ChDirPath = "../../test-data/integration-tests/test_versiontf"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, getVerErr = GetVersionFromVersionsTF(params)
	if getVerErr != nil {
		t.Errorf("Error getting version from Terraform module: %v", getVerErr)
	}
	v1, v1Err := version.NewVersion("1.0.5")
	if v1Err != nil {
		t.Errorf("Error parsing v1 version: %v", v1Err)
	}
	actualVersion, actualVersionErr := version.NewVersion(params.Version)
	if actualVersionErr != nil {
		t.Errorf("Error parsing actualVersion version: %v", actualVersionErr)
	}
	if !actualVersion.Equal(v1) {
		t.Errorf("Determined version is not 1.0.5, but %s", params.Version)
	}
}

func TestGetVersionFromVersionsTF_matches_version_opentofu(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	var params Params
	var getVerErr error
	params = initParams(params)
	params.ChDirPath = "../../test-data/integration-tests/test_versiontf_opentofu"
	params.Product = "opentofu"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, getVerErr = GetVersionFromVersionsTF(params)
	if getVerErr != nil {
		t.Errorf("Error getting version from OpenTofu module: %v", getVerErr)
	}
	v1, v1Err := version.NewVersion("1.11.4")
	if v1Err != nil {
		t.Errorf("Error parsing v1 version: %v", v1Err)
	}
	actualVersion, actualVersionErr := version.NewVersion(params.Version)
	if actualVersionErr != nil {
		t.Errorf("Error parsing actualVersion version: %v", actualVersionErr)
	}
	if !actualVersion.Equal(v1) {
		t.Errorf("Determined version is not 1.11.4, but %s", params.Version)
	}
}

func TestGetVersionFromVersionsTF_impossible_constraints(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	var params Params
	params = initParams(params)
	params.ChDirPath = "../../test-data/skip-integration-tests/test_versiontf_non_matching_constraints"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromVersionsTF(params)
	expectedError := "Did not find version matching constraint: ~> 1.0.0, =1.0.5, <= 1.0.4"
	if err == nil {
		t.Errorf("Expected error '%s', got nil", expectedError)
	} else {
		if err.Error() == expectedError {
			t.Logf("Got expected error '%s'", err)
		} else {
			t.Errorf("Got unexpected error '%s'", err)
		}
	}
}

func TestGetVersionFromVersionsTF_erroneous_file(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	var params Params
	params = initParams(params)
	params.ChDirPath = "../../test-data/skip-integration-tests/test_versiontf_error"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromVersionsTF(params)
	if err == nil {
		t.Error("Expected error got nil")
	} else {
		expected := "malformed constraint: ~527> 1.0.0"
		if fmt.Sprint(err) != expected {
			t.Errorf("Expected error %q, got %q", expected, err)
		}
	}
}

func TestGetVersionFromVersionsTF_non_existent_constraint(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	var params Params
	params = initParams(params)
	params.ChDirPath = "../../test-data/skip-integration-tests/test_versiontf_non_existent"
	params.Product = "terraform"
	setupProductParam(&params)
	params.MirrorURL = params.ProductEntity.GetDefaultMirrorUrl()
	params, err := GetVersionFromVersionsTF(params)
	if err == nil {
		t.Error("Expected error got nil")
	} else {
		expected := "Did not find version matching constraint: > 99999.0.0"
		if fmt.Sprint(err) != expected {
			t.Errorf("Expected error %q, got %q", expected, err)
		}
	}
}

func TestGetVersionFromVersionsTF_exact_installed_version_skips_list_fetch(t *testing.T) {
	logger = lib.InitLogger("DEBUG")
	tests := []struct {
		name        string
		constraint  string
		installed   bool
		wantVersion string
		wantFetches int32
	}{
		{"exact version installed", "1.17.2", true, "1.17.2", 0},
		{"exact version with operator installed", "= 1.17.2", true, "1.17.2", 0},
		{"exact version not installed", "1.17.2", false, "1.17.2", 1},
		{"range constraint installed", "~> 1.17.0", true, "1.17.3", 1},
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
			versionsTF := fmt.Sprintf("terraform {\n  required_version = %q\n}\n", tt.constraint)
			if err := os.WriteFile(filepath.Join(moduleDir, "versions.tf"), []byte(versionsTF), 0o600); err != nil {
				t.Fatalf("Could not write versions.tf: %v", err)
			}
			installPath := t.TempDir()
			if tt.installed {
				for _, v := range []string{"1.17.2", "1.17.3"} {
					binPath := lib.ConvertExecutableExt(filepath.Join(installPath, lib.InstallDir, "terraform_"+v))
					if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
						t.Fatalf("Could not create install dir: %v", err)
					}
					if err := os.WriteFile(binPath, []byte("fake"), 0o600); err != nil {
						t.Fatalf("Could not write fake binary: %v", err)
					}
				}
			}

			var params Params
			params = initParams(params)
			params.ChDirPath = moduleDir
			params.InstallPath = installPath
			params.Product = "terraform"
			setupProductParam(&params)
			params.MirrorURL = mirror.URL
			params, err := GetVersionFromVersionsTF(params)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if params.Version != tt.wantVersion {
				t.Errorf("Expected version %q, got %q", tt.wantVersion, params.Version)
			}
			if got := fetches.Load(); got != tt.wantFetches {
				t.Errorf("Expected %d version list fetch(es), got %d", tt.wantFetches, got)
			}
		})
	}
}
