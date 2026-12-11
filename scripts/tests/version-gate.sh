#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
gate="$root/scripts/version-gate.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
assessment="$tmp/assessment.json" review="$tmp/review.json" output="$tmp/output.json"
cat > "$assessment" <<'JSON'
{"schemaVersion":1,"candidateVersion":"1.0.0","baselineVersion":null,"specSha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","configurationSha256":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","sdkTreeSha256":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","apiCompatibility":"initial","requiredBump":"none"}
JSON
"$gate" "$assessment" - "$output"
jq -e '.status == "review-required" and .compatibility == "initial" and .baselineVersion == null' "$output" >/dev/null
for pair in 'compatible minor' 'breaking major'; do
  read -r compatibility bump <<< "$pair"
  version=1.1.0; [[ "$compatibility" == breaking ]] && version=2.0.0
  jq --arg api "$compatibility" --arg bump "$bump" --arg version "$version" '.baselineVersion="1.0.0" | .candidateVersion=$version | .apiCompatibility=$api | .requiredBump=$bump' "$assessment" > "$assessment.tmp"
  mv "$assessment.tmp" "$assessment"
  "$gate" "$assessment" - "$output"
  jq -e '.status == "review-required"' "$output" >/dev/null
  jq -n --slurpfile a "$assessment" '{reviewed:true,candidateVersion:$a[0].candidateVersion,baselineVersion:$a[0].baselineVersion,specSha256:$a[0].specSha256,configurationSha256:$a[0].configurationSha256,sdkTreeSha256:$a[0].sdkTreeSha256,apiCompatibility:$a[0].apiCompatibility,requiredBump:$a[0].requiredBump}' > "$review"
  "$gate" "$assessment" "$review" "$output"
  jq -e '.status == "ready"' "$output" >/dev/null
done
review="$tmp/review.json" output="$tmp/output.json"
jq '.sdkTreeSha256 = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"' "$review" > "$review.tmp"
mv "$review.tmp" "$review"
if "$gate" "$assessment" "$review" "$output" >"$tmp/stale.log" 2>&1; then echo 'stale review unexpectedly passed' >&2; exit 1; fi
grep -q 'Review evidence does not match candidate' "$tmp/stale.log"
jq '.apiCompatibility="compatible" | .requiredBump="none" | .candidateVersion="1.0.1"' "$assessment" > "$assessment.tmp"
mv "$assessment.tmp" "$assessment"
"$gate" "$assessment" - "$output"
jq -e '.status == "no-change" and .requiredBump == "none"' "$output" >/dev/null
