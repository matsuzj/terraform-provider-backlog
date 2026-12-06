#!/usr/bin/env bash
set -u

cd "$(dirname "$0")/.." || exit 1

tmp="$(mktemp -d)" || { echo "::error::mktemp -d failed"; exit 1; }
trap 'rm -rf "$tmp"' EXIT

mkdir -p "$tmp/bin" "$tmp/work"
if ! go build -o "$tmp/bin/terraform-provider-backlog" .; then
  echo "::error::go build of the provider failed"
  exit 1
fi

cat > "$tmp/terraformrc" <<EOF
provider_installation {
  dev_overrides {
    "matsuzj/backlog"   = "$tmp/bin"
    "hashicorp/backlog" = "$tmp/bin"
  }
  direct {}
}
EOF
export TF_CLI_CONFIG_FILE="$tmp/terraformrc"

targets=()
for d in examples/resources/*/ examples/data-sources/*/; do
  [ -d "$d" ] || continue
  targets+=("${d%/}")
done
targets+=(examples/provider examples/integrations/slack examples/integrations/ci)

total=${#targets[@]}
if [ "$total" -eq 0 ]; then
  echo "::error::no examples found"
  exit 1
fi

# needs_dependency <dir> <reference regex> <definition regex>
# Succeeds if a .tf in <dir> matches <reference regex> but does not define it itself.
needs_dependency() {
  local f
  for f in "$1"/*.tf; do
    [ -f "$f" ] || continue
    if grep -qE "$2" "$f" && ! grep -qE "$3" "$f"; then
      return 0
    fi
  done
  return 1
}

passed=0
failed=0
failed_list=""
for example in "${targets[@]}"; do
  work="$tmp/work/${example//\//_}"
  mkdir -p "$work"
  copied=0
  copy_failed=0
  for f in "$example"/*.tf; do
    [ -f "$f" ] || continue
    if cp "$f" "$work/"; then
      copied=$((copied + 1))
    else
      copy_failed=1
    fi
  done
  if [ "$copy_failed" -ne 0 ] || [ "$copied" -eq 0 ]; then
    echo "::error::cp failed or no .tf files were copied; failed without running terraform validate: $example"
    failed=$((failed + 1))
    failed_list="$failed_list $example"
    continue
  fi

  if needs_dependency "$work" '(^|[^[:alnum:]_.])backlog_project_status[.]review' '^[[:space:]]*resource[[:space:]]+"backlog_project_status"[[:space:]]+"review"'; then
    cp examples/resources/backlog_project_status/resource.tf "$work/zz_dependency_project_status.tf"
    echo "$example: copied examples/resources/backlog_project_status/resource.tf as zz_dependency_project_status.tf"
  fi
  if needs_dependency "$work" '(^|[^[:alnum:]_.])backlog_project[.]example' '^[[:space:]]*resource[[:space:]]+"backlog_project"[[:space:]]+"example"'; then
    cp examples/resources/backlog_project/resource.tf "$work/zz_dependency_project.tf"
    echo "$example: copied examples/resources/backlog_project/resource.tf as zz_dependency_project.tf"
  fi

  if output="$(cd "$work" && terraform validate -no-color 2>&1)"; then
    echo "ok $example"
    passed=$((passed + 1))
  else
    echo "::error::terraform validate failed: $example"
    echo "$output"
    failed=$((failed + 1))
    failed_list="$failed_list $example"
  fi
done

echo "examples: $total, passed: $passed, failed: $failed"
if [ "$failed" -ne 0 ]; then
  for example in $failed_list; do
    echo "failed: $example"
  done
  exit 1
fi
