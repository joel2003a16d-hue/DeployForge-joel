# CI/CD Integration

DeployForge is designed to be called from continuous delivery pipelines.

## GitHub Actions Example

```yaml
name: Deploy Agent

on:
  push:
    tags: ['v*']

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Install DeployForge
        run: go install github.com/example/deployforge/cmd/deployforge@latest

      - name: Apply deployment
        run: deployforge apply examples/agent.yaml --silent
```

## GitLab CI Example

```yaml
deploy:
  stage: deploy
  script:
    - go install github.com/example/deployforge/cmd/deployforge@latest
    - deployforge apply examples/agent.yaml --silent
  only:
    - tags
```

## Best Practices

- Always use `--silent` in CI to avoid interactive prompts.
- Store checksums in the manifest so the pipeline fails on corrupted downloads.
- Prefer dedicated runner environments with elevated privileges when required.
