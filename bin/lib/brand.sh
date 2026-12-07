# shellcheck shell=bash
# shellcheck disable=SC2034  # every variable here is read by the other modules
#
# brand
#
# Every spelling of the product's name that the script emits, reads or writes, so that a rename
# changes this file and engine/brand/brand.go and nothing else. The two agree, and
# engine/architecture_brand_test.go holds them to it.
#
# Sourced by bin/trysm in the order it lists, never run: it defines variables and
# does nothing else.

BRAND_NAME="trysm"
BRAND_DATA_DIR_NAME=".trysm"
BRAND_LEGACY_DATA_DIR_NAME=".labdrian-overlay"
BRAND_ENV_PREFIX="TRYSM"
BRAND_LEGACY_ENV_PREFIX="LABDRIAN"
# Persisted: an installation or a clone that exists already holds these.
BRAND_STATE_NAMESPACE="trysm"
BRAND_LEGACY_STATE_NAMESPACE="labdrian"
BRAND_ENGINE_BINARY_NAME="trysm"
BRAND_LEGACY_ENGINE_BINARY_NAME="gentle-ai-overlay"
# Where the marketplace of the plugin is added from.
BRAND_REPOSITORY="labdrian-ai/labdrian-sdd-overlay"
