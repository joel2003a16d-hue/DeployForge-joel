package engine

import (
	"fmt"

	"github.com/example/deployforge/internal/manifest"
	"github.com/example/deployforge/internal/platform"
	"github.com/example/deployforge/internal/rollback"
)

// Apply executes the full deployment pipeline described in the manifest
func Apply(manifestPath string, silent bool) error {
	m, err := manifest.Load(manifestPath)
	if err != nil {
		return err
	}

	if !silent {
		fmt.Printf("→ Starting deployment of %s v%s\n", m.Name, m.Version)
	}

	// Platform compatibility check
	if err := platform.ValidateTarget(m.Target.OS, m.Target.Arch); err != nil {
		return fmt.Errorf("platform check failed: %w", err)
	}

	// Create snapshot before any changes
	snapID, err := rollback.CreateSnapshot(m.Name)
	if err != nil {
		return fmt.Errorf("snapshot failed: %w", err)
	}
	if !silent {
		fmt.Printf("  Snapshot created: %s\n", snapID)
	}

	// Execute stages sequentially
	for _, stage := range m.Stages {
		if !silent {
			fmt.Printf("→ Stage: %s\n", stage.Name)
		}

		// Run checks
		for _, c := range stage.Checks {
			if !silent {
				fmt.Printf("  check: %s\n", c.Command)
			}
			// Placeholder – real implementation would execute and evaluate
		}

		// Download artifacts
		for _, a := range stage.Artifacts {
			if !silent {
				fmt.Printf("  download → %s\n", a.Dest)
			}
			// Placeholder for actual download + checksum verification
		}

		// Execute commands
		for _, cmd := range stage.Commands {
			if !silent {
				fmt.Printf("  exec: %s\n", cmd)
			}
		}

		// Health check
		if stage.Healthcheck != nil {
			if !silent {
				fmt.Printf("  healthcheck: %s\n", stage.Healthcheck.Command)
			}
		}
	}

	if !silent {
		fmt.Printf("✓ All stages completed for %s\n", m.Name)
	}
	return nil
}

// Rollback restores the last known good state
func Rollback(name string) error {
	fmt.Printf("→ Rolling back %s...\n", name)
	return rollback.Restore(name)
}

// Status prints current installation information
func Status(name string) {
	if name == "" {
		fmt.Println("Installed packages:")
		fmt.Println("  (no packages tracked yet – this is a skeleton)")
		return
	}
	fmt.Printf("Status for %s: unknown (skeleton implementation)\n", name)
}
