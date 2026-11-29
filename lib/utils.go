//nolint:staticcheck //ST1005: error strings should not be capitalized (staticcheck)
package lib

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/pborman/getopt/v2"
)

// FileExistsAndIsNotDir checks if a file exists and is not a directory before we try using it to prevent further errors
func FileExistsAndIsNotDir(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

func UsageMessage() {
	// Set the display width for getopt usage messages.
	// Measure the same stream we print to (stderr), since stdout and stderr
	// can be redirected independently and may not share a terminal.
	// (getTerminalWidth never returns a value <= getopt.HelpColumn, so no extra clamping needed here)
	getopt.DisplayWidth = getTerminalWidth(os.Stderr)
	getopt.PrintUsage(os.Stderr)
}

// GetRelativePath : get relative path from absolute path
func GetRelativePath(absPath string) (string, error) {
	// Windows is tricky, so don't attempt to derive relative paths there
	if runtime.GOOS == windows {
		return absPath, nil
	}

	curDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("Could not get current working directory: %v", err)
	}

	if !filepath.IsAbs(absPath) {
		absPath, err = filepath.Abs(absPath)
		if err != nil {
			return "", fmt.Errorf("Could not derive absolute path to %q: %v", absPath, err)
		}
	}

	relPath, err := filepath.Rel(curDir, absPath)
	if err != nil {
		return "", fmt.Errorf("Could not derive relative path to %q: %v", absPath, err)
	}

	return relPath, nil
}

// GetAbsolutePath : get absolute path from path
func GetAbsolutePath(path string) (string, error) {
	// Windows is tricky, so skip it
	if runtime.GOOS == windows {
		return path, nil
	}

	if filepath.IsAbs(path) {
		return path, nil
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return path, fmt.Errorf("Unable to get absolute path of %q: %v", path, err)
	}

	return absPath, nil
}

// RemoveDuplicateStrings : deduplicate slice of strings
func RemoveDuplicateStrings(slice []string) []string {
	seen := map[string]bool{}
	res := []string{}

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			res = append(res, item)
		}
	}
	return res
}

// IsValidHTTPTimeoutValue : check if the given value is a valid HTTP timeout value
func IsValidHTTPTimeoutValue(seconds int64) bool {
	if seconds < 0 || seconds > math.MaxInt64/int64(time.Second) {
		return false
	}
	return true
}

// notifyHTTPTimeout : notify the user if the error is a timeout error
func notifyHTTPTimeout(err error) {
	if errors.Is(err, context.DeadlineExceeded) {
		logger.Warnf("HTTP request timed out. Consider increasing the timeout value using the \"--http-timeout\" flag")
	}
}

// IsValidRemoteURL : check if the given URL is a valid remote URL
func IsValidRemoteURL(urlString string) error {
	parsedURL, err := url.ParseRequestURI(urlString)
	if err != nil {
		return fmt.Errorf("URL %v", err)
	}

	// downloads are performed via net/http (http.Get), which will fail at
	// runtime for ftp://... URLs, so allow only http and https schemes here
	allowedSchemes := []string{"http", "https"}

	if !slices.Contains(allowedSchemes, parsedURL.Scheme) || parsedURL.Host == "" {
		return fmt.Errorf("URL must have a valid host and a scheme must be one of: %s: %q", strings.Join(allowedSchemes, ", "), urlString)
	}

	return nil
}
