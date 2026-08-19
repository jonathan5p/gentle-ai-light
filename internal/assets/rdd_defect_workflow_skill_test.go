package assets

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRDDDefectWorkflowIsNotExposedByPublicPackage(t *testing.T) {
	path := filepath.Join("..", "..", "skills", "rdd-defect-workflow")
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			t.Fatalf("RDD defect workflow remains exposed at %s", path)
		}
		t.Fatalf("stat RDD defect workflow: %v", err)
	}
}
