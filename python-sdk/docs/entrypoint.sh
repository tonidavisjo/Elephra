#!/bin/bash
# This script reads a tar of the elephra_sdk python package from stdin
# and prints the generated HTML files as a tarball to stdout.
#
# Note: If you are trying to develop on/debug this script, you should
# print to stderr as this will not corrupt the output.
set -e

# Extracts from stdin into ./elephra_sdk
tar xf /dev/stdin --warning=no-unknown-keyword

# Writes HTML files to docs/elephra_sdk
python docs/generate.py

tar cf - docs/elephra_sdk
