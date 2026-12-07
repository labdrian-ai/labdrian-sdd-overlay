#!/usr/bin/env bash
# Publishes the release of a tag that is on origin: the engine's binaries for the four targets and their
# checksums on its GitHub release, and the plugin of that version in a commit of its own on top of the tag,
# tagged trysm--<tag>, which the branch stable follows (main is protected, trysm-launch-37). release.yml runs
# it on a checkout of the tag.
#
# usage: publish-release.sh <tag>
#   v<x.y.z>          a release
#   release-test-<n>  a trial of all of it: a prerelease, and stable does not move
#
# It needs git, go, gh (with GH_TOKEN) and GITHUB_REPOSITORY. Run again for the same tag, it does what is
# missing and changes nothing that is published.
set -euo pipefail

die() {
  echo "publish-release: $*" >&2
  exit 1
}

tag=${1:-}
prerelease=()
if [[ $tag =~ ^v([0-9]+\.[0-9]+\.[0-9]+)$ ]]; then
  version=${BASH_REMATCH[1]}
elif [[ $tag =~ ^release-test-([0-9]+)$ ]]; then
  version=0.0.0-test.${BASH_REMATCH[1]}
  prerelease=(--prerelease)
else
  die "want a tag v<x.y.z> or release-test-<n>, not '$tag'"
fi
: "${GITHUB_REPOSITORY:?}"

root=$(git rev-parse --show-toplevel)
cd "$root"
plugin_tag=trysm--$tag
bot=(-c "user.name=github-actions[bot]" -c "user.email=github-actions[bot]@users.noreply.github.com")

# The plugin's tag is the last thing a publication creates, after the binaries are on the release.
published=$(git ls-remote --tags origin "refs/tags/$plugin_tag")
if [[ -z $published ]]; then
  [[ $(git rev-parse HEAD) == "$(git rev-parse "$tag^{commit}")" ]] || die "HEAD is not the commit of $tag"

  dist=$(mktemp -d)
  trap 'rm -rf "$dist"' EXIT
  for target in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64; do
    (cd engine && CGO_ENABLED=0 GOOS=${target%-*} GOARCH=${target#*-} \
      go build -trimpath -ldflags='-s -w' -o "$dist/trysm-$target" ./cmd/)
  done
  (cd "$dist" && sha256sum trysm-* >checksums.txt)

  gh release view "$tag" >/dev/null 2>&1 ||
    gh release create "$tag" --verify-tag --title "$tag" --generate-notes "${prerelease[@]}"
  gh release upload "$tag" "$dist"/trysm-* "$dist/checksums.txt" --clobber

  git checkout -q --detach
  (cd engine && OVERLAY_DIR=$root go run ./cmd/ plugin-release --version "$version" \
    --assets-url "https://github.com/$GITHUB_REPOSITORY/releases/download/$tag" \
    --checksums "$dist/checksums.txt")
  git add .claude-plugin/marketplace.json plugins/trysm/.claude-plugin
  git "${bot[@]}" commit -q -m "chore(release): publish trysm $tag"
  git "${bot[@]}" tag -a "$plugin_tag" -m "trysm $tag"
  git push -q origin "refs/tags/$plugin_tag"
fi

# stable follows the newest release only, so running an older release again takes no user back.
if ((${#prerelease[@]} == 0)); then
  newest=$(git for-each-ref --count=1 --sort=-v:refname --format='%(refname:short)' 'refs/tags/v[0-9]*')
  if [[ $newest == "$tag" ]]; then
    git fetch -q origin "refs/tags/$plugin_tag:refs/tags/$plugin_tag"
    git push -q --force origin "$plugin_tag^{commit}:refs/heads/stable"
  fi
fi
