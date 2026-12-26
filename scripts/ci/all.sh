#!/usr/bin/env bash
set -euo pipefail

scripts/ci/shell.sh
python3 -B scripts/ci/test_review_gate.py
scripts/ci/docs.sh
scripts/ci/test-isolation.sh
scripts/ci/modal-dialog.sh
scripts/ci/tailwind.sh
scripts/ci/web-arch.sh
scripts/ci/go.sh
scripts/ci/web.sh
scripts/ci/browser.sh
scripts/ci/release.sh
