# \PlexTvAuthenticationAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateLegacyPin**](PlexTvAuthenticationAPI.md#CreateLegacyPin) | **Post** /pins.xml | Create Legacy PIN



## CreateLegacyPin

> string CreateLegacyPin(ctx).Execute()

Create Legacy PIN



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/OpenPlexApi/OpenPlexApi.Go.SDK"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlexTvAuthenticationAPI.CreateLegacyPin(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlexTvAuthenticationAPI.CreateLegacyPin``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateLegacyPin`: string
	fmt.Fprintf(os.Stdout, "Response from `PlexTvAuthenticationAPI.CreateLegacyPin`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiCreateLegacyPinRequest struct via the builder pattern


### Return type

**string**

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/xml, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

