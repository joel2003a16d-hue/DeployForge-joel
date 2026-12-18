package manifest

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Manifest is the root configuration structure
type Manifest struct {
	Name    string   `yaml:"name"`
	Version string   `yaml:"version"`
	Target  Target   `yaml:"target"`
	Stages  []Stage  `yaml:"stages"`
}

// Target defines supported platforms
type Target struct {
	OS   []string `yaml:"os"`
	Arch []string `yaml:"arch"`
}

// Stage represents one phase of the deployment pipeline
type Stage struct {
	Name        string       `yaml:"name"`
	Checks      []Check      `yaml:"checks"`
	Artifacts   []Artifact   `yaml:"artifacts"`
	Commands    []string     `yaml:"commands"`
	Healthcheck *Healthcheck `yaml:"healthcheck"`
}

// Check is a pre-condition
type Check struct {
	Command string `yaml:"command"`
	Expect  string `yaml:"expect"`
}

// Artifact describes a downloadable payload
type Artifact struct {
	URL      string `yaml:"url"`
	Checksum string `yaml:"checksum"`
	Dest     string `yaml:"dest"`
}

// Healthcheck verifies the installation after deployment
type Healthcheck struct {
	Command string `yaml:"command"`
	Expect  string `yaml:"expect"`
}

// Load reads and validates a manifest file
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read manifest: %w", err)
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}

	if m.Name == "" {
		return nil, fmt.Errorf("manifest must have a name")
	}
	if m.Version == "" {
		return nil, fmt.Errorf("manifest must have a version")
	}
	if len(m.Stages) == 0 {
		return nil, fmt.Errorf("manifest must contain at least one stage")
	}

	return &m, nil
}
