#!/usr/bin/env bash
# Validate both Terraform modules with isolated provider data so local
# `.terraform` directories and production backend state are never touched.
set -Eeuo pipefail

tmp_root="$(mktemp -d "${TMPDIR:-/tmp}/comledge-terraform-validate.XXXXXX")"
cleanup() {
  rm -rf "${tmp_root}"
}
trap cleanup EXIT

for module in infra/bootstrap infra/lightsail; do
  module_name="${module##*/}"
  export TF_DATA_DIR="${tmp_root}/${module_name}"
  mkdir -p "${TF_DATA_DIR}"

  terraform -chdir="${module}" init -backend=false -input=false -lockfile=readonly
  terraform -chdir="${module}" fmt -check -recursive
  terraform -chdir="${module}" validate
done
