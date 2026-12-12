## Summary

<!-- Briefly explain what this pull request changes and why. -->

## Type of Change

- [ ] Bug fix (non-breaking change that fixes an issue)
- [ ] New feature (non-breaking change that adds functionality)
- [ ] UI/UX or Telegram Bot improvement
- [ ] Documentation / `AGENTS.md` / Installer update

## Verification Checklist

- [ ] Verified in both **1-instance** (`--demo --demo-nodes 1`) and **multi-instance** (`--demo --demo-nodes 2`) topologies
- [ ] All user-facing text supports bilingual **`EN` (default) + `ID`** via `L(en, id)`
- [ ] `make test` (`go vet`, `go test`, `tsc -b`) passes cleanly with zero errors
- [ ] Confirmed zero hardcoded personal IPs, domains, OCIDs, tokens, or secrets
- [ ] Attached screenshots (from `--demo` mode) if UI or PNG charts were modified
