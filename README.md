# Home Assistant GitHub Runner Add-on Repository

This repository hosts multiple GitHub Actions Runner add-ons for Home Assistant.

- Add-on directories: `github-runner-1/` through `github-runner-15/`
- Shared files live in `github-runner-master/` and are symlinked into each add-on
- Each add-on keeps its own `config.yaml` for unique name/slug
- Use `./sync-from-master.sh` to copy shared files from `github-runner-master/` into all add-on folders (needed if symlinks are not supported)

Add this repository to your Home Assistant add-on store to install the runner.
