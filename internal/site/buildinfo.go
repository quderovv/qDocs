package site

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type buildInfo struct {
	Build int64 `json:"build"`
}

func writeBuildInfo(outputDir string) error {
	info := buildInfo{Build: time.Now().UnixMilli()}
	data, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("marshal build info: %w", err)
	}
	outPath := filepath.Join(outputDir, "assets", "qdocs-build.json")
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write build info: %w", err)
	}
	return nil
}
