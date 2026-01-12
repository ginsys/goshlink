# goshlink Project Guidelines

Project-specific instructions for automated code sessions working on goshlink.

## Project Overview

goshlink is a CLI tool for managing Shlink short URLs via REST API v3. Written in Go using Cobra.

## Architecture

### Core Components
- `cmd/goshlink/` - CLI entry point, command definitions
- `internal/config/` - Configuration loading with precedence (flags > env > file)
- `internal/shlink/` - HTTP client for Shlink API v3
- `internal/output/` - Output formatting (plain table vs JSON, TTY detection)

### Key Design Decisions
1. **Configuration Precedence**: CLI flags > environment variables > config file
2. **XDG Compliance**: Config at `~/.config/goshlink/config.toml`
3. **Domain Aliases**: Contains `.` = literal domain, otherwise lookup alias
4. **Output Auto-Detection**: TTY = plain table, pipe = JSON
5. **API Version**: Always use `/rest/v3` (appended automatically)

## Development Workflow

### Making Changes

1. **Tests First**: Run `make test` after changes
2. **Build**: Use `make build` to create binary
3. **Version**: Set via ldflags: `-X main.version=...`

### Adding New Commands

When adding commands that don't need config (like `config`, `help`, `completion`):
```go
// In PersistentPreRunE:
if cmd.Name() == "newcommand" || cmd.Name() == "completion" || ... {
    return nil // Skip config loading
}
```

### Adding Flags

Always provide both long and short forms:
```go
cmd.Flags().StringVarP(&var, "long-name", "s", "", "description")
```

### Configuration Changes

If adding new config fields:
1. Update `internal/config/Config` struct
2. Update `config.example.toml`
3. Update environment variable loading in `loadEnvVars()`
4. Update `goshlink config` wizard in `runConfigWizard()`

## Testing

### Run Tests
```bash
make test
```

### Manual Testing
```bash
# Build
make build

# Test without config (should fail gracefully)
./goshlink list

# Test completion (should not require config)
./goshlink completion bash

# Test config wizard
./goshlink config

# Test version
./goshlink --version
```

## API Integration

### Shlink API v3 Specifics
- Base URL normalization: strip `/`, append `/rest/v3`
- Headers: `X-Api-Key` for authentication, `Content-Type: application/json`
- Pagination: Automatic, fetch all pages
- Domain filter: Optional query param for list endpoint

### Error Handling
- Parse structured JSON errors when available
- Fallback to raw HTTP body if parsing fails
- Include HTTP status code in error messages

## CI/CD

### GitHub Actions
- **Workflow**: `.github/workflows/ci.yaml`
- **Triggers**: Push to main, tags `v*`, PRs
- **Build Matrix**: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
- **Artifacts**: Uploaded for testing, not auto-released
- **Version Format**: `<version>-<datetime>-<gitsha>` for CI builds

### Future Release Workflow
When implementing releases:
- Tag format: `v*` (e.g., `v0.1.0`)
- Semantic versioning
- Create GitHub release with binaries attached
- Consider prerelease for testing before final release

## Code Style

### Go Conventions
- Follow standard Go formatting (`go fmt`)
- Keep functions focused and small
- Use descriptive variable names
- Add comments for exported functions

### Error Messages
- Start with lowercase (Go convention)
- Be specific and actionable
- Include context (e.g., "creating short URL: ...")

### Output
- Plain: 4 columns (DOMAIN, PATH, SHORT_URL, LONG_URL)
- JSON: Key API response fields
- Sort: Configurable via `list_sort` config (default: domain, path)

## Common Tasks

### Update Version
Update the `VERSION` file in the repository root:
```bash
echo "0.2.0" > VERSION
git commit -am "Bump to 0.2.0"
```

Releases are triggered via:
- `make release` - Final release from current VERSION
- `make prerelease` - Auto-increment RC and trigger prerelease
- Or manually via GitHub Actions workflow dispatch

### Add New API Endpoint
1. Add types to `internal/shlink/types.go`
2. Add method to `internal/shlink/client.go`
3. Add command to `cmd/goshlink/main.go`
4. Update README usage section

### Modify Output Format
Changes go in `internal/output/output.go`:
- `printCreatePlain()` / `printListPlain()` for table output
- `printCreateJSON()` / `printListJSON()` for JSON
- Keep sorting logic in `sortShortURLs()`

## Documentation

### README Updates
When adding features, update:
- Usage section with command examples
- Configuration section if new settings added
- Examples section with real-world use cases

### Help Text
- Keep command descriptions concise
- Provide 2-3 examples per command
- Show both short and long flag forms in examples

## Troubleshooting

### Common Issues

**Config validation fails for completion/help:**
- Ensure command is skipped in `PersistentPreRunE`

**Version shows "dev":**
- Build with ldflags: `go build -ldflags "-X main.version=..."`

**Tests fail on config loading:**
- Use `t.TempDir()` for test configs
- Set `XDG_CONFIG_HOME` in test environment

## Dependencies

### Current Dependencies
- `github.com/spf13/cobra` - CLI framework
- `github.com/BurntSushi/toml` - TOML parsing
- `golang.org/x/term` - TTY detection

### Adding Dependencies
Keep dependencies minimal. Before adding:
1. Check if stdlib can handle it
2. Verify the dependency is actively maintained
3. Consider binary size impact
