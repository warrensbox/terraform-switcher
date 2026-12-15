package lib_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/warrensbox/terraform-switcher/lib"
)

var versionsRaw = []string{
	"1.1",
	"1.2.1",
	"1.2.2",
	"1.2.3",
	"1.3",
	"1.1.4",
	"0.7.1",
	"1.4-beta",
	"1.4",
	"2",
}

// TestSemverParser1 : Test to see if SemVerParser parses valid version
// Test version 1.1
func TestSemverParserCase1(t *testing.T) {
	tfconstraint := "1.1"
	tfversion, semVerErr := lib.SemVerParser(&tfconstraint, versionsRaw)
	if semVerErr != nil {
		t.Errorf("Error parsing version %q: %v", tfconstraint, semVerErr)
	}
	expected := "1.1.0"
	if tfversion == expected {
		t.Logf("Version %q exists in list [expected]", expected)
	} else {
		t.Logf("Version %q does not exist in list [unexpected]", tfconstraint)
		t.Errorf("This is unexpected. Parsing failed. Expected: %q", expected)
	}
}

// TestSemverParserCase2 : Test to see if SemVerParser parses valid version
// Test version ~> 1.1 should return  1.1.4
func TestSemverParserCase2(t *testing.T) {
	tfconstraint := "~> 1.1.0"
	tfversion, semVerErr := lib.SemVerParser(&tfconstraint, versionsRaw)
	if semVerErr != nil {
		t.Errorf("Error parsing version %q: %v", tfconstraint, semVerErr)
	}
	expected := "1.1.4"
	if tfversion == expected {
		t.Logf("Version %q exist in list [expected]", expected)
	} else {
		t.Logf("Version %q does not exist in list [unexpected]", tfconstraint)
		t.Errorf("This is unexpected. Parsing failed. Expected: %q", expected)
	}
}

// TestSemverParserCase3 : Test to see if SemVerParser parses valid version
// Test version ~> 1.1 should return  1.1.4
func TestSemverParserCase3(t *testing.T) {
	tfconstraint := "~> 1.A.0"
	_, err := lib.SemVerParser(&tfconstraint, versionsRaw)
	if err != nil {
		t.Logf("This test is supposed to error on %q [expected]", tfconstraint)
	} else {
		t.Errorf("This test is supposed to error on %q but passed [unexpected]", tfconstraint)
	}
}

// TestSemverParserCase4 : Test to see if SemVerParser parses valid version
// Test version ~> >= 1.0, < 1.4 should return  1.3.0
func TestSemverParserCase4(t *testing.T) {
	tfconstraint := ">= 1.0, < 1.4"
	tfversion, semVerErr := lib.SemVerParser(&tfconstraint, versionsRaw)
	if semVerErr != nil {
		t.Errorf("Error parsing version %q: %v", tfconstraint, semVerErr)
	}
	expected := "1.3.0"
	if tfversion == expected {
		t.Logf("Version %q exist in list [expected]", expected)
	} else {
		t.Logf("Version %q does not exist in list [unexpected]", tfconstraint)
		t.Errorf("This is unexpected. Parsing failed. Expected: %q", expected)
	}
}

// TestSemverParserCase5 : Test to see if SemVerParser parses valid version
// Test version ~> >= 1.0 should return  2.0.0
func TestSemverParserCase5(t *testing.T) {
	tfconstraint := ">= 1.0"
	tfversion, semVerErr := lib.SemVerParser(&tfconstraint, versionsRaw)
	if semVerErr != nil {
		t.Errorf("Error parsing version %q: %v", tfconstraint, semVerErr)
	}
	expected := "2.0.0"
	if tfversion == expected {
		t.Logf("Version %q exist in list [expected]", expected)
	} else {
		t.Logf("Version %q does not exist in list [unexpected]", tfconstraint)
		t.Errorf("This is unexpected. Parsing failed. Expected: %q", expected)
	}
}

func TestGetSemverWithInstallPath(t *testing.T) {
	lib.InitLogger("DEBUG")
	tests := []struct {
		name        string
		productID   string
		constraint  string
		installed   []string
		wantVersion string
		wantFetches int32
	}{
		{"exact version installed", "terraform", "1.8.3", []string{"terraform_1.8.3"}, "1.8.3", 0},
		{"exact version with operator installed", "terraform", "=1.8.3", []string{"terraform_1.8.3"}, "1.8.3", 0},
		{"exact version with v prefix installed", "terraform", " v1.8.3 ", []string{"terraform_1.8.3"}, "1.8.3", 0},
		{"exact pre-release installed", "terraform", "1.9.0-rc1", []string{"terraform_1.9.0-rc1"}, "1.9.0-rc1", 0},
		{"exact OpenTofu version installed", "opentofu", "1.8.3", []string{"opentofu_1.8.3"}, "1.8.3", 0},
		{"exact version not installed", "terraform", "1.8.3", []string{"terraform_1.8.4"}, "1.8.3", 1},
		{"only other product installed", "opentofu", "1.8.3", []string{"terraform_1.8.3"}, "1.8.3", 1},
		{"minor-only version", "terraform", "1.8", []string{"terraform_1.8.0"}, "1.8.0", 1},
		{"range constraint", "terraform", ">= 1.8.3", []string{"terraform_1.8.3"}, "1.8.4", 1},
		{"multiple constraints", "terraform", "1.8.3, 1.8.3", []string{"terraform_1.8.3"}, "1.8.3", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product := lib.GetProductById(tt.productID)
			var fetches atomic.Int32
			mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fetches.Add(1)
				if _, err := w.Write([]byte(`"/1.9.0-rc1/" "/1.8.4/" "/1.8.3/" "/1.8.0/"`)); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
			}))
			defer mirror.Close()

			installPath := t.TempDir()
			for _, fileName := range tt.installed {
				binPath := lib.ConvertExecutableExt(filepath.Join(installPath, lib.InstallDir, fileName))
				if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
					t.Fatalf("Could not create install dir: %v", err)
				}
				if err := os.WriteFile(binPath, []byte("fake"), 0o600); err != nil {
					t.Fatalf("Could not write fake binary: %v", err)
				}
			}

			got, err := lib.GetSemverWithInstallPath(product, tt.constraint, mirror.URL, installPath)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if got != tt.wantVersion {
				t.Errorf("Expected version %q, got %q", tt.wantVersion, got)
			}
			if n := fetches.Load(); n != tt.wantFetches {
				t.Errorf("Expected %d version list fetch(es), got %d", tt.wantFetches, n)
			}
		})
	}
}
