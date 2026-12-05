# shellcheck shell=bash
# shellcheck disable=SC2034  # every variable here is read by the other modules
#
# brand
#
# Every spelling of the product's name that the script emits, reads or writes, so that a rename
# changes this file and engine/brand/brand.go and nothing else. The two agree, and
# engine/architecture_brand_test.go holds them to it.
#
# Sourced by bin/labdrian-overlay in the order it lists, never run: it defines variables and
# does nothing else.

BRAND_NAME="labdrian"
BRAND_SCRIPT_NAME="labdrian-overlay"
BRAND_DATA_DIR_NAME=".labdrian-overlay"
BRAND_ENV_PREFIX="TRYSM"
BRAND_LEGACY_ENV_PREFIX="LABDRIAN"
# Persisted: an installation or a clone that exists already holds these.
BRAND_STATE_NAMESPACE="labdrian"
BRAND_REPO_NAME="labdrian-sdd-overlay"
