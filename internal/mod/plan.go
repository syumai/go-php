package mod

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Plan struct {
	Packages []lockedPackage `json:"packages"`
	Dev      []lockedPackage `json:"packages-dev,omitempty"`
}

// ReadPlan uses the same lockfile selection for inspection and installation.
func ReadPlan(root string, noDev bool) (Plan, error) {
	var lock Plan
	data, err := os.ReadFile(filepath.Join(root, "composer.lock"))
	if err != nil {
		return lock, fmt.Errorf("run gphp mod tidy to generate a lockfile: %w", err)
	}
	if err = json.Unmarshal(data, &lock); err != nil {
		return lock, err
	}
	if lock.Packages == nil {
		return lock, fmt.Errorf("invalid composer.lock: missing packages")
	}
	if noDev {
		lock.Dev = nil
	}
	return lock, nil
}
