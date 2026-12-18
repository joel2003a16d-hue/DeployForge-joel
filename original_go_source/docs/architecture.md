# DeployForge Architecture

## Overview

DeployForge is built around a **pipeline model**. A deployment is expressed as an ordered list of stages. Each stage can perform checks, download artifacts, run commands, and verify health.

## Components

### Engine (`internal/engine`)
Orchestrates the entire pipeline. It loads the manifest, validates the target platform, creates a snapshot, then executes stages in order. On any failure it triggers a rollback.

### Manifest (`internal/manifest`)
Responsible for parsing and validating the YAML configuration. Strong typing ensures required fields are present before any work begins.

### Platform (`internal/platform`)
Provides OS/architecture detection and compatibility checks. Future versions will also detect available disk space, services, and existing installations.

### Rollback (`internal/rollback`)
Manages snapshots. The current implementation is a skeleton; production versions will support:
- Hard-link based snapshots on Linux
- APFS snapshots on macOS
- Volume Shadow Copy on Windows

## Transactional Guarantee

1. Snapshot is taken **before** any filesystem mutation.
2. Stages run sequentially.
3. If any stage fails → automatic rollback to the snapshot.
4. Only after all stages succeed is the snapshot marked as “committed”.

This design makes DeployForge suitable for environments where partial installations are unacceptable.
