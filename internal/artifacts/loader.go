package artifacts

import (
	"os"
	"path/filepath"
	"strings"
)

// LoadFromDisk reads all artifacts from the shared/ directory tree.
func LoadFromDisk(repoDir string) ([]Artifact, error) {
	var all []Artifact
	for _, kind := range AllKinds {
		dir := filepath.Join(repoDir, "shared", string(kind)+"s")
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			path := filepath.Join(dir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			name := strings.TrimSuffix(e.Name(), ".md")
			all = append(all, Artifact{
				Name:    name,
				Kind:    kind,
				Content: string(data),
			})
		}
	}
	return all, nil
}
