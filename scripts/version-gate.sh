#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 3 ]]; then
  echo "Usage: $0 <assessment.json> <review.json|-> <output.json>" >&2
  exit 2
fi
assessment=$1 review=$2 output=$3
jq -e '
  .schemaVersion == 1 and
  (.candidateVersion | type == "string" and test("^(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$")) and
  (.specSha256 | type == "string" and test("^[0-9a-f]{64}$")) and
  (.configurationSha256 | type == "string" and test("^[0-9a-f]{64}$")) and
  (.sdkTreeSha256 | type == "string" and test("^[0-9a-f]{64}$")) and
  ((.baselineVersion == null) or (.baselineVersion | type == "string" and test("^(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$"))) and
  (.apiCompatibility == "compatible" or .apiCompatibility == "breaking" or .apiCompatibility == "initial") and
  (.requiredBump == "none" or .requiredBump == "patch" or .requiredBump == "minor" or .requiredBump == "major")
' "$assessment" >/dev/null

state=review-required
compatibility=$(jq -r .apiCompatibility "$assessment")
candidate=$(jq -r .candidateVersion "$assessment")
baseline=$(jq -r '.baselineVersion // empty' "$assessment")
required=$(jq -r .requiredBump "$assessment")
if [[ "$compatibility" == breaking ]]; then required=major; fi
if [[ "$review" != - ]]; then
  reviewed_bump=$(jq -er '.requiredBump | strings' "$review")
  case "$reviewed_bump" in
    major) required=major ;;
    minor) [[ "$required" == major ]] || required=minor ;;
    patch) [[ "$required" != none ]] || required=patch ;;
    none) ;;
    *) echo 'Invalid reviewed bump' >&2; exit 1 ;;
  esac
fi
if [[ "$compatibility" == compatible && "$required" == none ]]; then state=no-change; fi
if [[ "$compatibility" == compatible && "$required" == none ]]; then required=none; fi

if [[ "$compatibility" == initial ]]; then
  [[ -z "$baseline" ]] || { echo 'Initial release must not claim a baseline' >&2; exit 1; }
else
  [[ -n "$baseline" ]] || { echo 'A published baseline is required' >&2; exit 1; }
  old_major=${baseline%%.*}; old_rest=${baseline#*.}; old_minor=${old_rest%%.*}; old_patch=${old_rest#*.}; old_patch=${old_patch%%-*}
  new_major=${candidate%%.*}; new_rest=${candidate#*.}; new_minor=${new_rest%%.*}; new_patch=${new_rest#*.}; new_patch=${new_patch%%-*}
  case "$required" in
    major) (( new_major > old_major )) || { echo 'Candidate must increment major above baseline' >&2; exit 1; } ;;
    minor) (( new_major > old_major || (new_major == old_major && new_minor > old_minor) )) || { echo 'Candidate must increment minor above baseline' >&2; exit 1; } ;;
    patch) (( new_major > old_major || (new_major == old_major && new_minor > old_minor) || (new_major == old_major && new_minor == old_minor && new_patch > old_patch) )) || { echo 'Candidate must advance baseline version' >&2; exit 1; } ;;
    none) ;;
    *) echo "Invalid required bump: $required" >&2; exit 1 ;;
  esac
fi

if [[ "$review" != - ]]; then
  [[ -f "$review" ]] || { echo "Missing review evidence: $review" >&2; exit 1; }
  jq -e --slurpfile a "$assessment" '
    .reviewed == true and
    .candidateVersion == $a[0].candidateVersion and
    .baselineVersion == $a[0].baselineVersion and
    .specSha256 == $a[0].specSha256 and
    .configurationSha256 == $a[0].configurationSha256 and
    .sdkTreeSha256 == $a[0].sdkTreeSha256 and
    .apiCompatibility == $a[0].apiCompatibility
  ' "$review" >/dev/null || { echo 'Review evidence does not match candidate' >&2; exit 1; }
  if [[ "$state" != no-change ]]; then state=ready; fi
fi

jq -n --arg state "$state" --arg compatibility "$compatibility" --arg required "$required" --arg baseline "$baseline" --slurpfile a "$assessment" '{schemaVersion:1,language:"go",status:$state,compatibility:$compatibility,requiredBump:$required,baselineVersion:(if $baseline == "" then null else $baseline end),candidateVersion:$a[0].candidateVersion,specSha256:$a[0].specSha256,configurationSha256:$a[0].configurationSha256,sdkTreeSha256:$a[0].sdkTreeSha256}' > "$output"
