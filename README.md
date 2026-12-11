# OpenPlexApi Go SDK

Generated Go client for OpenPlex API. Versions follow this SDK's API compatibility independently of spec versions.

## Install

```sh
go get github.com/OpenPlexApi/OpenPlexApi.Go.SDK
```

Major versions 2 and later require a `/vN` module path. The current generator configuration does not produce that path correctly, so publication rejects those versions rather than publishing an incorrectly addressed module.

Generated service clients use Go's HTTP client and request contexts. Keep PMS and hosted-service client configurations separate to prevent accidental credential sharing.

## Candidate lifecycle

Candidate takes a published `spec_tag`, verifies its bundle checksum and resolves its exact commit, then runs OpenAPI Generator 7.28.0 pinned by SHA-256. No separate spec-manifest release asset is required. It records provenance and uploads the generated source as a frozen artifact. Publication remains held pending the separately approved live rehearsal; the protected `sdk-release` environment does not override that hold.

SDK versions are proposed independently through Conventional Commits and release-please; ordinary merges and candidate runs never publish.

After acceptance, the publication workflow checks the successful candidate run, exact run attempt, repository, default-branch workflow path, manifest and checksums. It commits the exact candidate module source at the repository root and tags that tree as `v<version>`. Retries compare the existing tag tree before continuing. A GitHub Release carries a frozen source archive, generation manifest, native Go API export and checksums. The publication path has not been rehearsed end to end and remains explicitly held.

The candidate uses native Go generator mappings: `enumClassPrefix` to keep enum constants distinct, `MediaContainer=PlexMediaContainer` and `ServerConfiguration=OpenApiServerConfiguration` for model collisions, and field mappings for `guid`/`Guid` and `rating`/`Rating`. Generator-authored API/model tests are disabled because their output does not compile; acceptance runs a deterministic `httptest` consumer fixture against the generated module. Publication remains blocked until release/version approval; XML and WebSocket upgrade handling are not added as custom facades.

## Verified locally

Clean generation from the checksum-verified spec `v0.3.0` compiles and passes the external HTTP consumer test. Native API export and comparison of identical exports pass, as do the version-gate tests. Workflow provenance checks reject wrong attempts, failed runs and wrong branches. Live GitHub/tag-publication rehearsal remains pending; publication is not activated.

The post-push audit moved candidate downloads outside the publication checkout, added explicit selected-source approval, and changed baseline selection to the highest stable SemVer across release pages. No-change detection uses a separate read-only Go AST fingerprint: it ignores generated comments/documentation and the generator's package-version User-Agent stamp, while retaining runtime code and module dependency inputs. The full source digest remains unchanged for approval and publication integrity. Releases without a semantic fingerprint conservatively require review once.
