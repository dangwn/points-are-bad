#!/bin/bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

pre-commit run --config "${repo_root}/.pre-commit-config.yaml" -a
pre-commit run --config "${repo_root}/points-are-bad/.pre-commit-config.yaml" -a
pre-commit run --config "${repo_root}/frontend/.pre-commit-config.yaml" -a
pre-commit run --config "${repo_root}/predict/.pre-commit-config.yaml" -a
pre-commit run --config "${repo_root}/pab-local/.pre-commit-config.yaml" -a
