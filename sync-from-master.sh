#!/usr/bin/env bash
set -euo pipefail

# Sync shared add-on files from github-runner-master into each runner directory.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MASTER_DIR="${ROOT_DIR}/github-runner-master"
SHARED_FILES=(build.yaml Dockerfile run.sh README.md CHANGELOG.md icon.png logo.png)

if [[ ! -d "${MASTER_DIR}" ]]; then
  echo "Master directory not found at ${MASTER_DIR}" >&2
  exit 1
fi

for idx in $(seq 1 15); do
  TARGET_DIR="${ROOT_DIR}/github-runner-${idx}"
  if [[ ! -d "${TARGET_DIR}" ]]; then
    echo "Skipping github-runner-${idx} (directory missing)" >&2
    continue
  fi

  for file in "${SHARED_FILES[@]}"; do
    SRC="${MASTER_DIR}/${file}"
    DEST="${TARGET_DIR}/${file}"
    if [[ ! -e "${SRC}" ]]; then
      echo "Source file missing: ${SRC}" >&2
      exit 1
    fi

    rm -f "${DEST}"
    cp -a "${SRC}" "${DEST}"
  done
done

echo "Synced shared files from github-runner-master to github-runner-1..15"
