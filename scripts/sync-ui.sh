#!/usr/bin/env bash
# Sync ui/ from housecat's shared ui/ module, then reapply this repo's patches.
#
#   scripts/sync-ui.sh <housecat checkout> [ref]
#
# ui/LOCAL lists the paths under ui/ this repo owns; the sync leaves them alone.
# ui/SKIP lists the upstream paths under ui/ the sync does not copy.
# ui/patches/*.patch are this repo's edits to upstream files, applied in order.
# ui/UPSTREAM records the housecat commit ui/ was last synced from.
set -euo pipefail

src=${1:?usage: scripts/sync-ui.sh <housecat checkout> [ref]}
ref=${2:-HEAD}
root=$(git rev-parse --show-toplevel)
cd "$root"
module=$(go list -m)
commit=$(git -C "$src" rev-parse --short=12 "$ref")

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
git -C "$src" archive "$commit" ui | tar -x -C "$stage"
up=$stage/ui
cp "$up/package.json" "$stage/upstream-package.json"

while read -r glob; do
  [[ -z $glob || $glob == \#* ]] && continue
  (cd "$up" && rm -rf $glob)
done < ui/SKIP
find "$up" -name '*_browser_test.go' -delete
grep -rlE 'housecat-inc/(app|testkit|tabletest)"|housecat-inc/(app|testkit|tabletest)/|housecat-inc/ui/uitest' --include='*_test.go' "$up" | xargs -r rm
# housecat runs its generators from its own build, some through its own tools;
# here ui/utils/generate.go (patched) generates all of ui/, so go generate ./...
# runs nothing else under ui/.
find "$up" -name '*.go' ! -path "$up/utils/generate.go" -exec sed -i '/^\/\/go:generate /d' {} +
grep -rl 'github.com/housecat-inc/ui/' "$up" | xargs -r sed -i "s#github.com/housecat-inc/ui/#$module/ui/#g"

excludes=()
while read -r path; do
  [[ -z $path || $path == \#* ]] || excludes+=("--exclude=/$path")
done < ui/LOCAL
rsync -a --delete "${excludes[@]}" "$up"/ ui/

rejects=()
for p in ui/patches/*.patch; do
  [[ -e $p ]] || continue
  if ! git apply --reject --whitespace=nowarn "$p"; then
    rejects+=("$p")
  fi
done

node -e '
const fs = require("fs");
const up = JSON.parse(fs.readFileSync(process.argv[1]));
const local = JSON.parse(fs.readFileSync("ui/package.json"));
local.dependencies = up.dependencies;
fs.writeFileSync("ui/package.json", JSON.stringify(local, null, 2) + "\n");
' "$stage/upstream-package.json"

echo "$commit" > ui/UPSTREAM
echo "synced ui/ from housecat $commit"
if ((${#rejects[@]})); then
  echo "patches with rejected hunks (see *.rej): ${rejects[*]}" >&2
  exit 1
fi
