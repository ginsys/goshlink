Third-Party Notices

This project depends on third-party libraries that are licensed under their own terms, which may include permissive licenses such as Apache-2.0, MIT, and BSD-3-Clause. We respect and comply with those licenses.

Generating license texts
- Run `make licenses` to collect license texts for all dependencies into the `LICENSES/` directory using `go-licenses`.
- Ensure `LICENSES/` is included in release artifacts (configured in `.goreleaser.yaml`).

Key dependencies (non-exhaustive)
- github.com/spf13/cobra — Apache-2.0
- github.com/BurntSushi/toml — MIT
- golang.org/x/term — BSD-3-Clause

If any dependency includes a NOTICE file, its contents should be preserved. The `go-licenses save` command will copy license texts; please review and include any additional NOTICE requirements as needed.

