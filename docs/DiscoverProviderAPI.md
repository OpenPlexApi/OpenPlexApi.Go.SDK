# \DiscoverProviderAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddToWatchlist**](DiscoverProviderAPI.md#AddToWatchlist) | **Put** /actions/addToWatchlist | Add to Watchlist
[**GetWatchlist**](DiscoverProviderAPI.md#GetWatchlist) | **Get** /library/sections/watchlist/all | Get Watchlist
[**RemoveFromWatchlist**](DiscoverProviderAPI.md#RemoveFromWatchlist) | **Put** /actions/removeFromWatchlist | Remove from Watchlist
[**SearchDiscover**](DiscoverProviderAPI.md#SearchDiscover) | **Get** /library/search | Search Discover



## AddToWatchlist

> WatchlistMutationResponse AddToWatchlist(ctx).XPlexClientIdentifier(xPlexClientIdentifier).RatingKey(ratingKey).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Add to Watchlist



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
	ratingKey := "ratingKey_example" // string | Discover catalog item ID (the last segment of its Plex GUID).
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DiscoverProviderAPI.AddToWatchlist(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).RatingKey(ratingKey).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DiscoverProviderAPI.AddToWatchlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddToWatchlist`: WatchlistMutationResponse
	fmt.Fprintf(os.Stdout, "Response from `DiscoverProviderAPI.AddToWatchlist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAddToWatchlistRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **ratingKey** | **string** | Discover catalog item ID (the last segment of its Plex GUID). | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 

### Return type

[**WatchlistMutationResponse**](WatchlistMutationResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetWatchlist

> WatchlistResponse GetWatchlist(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).IncludeCollections(includeCollections).IncludeExternalMedia(includeExternalMedia).Sort(sort).Type_(type_).Execute()

Get Watchlist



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
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	includeCollections := int32(1) // int32 | Collection expansion selector; the pinned consumer sends 1. (optional)
	includeExternalMedia := int32(1) // int32 | External-media expansion selector; the pinned consumer sends 1. (optional)
	sort := "watchlistedAt:desc" // string | Sort expression such as watchlistedAt:desc, titleSort:asc, originallyAvailableAt:desc or rating:desc. These are consumer-documented examples, not an exhaustive enum. (optional)
	type_ := int32(1) // int32 | Numeric metadata type used by the consumer to filter movie or show results. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DiscoverProviderAPI.GetWatchlist(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).IncludeCollections(includeCollections).IncludeExternalMedia(includeExternalMedia).Sort(sort).Type_(type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DiscoverProviderAPI.GetWatchlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWatchlist`: WatchlistResponse
	fmt.Fprintf(os.Stdout, "Response from `DiscoverProviderAPI.GetWatchlist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetWatchlistRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **includeCollections** | **int32** | Collection expansion selector; the pinned consumer sends 1. | 
 **includeExternalMedia** | **int32** | External-media expansion selector; the pinned consumer sends 1. | 
 **sort** | **string** | Sort expression such as watchlistedAt:desc, titleSort:asc, originallyAvailableAt:desc or rating:desc. These are consumer-documented examples, not an exhaustive enum. | 
 **type_** | **int32** | Numeric metadata type used by the consumer to filter movie or show results. | 

### Return type

[**WatchlistResponse**](WatchlistResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveFromWatchlist

> WatchlistMutationResponse RemoveFromWatchlist(ctx).XPlexClientIdentifier(xPlexClientIdentifier).RatingKey(ratingKey).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Remove from Watchlist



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
	ratingKey := "ratingKey_example" // string | Discover catalog item ID (the last segment of its Plex GUID).
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DiscoverProviderAPI.RemoveFromWatchlist(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).RatingKey(ratingKey).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DiscoverProviderAPI.RemoveFromWatchlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RemoveFromWatchlist`: WatchlistMutationResponse
	fmt.Fprintf(os.Stdout, "Response from `DiscoverProviderAPI.RemoveFromWatchlist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRemoveFromWatchlistRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **ratingKey** | **string** | Discover catalog item ID (the last segment of its Plex GUID). | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 

### Return type

[**WatchlistMutationResponse**](WatchlistMutationResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchDiscover

> DiscoverSearchResponse SearchDiscover(ctx).XPlexClientIdentifier(xPlexClientIdentifier).SearchTypes(searchTypes).SearchProviders(searchProviders).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Query(query).Limit(limit).IncludeMetadata(includeMetadata).Execute()

Search Discover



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
	searchTypes := "movies,tv" // string | Types of content to search for
	searchProviders := "discover,PLEXAVOD,PLEXTVOD" // string | Providers to include in the search
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	query := "query_example" // string | The search query string (optional)
	limit := int32(56) // int32 | Maximum number of items to return (optional) (default to 10)
	includeMetadata := int32(56) // int32 | Include metadata in the search results (optional) (default to 1)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DiscoverProviderAPI.SearchDiscover(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).SearchTypes(searchTypes).SearchProviders(searchProviders).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Query(query).Limit(limit).IncludeMetadata(includeMetadata).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DiscoverProviderAPI.SearchDiscover``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchDiscover`: DiscoverSearchResponse
	fmt.Fprintf(os.Stdout, "Response from `DiscoverProviderAPI.SearchDiscover`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchDiscoverRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **searchTypes** | **string** | Types of content to search for | 
 **searchProviders** | **string** | Providers to include in the search | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **query** | **string** | The search query string | 
 **limit** | **int32** | Maximum number of items to return | [default to 10]
 **includeMetadata** | **int32** | Include metadata in the search results | [default to 1]

### Return type

[**DiscoverSearchResponse**](DiscoverSearchResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

