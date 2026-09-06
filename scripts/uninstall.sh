#!/usr/bin/env sh
set -eu

binary_path="${XDG_BIN_HOME:-${HOME}/.local/bin}/crwl"

if [ -e "$binary_path" ]; then
	rm -f "$binary_path"
	echo "removed crwl from $binary_path"
else
	echo "crwl was not found at $binary_path"
fi
