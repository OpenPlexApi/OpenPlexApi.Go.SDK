# OpenPlexApi Go SDK

Go client for the OpenPlex API. The latest verified published SDK is v0.2.0, generated from spec v0.3.2. SDK and spec versions are independent; check the [Go module releases](https://github.com/OpenPlexApi/OpenPlexApi.Go.SDK/releases) for newer versions.

Browse the [OpenPlex API reference](https://openplexapi.github.io/OpenPlexApi.Specification/docs/) for endpoints, authentication requirements, and response schemas.

## Install

```sh
go get github.com/OpenPlexApi/OpenPlexApi.Go.SDK@v0.2.0
```

This module requires Go 1.23.0 or later.

## Use

```go
import openplexapi "github.com/OpenPlexApi/OpenPlexApi.Go.SDK"

client := openplexapi.NewAPIClient(openplexapi.NewConfiguration())
```

Generated service methods use Go's `context.Context` and `net/http`. Configure the relevant service base URL and credentials on its configuration; keep PMS and hosted-service client configurations separate to avoid sharing tokens. See the [generated API reference](https://pkg.go.dev/github.com/OpenPlexApi/OpenPlexApi.Go.SDK) for service and model details.

The SDK does not add custom facades for XML decoding or WebSocket upgrades. Go module major versions 2 and later require a `/vN` module path; the current generator configuration does not support that path, so publication rejects those versions.

## Release process

Candidate generation pins the published spec tag and verifies the bundle checksum. It records provenance and uploads the generated module as a frozen artifact. Publication requires separate approval; ordinary merges and candidate runs do not publish. The publication workflow uses the candidate artifact, tags its exact module source, and verifies retries against the existing tag.
