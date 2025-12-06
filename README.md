# Home Assistant GitHub Runner Add-on Repository

This repository hosts multiple GitHub Actions Runner add-ons for Home Assistant.

- Add-on directories: `github-runner-1/` through `github-runner-15/`
- Shared files live in `github-runner-master/` and are copied into each add-on
- Each add-on keeps its own `config.yaml` for unique name/slug and URL
- Use `go run sync-from-master.go --count 15` to sync shared files and regenerate configs; adjust `--count` to add or remove runners automatically

Add this repository to your Home Assistant add-on store to install the runner.
