# \PlexTvV2PlexAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetServerResources**](PlexTvV2PlexAPI.md#GetServerResources) | **Get** /resources | Get Server Resources



## GetServerResources

> []PlexDevice GetServerResources(ctx).XPlexClientIdentifier(xPlexClientIdentifier).IncludeHttps(includeHttps).IncludeRelay(includeRelay).IncludeIPv6(includeIPv6).Execute()

Get Server Resources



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
	xPlexClientIdentifier := "abc123" // string | An opaque identifier unique to the client
	includeHttps := openapiclient.BoolInt(0) // BoolInt | Include Https entries in the results (optional)
	includeRelay := openapiclient.BoolInt(0) // BoolInt | Include relay connections in the results. An HTTPS connection is not necessarily a relay; inspect its relay flag. (optional)
	includeIPv6 := openapiclient.BoolInt(0) // BoolInt | Include IPv6 entries in the results (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlexTvV2PlexAPI.GetServerResources(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).IncludeHttps(includeHttps).IncludeRelay(includeRelay).IncludeIPv6(includeIPv6).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlexTvV2PlexAPI.GetServerResources``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetServerResources`: []PlexDevice
	fmt.Fprintf(os.Stdout, "Response from `PlexTvV2PlexAPI.GetServerResources`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetServerResourcesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **includeHttps** | [**BoolInt**](BoolInt.md) | Include Https entries in the results | 
 **includeRelay** | [**BoolInt**](BoolInt.md) | Include relay connections in the results. An HTTPS connection is not necessarily a relay; inspect its relay flag. | 
 **includeIPv6** | [**BoolInt**](BoolInt.md) | Include IPv6 entries in the results | 

### Return type

[**[]PlexDevice**](PlexDevice.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

