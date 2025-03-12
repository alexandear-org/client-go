#!/usr/bin/env sh

root_dir=$(readlink -e "$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)/..")
api_service_map_test_file="$root_dir/gitlab_service_map_generated_test.go"

(
  echo '// This file is generate from scripts/generate_service_interface_map.sh'
  echo 'package gitlab'
  echo ''
  echo 'var ('
  echo '  serviceMap = map[any]any{'
) > "$api_service_map_test_file"

# shellcheck disable=SC2162,SC2038
grep -E '^\s[A-Z][a-zA-Z0-9]+Service struct {' -- *.go | awk '{ print $1 $2 }' | while read line; do
  filename=$(echo "$line" | cut -d: -f1)
  filename=${filename%.go}
  service=$(echo "$line" | cut -d: -f2)

  echo "&${service}{}: (*${service}Interface)(nil)," >> "$api_service_map_test_file"
done

(
  echo '  }'
  echo ')'
) >> "$api_service_map_test_file"

go fmt "$api_service_map_test_file"
