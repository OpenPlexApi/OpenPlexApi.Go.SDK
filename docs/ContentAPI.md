# \ContentAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAlbums**](ContentAPI.md#GetAlbums) | **Get** /library/sections/{sectionId}/albums | Set section albums
[**GetAllLeaves**](ContentAPI.md#GetAllLeaves) | **Get** /library/sections/{sectionId}/allLeaves | Get section leaves
[**GetArts**](ContentAPI.md#GetArts) | **Get** /library/sections/{sectionId}/arts | Set section artwork
[**GetCategories**](ContentAPI.md#GetCategories) | **Get** /library/sections/{sectionId}/categories | Set section categories
[**GetCluster**](ContentAPI.md#GetCluster) | **Get** /library/sections/{sectionId}/cluster | Set section clusters
[**GetCollectionImage**](ContentAPI.md#GetCollectionImage) | **Get** /library/collections/{collectionId}/composite/{updatedAt} | Get a collection&#39;s image
[**GetCollectionItems**](ContentAPI.md#GetCollectionItems) | **Get** /library/collections/{collectionId}/items | Get items in a collection
[**GetFolders**](ContentAPI.md#GetFolders) | **Get** /library/sections/{sectionId}/location | Get all folder locations
[**GetMetadataItem**](ContentAPI.md#GetMetadataItem) | **Get** /library/metadata/{ids} | Get a metadata item
[**GetSonicPath**](ContentAPI.md#GetSonicPath) | **Get** /library/sections/{sectionId}/computePath | Similar tracks to transition from one to another
[**GetSonicallySimilar**](ContentAPI.md#GetSonicallySimilar) | **Get** /library/sections/{sectionId}/nearest | The nearest audio tracks
[**ListContent**](ContentAPI.md#ListContent) | **Get** /library/sections/{sectionId}/all | Get items in the section
[**ListMoments**](ContentAPI.md#ListMoments) | **Get** /library/sections/{sectionId}/moment | Set section moments



## GetAlbums

> MediaContainerWithMetadata GetAlbums(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Set section albums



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
	sectionId := int32(56) // int32 | Section identifier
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
	resp, r, err := apiClient.ContentAPI.GetAlbums(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetAlbums``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAlbums`: MediaContainerWithMetadata
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetAlbums`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAlbumsRequest struct via the builder pattern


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

### Return type

[**MediaContainerWithMetadata**](MediaContainerWithMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllLeaves

> SectionLeavesResponse GetAllLeaves(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexContainerStart(xPlexContainerStart).XPlexContainerSize(xPlexContainerSize).IncludeGuids(includeGuids).Sort(sort).Execute()

Get section leaves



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
	sectionId := int32(56) // int32 | Section identifier
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	xPlexContainerStart := int32(56) // int32 | Requested page offset, as sent by the pinned Tracearr getLibraryLeaves consumer. (optional)
	xPlexContainerSize := int32(56) // int32 | Requested page size; no server default is inferred from the consumer. (optional)
	includeGuids := int32(56) // int32 | Request external GUIDs for section leaves; this does not guarantee their presence on each item. (optional)
	sort := "sort_example" // string | Sort expression; the pinned Tracearr incremental-leaf consumer sends updatedAt:desc. No default or exhaustive sort-key set is inferred. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContentAPI.GetAllLeaves(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexContainerStart(xPlexContainerStart).XPlexContainerSize(xPlexContainerSize).IncludeGuids(includeGuids).Sort(sort).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetAllLeaves``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllLeaves`: SectionLeavesResponse
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetAllLeaves`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllLeavesRequest struct via the builder pattern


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
 **xPlexContainerStart** | **int32** | Requested page offset, as sent by the pinned Tracearr getLibraryLeaves consumer. | 
 **xPlexContainerSize** | **int32** | Requested page size; no server default is inferred from the consumer. | 
 **includeGuids** | **int32** | Request external GUIDs for section leaves; this does not guarantee their presence on each item. | 
 **sort** | **string** | Sort expression; the pinned Tracearr incremental-leaf consumer sends updatedAt:desc. No default or exhaustive sort-key set is inferred. | 

### Return type

[**SectionLeavesResponse**](SectionLeavesResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetArts

> MediaContainerWithArtwork GetArts(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Set section artwork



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
	sectionId := int32(56) // int32 | Section identifier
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
	resp, r, err := apiClient.ContentAPI.GetArts(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetArts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetArts`: MediaContainerWithArtwork
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetArts`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetArtsRequest struct via the builder pattern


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

### Return type

[**MediaContainerWithArtwork**](MediaContainerWithArtwork.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategories

> MediaContainerWithArtwork GetCategories(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Set section categories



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
	sectionId := int32(56) // int32 | Section identifier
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
	resp, r, err := apiClient.ContentAPI.GetCategories(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetCategories``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategories`: MediaContainerWithArtwork
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetCategories`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoriesRequest struct via the builder pattern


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

### Return type

[**MediaContainerWithArtwork**](MediaContainerWithArtwork.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCluster

> MediaContainerWithArtwork GetCluster(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Set section clusters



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
	sectionId := int32(56) // int32 | Section identifier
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
	resp, r, err := apiClient.ContentAPI.GetCluster(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetCluster``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCluster`: MediaContainerWithArtwork
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetCluster`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClusterRequest struct via the builder pattern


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

### Return type

[**MediaContainerWithArtwork**](MediaContainerWithArtwork.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCollectionImage

> *os.File GetCollectionImage(ctx, collectionId, updatedAt).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Composite(composite).Execute()

Get a collection's image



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
	collectionId := int32(56) // int32 | The collection id
	updatedAt := int32(56) // int32 | The update time of the image.  Used for busting cache.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	composite := *openapiclient.NewGetCollectionImageCompositeParameter() // GetCollectionImageCompositeParameter |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContentAPI.GetCollectionImage(context.Background(), collectionId, updatedAt).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Composite(composite).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetCollectionImage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCollectionImage`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetCollectionImage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**collectionId** | **int32** | The collection id | 
**updatedAt** | **int32** | The update time of the image.  Used for busting cache. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCollectionImageRequest struct via the builder pattern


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
 **composite** | [**GetCollectionImageCompositeParameter**](GetCollectionImageCompositeParameter.md) |  | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: image/jpeg, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCollectionItems

> MediaContainerWithMetadata GetCollectionItems(ctx, collectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get items in a collection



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
	collectionId := int32(56) // int32 | The collection id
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
	resp, r, err := apiClient.ContentAPI.GetCollectionItems(context.Background(), collectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetCollectionItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCollectionItems`: MediaContainerWithMetadata
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetCollectionItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**collectionId** | **int32** | The collection id | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCollectionItemsRequest struct via the builder pattern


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

### Return type

[**MediaContainerWithMetadata**](MediaContainerWithMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFolders

> LibraryLocationsResponse GetFolders(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get all folder locations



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
	sectionId := int32(56) // int32 | Section identifier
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
	resp, r, err := apiClient.ContentAPI.GetFolders(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetFolders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFolders`: LibraryLocationsResponse
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetFolders`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFoldersRequest struct via the builder pattern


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

### Return type

[**LibraryLocationsResponse**](LibraryLocationsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMetadataItem

> LibraryMetadataDetailResponse GetMetadataItem(ctx, ids).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexPmsApiVersion(xPlexPmsApiVersion).AsyncCheckFiles(asyncCheckFiles).AsyncRefreshLocalMediaAgent(asyncRefreshLocalMediaAgent).AsyncRefreshAnalysis(asyncRefreshAnalysis).CheckFiles(checkFiles).SkipRefresh(skipRefresh).CheckFileAvailability(checkFileAvailability).AsyncAugmentMetadata(asyncAugmentMetadata).AugmentCount(augmentCount).IncludeMarkers(includeMarkers).IncludeGuids(includeGuids).IncludeChapters(includeChapters).IncludeExternalMedia(includeExternalMedia).IncludeExtras(includeExtras).IncludeRelated(includeRelated).IncludeOnDeck(includeOnDeck).IncludePopularLeaves(includePopularLeaves).IncludeReviews(includeReviews).IncludeStations(includeStations).IncludeAllConcerts(includeAllConcerts).IncludeBandwidths(includeBandwidths).IncludeChildren(includeChildren).IncludeConcerts(includeConcerts).IncludeGeolocation(includeGeolocation).IncludeLoudnessRamps(includeLoudnessRamps).IncludePreferences(includePreferences).IncludeRelatedCount(includeRelatedCount).IncludeFields(includeFields).ExcludeElements(excludeElements).ExcludeFields(excludeFields).Execute()

Get a metadata item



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
	ids := "42,43" // string | Comma-separated list of IDs
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	xPlexPmsApiVersion := "1.0" // string | The PMS API version requested by the client. If omitted, the server assumes `0.0`. Use `1.0` for the published PMS API response customization behavior. (optional)
	asyncCheckFiles := openapiclient.BoolInt(0) // BoolInt | Determines if file check should be performed asynchronously.  An activity is created to indicate progress.  Default is false. (optional) (default to 0)
	asyncRefreshLocalMediaAgent := openapiclient.BoolInt(0) // BoolInt | Determines if local media agent refresh should be performed asynchronously.  An activity is created to indicate progress.  Default is false. (optional) (default to 0)
	asyncRefreshAnalysis := openapiclient.BoolInt(0) // BoolInt | Determines if analysis refresh should be performed asynchronously.  An activity is created to indicate progress.  Default is false. (optional) (default to 0)
	checkFiles := openapiclient.BoolInt(0) // BoolInt | Determines if file check should be performed synchronously.  Specifying `asyncCheckFiles` will cause this option to be ignored.  Default is false. (optional) (default to 0)
	skipRefresh := openapiclient.BoolInt(0) // BoolInt | Determines if synchronous local media agent and analysis refresh should be skipped.  Specifying async versions will cause synchronous versions to be skipped.  Default is false. (optional) (default to 0)
	checkFileAvailability := openapiclient.BoolInt(0) // BoolInt | Determines if file existence check should be performed synchronously.  Specifying `checkFiles` will imply this option.  Default is false. (optional) (default to 0)
	asyncAugmentMetadata := openapiclient.BoolInt(0) // BoolInt | Add metadata augmentations.  An activity is created to indicate progress.  Option will be ignored if specified by non-admin or if multiple metadata items are requested.  Default is false. (optional) (default to 0)
	augmentCount := openapiclient.BoolInt(0) // BoolInt | Number of augmentations to add.  Requires `asyncAugmentMetadata` to be specified. (optional) (default to 0)
	includeMarkers := true // bool | Include intro/credits marker fields when available; the field is omitted when unavailable or not included. (optional)
	includeGuids := true // bool | Request external IDs in `Guid`, a separate field from the item's `guid` string. On PMS 1.43.5.11079 a matched movie returned `Guid` even when the parameter was omitted or false. An unmatched movie had no `Guid` array when requested. (optional)
	includeChapters := true // bool | Include chapter data when available; chapter fields may otherwise be omitted. (optional)
	includeExternalMedia := true // bool | Include external/online media when available; the corresponding data may otherwise be omitted. (optional)
	includeExtras := true // bool | Include trailers, behind-the-scenes, and other extras when available. (optional)
	includeRelated := true // bool | Include related items when available. (optional)
	includeOnDeck := true // bool | Include On Deck data when available. (optional)
	includePopularLeaves := true // bool | Include popular episodes when available. (optional)
	includeReviews := true // bool | Include user reviews when available. (optional)
	includeStations := true // bool | Include radio station data when available. (optional)
	includeAllConcerts := int32(56) // int32 | All-concerts expansion selector supported by the pinned consumer. (optional)
	includeBandwidths := int32(56) // int32 | Bandwidth expansion selector supported by the pinned consumer. (optional)
	includeChildren := int32(56) // int32 | Child-item expansion selector supported by the pinned consumer. (optional)
	includeConcerts := int32(56) // int32 | Concert expansion selector supported by the pinned consumer. (optional)
	includeGeolocation := int32(56) // int32 | Geolocation expansion selector supported by the pinned consumer. (optional)
	includeLoudnessRamps := int32(56) // int32 | Loudness-ramp expansion selector supported by the pinned consumer. (optional)
	includePreferences := int32(56) // int32 | Preference expansion selector supported by the pinned consumer. (optional)
	includeRelatedCount := int32(56) // int32 | Related-item count selector supported by the pinned consumer. (optional)
	includeFields := "includeFields_example" // string | Comma-separated field selection supplied by the pinned consumer, for example thumbBlurHash,artBlurHash. (optional)
	excludeElements := "excludeElements_example" // string | Comma-separated list of response elements to omit. (optional)
	excludeFields := "excludeFields_example" // string | Comma-separated list of metadata fields to omit. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContentAPI.GetMetadataItem(context.Background(), ids).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexPmsApiVersion(xPlexPmsApiVersion).AsyncCheckFiles(asyncCheckFiles).AsyncRefreshLocalMediaAgent(asyncRefreshLocalMediaAgent).AsyncRefreshAnalysis(asyncRefreshAnalysis).CheckFiles(checkFiles).SkipRefresh(skipRefresh).CheckFileAvailability(checkFileAvailability).AsyncAugmentMetadata(asyncAugmentMetadata).AugmentCount(augmentCount).IncludeMarkers(includeMarkers).IncludeGuids(includeGuids).IncludeChapters(includeChapters).IncludeExternalMedia(includeExternalMedia).IncludeExtras(includeExtras).IncludeRelated(includeRelated).IncludeOnDeck(includeOnDeck).IncludePopularLeaves(includePopularLeaves).IncludeReviews(includeReviews).IncludeStations(includeStations).IncludeAllConcerts(includeAllConcerts).IncludeBandwidths(includeBandwidths).IncludeChildren(includeChildren).IncludeConcerts(includeConcerts).IncludeGeolocation(includeGeolocation).IncludeLoudnessRamps(includeLoudnessRamps).IncludePreferences(includePreferences).IncludeRelatedCount(includeRelatedCount).IncludeFields(includeFields).ExcludeElements(excludeElements).ExcludeFields(excludeFields).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetMetadataItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMetadataItem`: LibraryMetadataDetailResponse
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetMetadataItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ids** | **string** | Comma-separated list of IDs | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMetadataItemRequest struct via the builder pattern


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
 **xPlexPmsApiVersion** | **string** | The PMS API version requested by the client. If omitted, the server assumes &#x60;0.0&#x60;. Use &#x60;1.0&#x60; for the published PMS API response customization behavior. | 
 **asyncCheckFiles** | [**BoolInt**](BoolInt.md) | Determines if file check should be performed asynchronously.  An activity is created to indicate progress.  Default is false. | [default to 0]
 **asyncRefreshLocalMediaAgent** | [**BoolInt**](BoolInt.md) | Determines if local media agent refresh should be performed asynchronously.  An activity is created to indicate progress.  Default is false. | [default to 0]
 **asyncRefreshAnalysis** | [**BoolInt**](BoolInt.md) | Determines if analysis refresh should be performed asynchronously.  An activity is created to indicate progress.  Default is false. | [default to 0]
 **checkFiles** | [**BoolInt**](BoolInt.md) | Determines if file check should be performed synchronously.  Specifying &#x60;asyncCheckFiles&#x60; will cause this option to be ignored.  Default is false. | [default to 0]
 **skipRefresh** | [**BoolInt**](BoolInt.md) | Determines if synchronous local media agent and analysis refresh should be skipped.  Specifying async versions will cause synchronous versions to be skipped.  Default is false. | [default to 0]
 **checkFileAvailability** | [**BoolInt**](BoolInt.md) | Determines if file existence check should be performed synchronously.  Specifying &#x60;checkFiles&#x60; will imply this option.  Default is false. | [default to 0]
 **asyncAugmentMetadata** | [**BoolInt**](BoolInt.md) | Add metadata augmentations.  An activity is created to indicate progress.  Option will be ignored if specified by non-admin or if multiple metadata items are requested.  Default is false. | [default to 0]
 **augmentCount** | [**BoolInt**](BoolInt.md) | Number of augmentations to add.  Requires &#x60;asyncAugmentMetadata&#x60; to be specified. | [default to 0]
 **includeMarkers** | **bool** | Include intro/credits marker fields when available; the field is omitted when unavailable or not included. | 
 **includeGuids** | **bool** | Request external IDs in &#x60;Guid&#x60;, a separate field from the item&#39;s &#x60;guid&#x60; string. On PMS 1.43.5.11079 a matched movie returned &#x60;Guid&#x60; even when the parameter was omitted or false. An unmatched movie had no &#x60;Guid&#x60; array when requested. | 
 **includeChapters** | **bool** | Include chapter data when available; chapter fields may otherwise be omitted. | 
 **includeExternalMedia** | **bool** | Include external/online media when available; the corresponding data may otherwise be omitted. | 
 **includeExtras** | **bool** | Include trailers, behind-the-scenes, and other extras when available. | 
 **includeRelated** | **bool** | Include related items when available. | 
 **includeOnDeck** | **bool** | Include On Deck data when available. | 
 **includePopularLeaves** | **bool** | Include popular episodes when available. | 
 **includeReviews** | **bool** | Include user reviews when available. | 
 **includeStations** | **bool** | Include radio station data when available. | 
 **includeAllConcerts** | **int32** | All-concerts expansion selector supported by the pinned consumer. | 
 **includeBandwidths** | **int32** | Bandwidth expansion selector supported by the pinned consumer. | 
 **includeChildren** | **int32** | Child-item expansion selector supported by the pinned consumer. | 
 **includeConcerts** | **int32** | Concert expansion selector supported by the pinned consumer. | 
 **includeGeolocation** | **int32** | Geolocation expansion selector supported by the pinned consumer. | 
 **includeLoudnessRamps** | **int32** | Loudness-ramp expansion selector supported by the pinned consumer. | 
 **includePreferences** | **int32** | Preference expansion selector supported by the pinned consumer. | 
 **includeRelatedCount** | **int32** | Related-item count selector supported by the pinned consumer. | 
 **includeFields** | **string** | Comma-separated field selection supplied by the pinned consumer, for example thumbBlurHash,artBlurHash. | 
 **excludeElements** | **string** | Comma-separated list of response elements to omit. | 
 **excludeFields** | **string** | Comma-separated list of metadata fields to omit. | 

### Return type

[**LibraryMetadataDetailResponse**](LibraryMetadataDetailResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSonicPath

> MediaContainerWithMetadata GetSonicPath(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).StartID(startID).EndID(endID).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Count(count).MaxDistance(maxDistance).Execute()

Similar tracks to transition from one to another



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
	sectionId := int32(56) // int32 | Section identifier
	startID := int32(56) // int32 | The starting metadata item id
	endID := int32(56) // int32 | The ending metadata item id
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	count := int32(56) // int32 | Limit results to count items (optional)
	maxDistance := float32(8.14) // float32 | The maximum distance allowed along the path; defaults to 0.25 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContentAPI.GetSonicPath(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).StartID(startID).EndID(endID).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Count(count).MaxDistance(maxDistance).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetSonicPath``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSonicPath`: MediaContainerWithMetadata
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetSonicPath`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSonicPathRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 

 **startID** | **int32** | The starting metadata item id | 
 **endID** | **int32** | The ending metadata item id | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **count** | **int32** | Limit results to count items | 
 **maxDistance** | **float32** | The maximum distance allowed along the path; defaults to 0.25 | 

### Return type

[**MediaContainerWithMetadata**](MediaContainerWithMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSonicallySimilar

> MediaContainerWithMetadata GetSonicallySimilar(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).Values(values).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Type_(type_).Limit(limit).MaxDistance(maxDistance).Execute()

The nearest audio tracks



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
	sectionId := int32(56) // int32 | Section identifier
	values := []int32{int32(123)} // []int32 | The music analysis to center the search.  Typically obtained from the `musicAnalysis` of a track
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	type_ := int32(56) // int32 | The metadata type to fetch (should be 10 for audio track) (optional)
	limit := int32(56) // int32 | The limit of the number of items to fetch; defaults to 50 (optional)
	maxDistance := float32(8.14) // float32 | The maximum distance to search, defaults to 0.25 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContentAPI.GetSonicallySimilar(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).Values(values).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Type_(type_).Limit(limit).MaxDistance(maxDistance).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.GetSonicallySimilar``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSonicallySimilar`: MediaContainerWithMetadata
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.GetSonicallySimilar`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSonicallySimilarRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 

 **values** | **[]int32** | The music analysis to center the search.  Typically obtained from the &#x60;musicAnalysis&#x60; of a track | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **type_** | **int32** | The metadata type to fetch (should be 10 for audio track) | 
 **limit** | **int32** | The limit of the number of items to fetch; defaults to 50 | 
 **maxDistance** | **float32** | The maximum distance to search, defaults to 0.25 | 

### Return type

[**MediaContainerWithMetadata**](MediaContainerWithMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListContent

> LibrarySectionListingResponse ListContent(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexPmsApiVersion(xPlexPmsApiVersion).XPlexContainerStart(xPlexContainerStart).XPlexContainerSize(xPlexContainerSize).XPlexContainerStart2(xPlexContainerStart2).XPlexContainerSize2(xPlexContainerSize2).Type_(type_).Sort(sort).SourceType(sourceType).Group(group).Limit(limit).UpdatedAt(updatedAt).UpdatedAt2(updatedAt2).AddedAt(addedAt).AddedAt2(addedAt2).IncludeMeta(includeMeta).IncludeGuids(includeGuids).IncludeCollections(includeCollections).IncludeExternalMedia(includeExternalMedia).IncludeAdvanced(includeAdvanced).CheckFiles(checkFiles).IncludeRelated(includeRelated).IncludeExtras(includeExtras).IncludePopularLeaves(includePopularLeaves).IncludeConcerts(includeConcerts).IncludeOnDeck(includeOnDeck).IncludeChapters(includeChapters).IncludePreferences(includePreferences).IncludeBandwidths(includeBandwidths).IncludeLoudnessRamps(includeLoudnessRamps).IncludeStations(includeStations).IncludeExternalIds(includeExternalIds).IncludeReviews(includeReviews).IncludeCredits(includeCredits).IncludeArt(includeArt).IncludeThumb(includeThumb).IncludeBanner(includeBanner).IncludeTheme(includeTheme).IncludeFields(includeFields).ExcludeFields(excludeFields).AsyncAugmentMetadata(asyncAugmentMetadata).AsyncRefreshLocalMediaAgent(asyncRefreshLocalMediaAgent).Nocache(nocache).SkipRefresh(skipRefresh).IncludeOptionalElements(includeOptionalElements).ExcludeElements(excludeElements).Filters(filters).Unwatched(unwatched).Genre(genre).Studio(studio).ContentRating(contentRating).Resolution(resolution).Year(year).FirstCharacter(firstCharacter).Execute()

Get items in the section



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
	sectionId := int32(56) // int32 | The id of the section
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	xPlexPmsApiVersion := "1.0" // string | The PMS API version requested by the client. If omitted, the server assumes `0.0`. Use `1.0` for the published PMS API response customization behavior. (optional)
	xPlexContainerStart := int32(0) // int32 | The index of the first item to return. If not specified, the first item will be returned. If the number of items exceeds the limit, the response will be paginated. By default this is 0 (optional) (default to 0)
	xPlexContainerSize := int32(50) // int32 | Requested item count. The endpoint may impose a page size or return a different count. Where supported, use 0 to request the total without fetching items. (optional)
	xPlexContainerStart2 := int32(56) // int32 | Requested page offset using the header pagination form. (optional)
	xPlexContainerSize2 := int32(56) // int32 | Requested page size using the header pagination form. (optional)
	type_ := openapiclient.MediaType(1) // MediaType | The type of media to retrieve or filter by.  1 = movie 2 = show 3 = season 4 = episode 5 = trailer 7 = person 8 = artist 9 = album 10 = track 12 = clip 13 = photo 14 = photoalbum 15 = playlist 16 = playlistfolder 18 = collection  E.g. A movie library will not return anything with type 3 as there are no seasons for movie libraries (optional)
	sort := "titleSort:asc" // string | Comma-separated fields to sort by, with optional modifiers such as `:desc` or `:nullsLast`. (optional)
	sourceType := int32(56) // int32 | Default level to which fields refer in hierarchical media queries. (optional)
	group := "group_example" // string | Field to group results by. (optional)
	limit := int32(56) // int32 | Cap the result set before pagination. You can page within that set; the reported total, when present, is bounded by the cap. (optional)
	updatedAt := int64(1792000000) // int64 | Return current items whose updatedAt is strictly greater than this Unix timestamp in seconds. The query key is updatedAt>> (URL-encoded as updatedAt%3E%3E), for example updatedAt%3E%3E=1792000000. Items updated exactly at the supplied timestamp are excluded; overlap polling windows and deduplicate ratingKey values to avoid missing same-second updates. Verified for movies, episodes, and tracks on PMS 1.43.4.10903. Support on other server versions and library types may vary. This filters current items, not a durable change log: deleted items are not returned, and it does not guarantee that every file, part, or stream change updates the parent timestamp. (optional)
	updatedAt2 := int64(1792054845) // int64 | Return current items whose updatedAt is strictly less than this Unix timestamp in seconds. The query key is updatedAt<< (URL-encoded as updatedAt%3C%3C), for example updatedAt%3C%3C=1792054845. Items updated exactly at the supplied timestamp are excluded. Combine with updatedAt>> to request a bounded interval; both conditions must match. Verified for movies on PMS 1.43.4.10903. Support on other server versions and library types may vary. This filters current items and does not provide an atomic snapshot, a replay cursor, or deleted items. (optional)
	addedAt := int64(1791200000) // int64 | Return current items whose addedAt is strictly greater than this Unix timestamp in seconds. The query key is addedAt>> (URL-encoded as addedAt%3E%3E), for example addedAt%3E%3E=1791200000. Items added exactly at the supplied timestamp are excluded; overlap polling windows and deduplicate ratingKey values to avoid missing same-second additions. Verified for movies on PMS 1.43.4.10903. Support on other server versions and library types may vary. This filters surviving additions only; it does not identify later metadata updates or deleted items. (optional)
	addedAt2 := int64(1791252847) // int64 | Return current items whose addedAt is strictly less than this Unix timestamp in seconds. The query key is addedAt<< (URL-encoded as addedAt%3C%3C), for example addedAt%3C%3C=1791252847. Items added exactly at the supplied timestamp are excluded. Combine with addedAt>> to request a bounded interval; both conditions must match. Support on server versions and library types may vary. This filters surviving additions only; it does not identify later metadata updates or deleted items, or provide an atomic snapshot. (optional)
	includeMeta := openapiclient.BoolInt(0) // BoolInt | Request the optional MediaContainer.Meta object describing the result. Its absence does not mean the listing contains no items. (optional) (default to 0)
	includeGuids := openapiclient.BoolInt(0) // BoolInt | Request the optional `Guid` array of external IDs on each item. This is distinct from the item's `guid` string. On PMS 1.43.5.11079 a matched movie omitted `Guid` by default and returned it with `includeGuids=1`; an unmatched result omitted it even when requested. (optional) (default to 0)
	includeCollections := openapiclient.BoolInt(0) // BoolInt | Include collection items in results (optional) (default to 0)
	includeExternalMedia := openapiclient.BoolInt(0) // BoolInt | Include external or online media (optional) (default to 0)
	includeAdvanced := openapiclient.BoolInt(0) // BoolInt | Include advanced settings (optional) (default to 0)
	checkFiles := openapiclient.BoolInt(0) // BoolInt | Verify file existence (optional) (default to 0)
	includeRelated := openapiclient.BoolInt(0) // BoolInt | Include related items (optional) (default to 0)
	includeExtras := openapiclient.BoolInt(0) // BoolInt | Include trailers, behind-the-scenes, etc. (optional) (default to 0)
	includePopularLeaves := openapiclient.BoolInt(0) // BoolInt | Include popular episodes (optional) (default to 0)
	includeConcerts := openapiclient.BoolInt(0) // BoolInt | Include concert items (optional) (default to 0)
	includeOnDeck := openapiclient.BoolInt(0) // BoolInt | Include On Deck status (optional) (default to 0)
	includeChapters := openapiclient.BoolInt(0) // BoolInt | Include chapter markers (optional) (default to 0)
	includePreferences := openapiclient.BoolInt(0) // BoolInt | Include user preferences (optional) (default to 0)
	includeBandwidths := openapiclient.BoolInt(0) // BoolInt | Include bandwidth info (optional) (default to 0)
	includeLoudnessRamps := openapiclient.BoolInt(0) // BoolInt | Include loudness ramp data (optional) (default to 0)
	includeStations := openapiclient.BoolInt(0) // BoolInt | Include radio station data (optional) (default to 0)
	includeExternalIds := openapiclient.BoolInt(0) // BoolInt | Include external GUIDs (optional) (default to 0)
	includeReviews := openapiclient.BoolInt(0) // BoolInt | Include user reviews (optional) (default to 0)
	includeCredits := openapiclient.BoolInt(0) // BoolInt | Include full credits (optional) (default to 0)
	includeArt := openapiclient.BoolInt(0) // BoolInt | Force inclusion of artwork fields (optional) (default to 0)
	includeThumb := openapiclient.BoolInt(0) // BoolInt | Force inclusion of thumbnail fields (optional) (default to 0)
	includeBanner := openapiclient.BoolInt(0) // BoolInt | Force inclusion of banner fields (optional) (default to 0)
	includeTheme := openapiclient.BoolInt(0) // BoolInt | Force inclusion of theme fields (optional) (default to 0)
	includeFields := "ratingKey,updatedAt,size,totalSize,offset" // string | Comma-separated whitelist of fields to return. With PMS API version 1.0.0 or later, this projection also applies to container attributes. Include size,totalSize,offset alongside item fields when paging, for example ratingKey,updatedAt,size,totalSize,offset. Otherwise the response may omit the pagination attributes needed to determine whether the complete result has been retrieved. This filters attributes on nested objects too. For example, Genre can contain an empty object, and Media can contain only Part with its size. Use excludeElements to omit the elements themselves. (optional)
	excludeFields := "excludeFields_example" // string | Blacklist of fields to omit (optional)
	asyncAugmentMetadata := openapiclient.BoolInt(0) // BoolInt | Async metadata augmentation (optional) (default to 0)
	asyncRefreshLocalMediaAgent := openapiclient.BoolInt(0) // BoolInt | Async local media agent refresh (optional) (default to 0)
	nocache := openapiclient.BoolInt(0) // BoolInt | Bypass cache (optional) (default to 0)
	skipRefresh := openapiclient.BoolInt(0) // BoolInt | Skip synchronous refresh (optional) (default to 0)
	includeOptionalElements := "Stream" // string | Comma-separated list of optional elements to add to the response. Use `Stream` to request stream metadata within returned media parts. Unlike `includeElements`, this adds optional elements without excluding the normal response elements. (optional)
	excludeElements := "excludeElements_example" // string | Comma-separated list of elements to exclude from the response (optional)
	filters := "filters_example" // string | General filtering expression. (optional)
	unwatched := openapiclient.BoolInt(0) // BoolInt | Filter to unwatched only (1 = true). (optional) (default to 0)
	genre := "genre_example" // string | Filter by genre. (optional)
	studio := "studio_example" // string | Filter by studio. (optional)
	contentRating := "contentRating_example" // string | Filter by content rating. (optional)
	resolution := "resolution_example" // string | Filter by resolution. (optional)
	year := int32(56) // int32 | Filter by year. (optional)
	firstCharacter := "firstCharacter_example" // string | Filter by first character of title. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContentAPI.ListContent(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexPmsApiVersion(xPlexPmsApiVersion).XPlexContainerStart(xPlexContainerStart).XPlexContainerSize(xPlexContainerSize).XPlexContainerStart2(xPlexContainerStart2).XPlexContainerSize2(xPlexContainerSize2).Type_(type_).Sort(sort).SourceType(sourceType).Group(group).Limit(limit).UpdatedAt(updatedAt).UpdatedAt2(updatedAt2).AddedAt(addedAt).AddedAt2(addedAt2).IncludeMeta(includeMeta).IncludeGuids(includeGuids).IncludeCollections(includeCollections).IncludeExternalMedia(includeExternalMedia).IncludeAdvanced(includeAdvanced).CheckFiles(checkFiles).IncludeRelated(includeRelated).IncludeExtras(includeExtras).IncludePopularLeaves(includePopularLeaves).IncludeConcerts(includeConcerts).IncludeOnDeck(includeOnDeck).IncludeChapters(includeChapters).IncludePreferences(includePreferences).IncludeBandwidths(includeBandwidths).IncludeLoudnessRamps(includeLoudnessRamps).IncludeStations(includeStations).IncludeExternalIds(includeExternalIds).IncludeReviews(includeReviews).IncludeCredits(includeCredits).IncludeArt(includeArt).IncludeThumb(includeThumb).IncludeBanner(includeBanner).IncludeTheme(includeTheme).IncludeFields(includeFields).ExcludeFields(excludeFields).AsyncAugmentMetadata(asyncAugmentMetadata).AsyncRefreshLocalMediaAgent(asyncRefreshLocalMediaAgent).Nocache(nocache).SkipRefresh(skipRefresh).IncludeOptionalElements(includeOptionalElements).ExcludeElements(excludeElements).Filters(filters).Unwatched(unwatched).Genre(genre).Studio(studio).ContentRating(contentRating).Resolution(resolution).Year(year).FirstCharacter(firstCharacter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.ListContent``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListContent`: LibrarySectionListingResponse
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.ListContent`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | The id of the section | 

### Other Parameters

Other parameters are passed through a pointer to a apiListContentRequest struct via the builder pattern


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
 **xPlexPmsApiVersion** | **string** | The PMS API version requested by the client. If omitted, the server assumes &#x60;0.0&#x60;. Use &#x60;1.0&#x60; for the published PMS API response customization behavior. | 
 **xPlexContainerStart** | **int32** | The index of the first item to return. If not specified, the first item will be returned. If the number of items exceeds the limit, the response will be paginated. By default this is 0 | [default to 0]
 **xPlexContainerSize** | **int32** | Requested item count. The endpoint may impose a page size or return a different count. Where supported, use 0 to request the total without fetching items. | 
 **xPlexContainerStart2** | **int32** | Requested page offset using the header pagination form. | 
 **xPlexContainerSize2** | **int32** | Requested page size using the header pagination form. | 
 **type_** | [**MediaType**](MediaType.md) | The type of media to retrieve or filter by.  1 &#x3D; movie 2 &#x3D; show 3 &#x3D; season 4 &#x3D; episode 5 &#x3D; trailer 7 &#x3D; person 8 &#x3D; artist 9 &#x3D; album 10 &#x3D; track 12 &#x3D; clip 13 &#x3D; photo 14 &#x3D; photoalbum 15 &#x3D; playlist 16 &#x3D; playlistfolder 18 &#x3D; collection  E.g. A movie library will not return anything with type 3 as there are no seasons for movie libraries | 
 **sort** | **string** | Comma-separated fields to sort by, with optional modifiers such as &#x60;:desc&#x60; or &#x60;:nullsLast&#x60;. | 
 **sourceType** | **int32** | Default level to which fields refer in hierarchical media queries. | 
 **group** | **string** | Field to group results by. | 
 **limit** | **int32** | Cap the result set before pagination. You can page within that set; the reported total, when present, is bounded by the cap. | 
 **updatedAt** | **int64** | Return current items whose updatedAt is strictly greater than this Unix timestamp in seconds. The query key is updatedAt&gt;&gt; (URL-encoded as updatedAt%3E%3E), for example updatedAt%3E%3E&#x3D;1792000000. Items updated exactly at the supplied timestamp are excluded; overlap polling windows and deduplicate ratingKey values to avoid missing same-second updates. Verified for movies, episodes, and tracks on PMS 1.43.4.10903. Support on other server versions and library types may vary. This filters current items, not a durable change log: deleted items are not returned, and it does not guarantee that every file, part, or stream change updates the parent timestamp. | 
 **updatedAt2** | **int64** | Return current items whose updatedAt is strictly less than this Unix timestamp in seconds. The query key is updatedAt&lt;&lt; (URL-encoded as updatedAt%3C%3C), for example updatedAt%3C%3C&#x3D;1792054845. Items updated exactly at the supplied timestamp are excluded. Combine with updatedAt&gt;&gt; to request a bounded interval; both conditions must match. Verified for movies on PMS 1.43.4.10903. Support on other server versions and library types may vary. This filters current items and does not provide an atomic snapshot, a replay cursor, or deleted items. | 
 **addedAt** | **int64** | Return current items whose addedAt is strictly greater than this Unix timestamp in seconds. The query key is addedAt&gt;&gt; (URL-encoded as addedAt%3E%3E), for example addedAt%3E%3E&#x3D;1791200000. Items added exactly at the supplied timestamp are excluded; overlap polling windows and deduplicate ratingKey values to avoid missing same-second additions. Verified for movies on PMS 1.43.4.10903. Support on other server versions and library types may vary. This filters surviving additions only; it does not identify later metadata updates or deleted items. | 
 **addedAt2** | **int64** | Return current items whose addedAt is strictly less than this Unix timestamp in seconds. The query key is addedAt&lt;&lt; (URL-encoded as addedAt%3C%3C), for example addedAt%3C%3C&#x3D;1791252847. Items added exactly at the supplied timestamp are excluded. Combine with addedAt&gt;&gt; to request a bounded interval; both conditions must match. Support on server versions and library types may vary. This filters surviving additions only; it does not identify later metadata updates or deleted items, or provide an atomic snapshot. | 
 **includeMeta** | [**BoolInt**](BoolInt.md) | Request the optional MediaContainer.Meta object describing the result. Its absence does not mean the listing contains no items. | [default to 0]
 **includeGuids** | [**BoolInt**](BoolInt.md) | Request the optional &#x60;Guid&#x60; array of external IDs on each item. This is distinct from the item&#39;s &#x60;guid&#x60; string. On PMS 1.43.5.11079 a matched movie omitted &#x60;Guid&#x60; by default and returned it with &#x60;includeGuids&#x3D;1&#x60;; an unmatched result omitted it even when requested. | [default to 0]
 **includeCollections** | [**BoolInt**](BoolInt.md) | Include collection items in results | [default to 0]
 **includeExternalMedia** | [**BoolInt**](BoolInt.md) | Include external or online media | [default to 0]
 **includeAdvanced** | [**BoolInt**](BoolInt.md) | Include advanced settings | [default to 0]
 **checkFiles** | [**BoolInt**](BoolInt.md) | Verify file existence | [default to 0]
 **includeRelated** | [**BoolInt**](BoolInt.md) | Include related items | [default to 0]
 **includeExtras** | [**BoolInt**](BoolInt.md) | Include trailers, behind-the-scenes, etc. | [default to 0]
 **includePopularLeaves** | [**BoolInt**](BoolInt.md) | Include popular episodes | [default to 0]
 **includeConcerts** | [**BoolInt**](BoolInt.md) | Include concert items | [default to 0]
 **includeOnDeck** | [**BoolInt**](BoolInt.md) | Include On Deck status | [default to 0]
 **includeChapters** | [**BoolInt**](BoolInt.md) | Include chapter markers | [default to 0]
 **includePreferences** | [**BoolInt**](BoolInt.md) | Include user preferences | [default to 0]
 **includeBandwidths** | [**BoolInt**](BoolInt.md) | Include bandwidth info | [default to 0]
 **includeLoudnessRamps** | [**BoolInt**](BoolInt.md) | Include loudness ramp data | [default to 0]
 **includeStations** | [**BoolInt**](BoolInt.md) | Include radio station data | [default to 0]
 **includeExternalIds** | [**BoolInt**](BoolInt.md) | Include external GUIDs | [default to 0]
 **includeReviews** | [**BoolInt**](BoolInt.md) | Include user reviews | [default to 0]
 **includeCredits** | [**BoolInt**](BoolInt.md) | Include full credits | [default to 0]
 **includeArt** | [**BoolInt**](BoolInt.md) | Force inclusion of artwork fields | [default to 0]
 **includeThumb** | [**BoolInt**](BoolInt.md) | Force inclusion of thumbnail fields | [default to 0]
 **includeBanner** | [**BoolInt**](BoolInt.md) | Force inclusion of banner fields | [default to 0]
 **includeTheme** | [**BoolInt**](BoolInt.md) | Force inclusion of theme fields | [default to 0]
 **includeFields** | **string** | Comma-separated whitelist of fields to return. With PMS API version 1.0.0 or later, this projection also applies to container attributes. Include size,totalSize,offset alongside item fields when paging, for example ratingKey,updatedAt,size,totalSize,offset. Otherwise the response may omit the pagination attributes needed to determine whether the complete result has been retrieved. This filters attributes on nested objects too. For example, Genre can contain an empty object, and Media can contain only Part with its size. Use excludeElements to omit the elements themselves. | 
 **excludeFields** | **string** | Blacklist of fields to omit | 
 **asyncAugmentMetadata** | [**BoolInt**](BoolInt.md) | Async metadata augmentation | [default to 0]
 **asyncRefreshLocalMediaAgent** | [**BoolInt**](BoolInt.md) | Async local media agent refresh | [default to 0]
 **nocache** | [**BoolInt**](BoolInt.md) | Bypass cache | [default to 0]
 **skipRefresh** | [**BoolInt**](BoolInt.md) | Skip synchronous refresh | [default to 0]
 **includeOptionalElements** | **string** | Comma-separated list of optional elements to add to the response. Use &#x60;Stream&#x60; to request stream metadata within returned media parts. Unlike &#x60;includeElements&#x60;, this adds optional elements without excluding the normal response elements. | 
 **excludeElements** | **string** | Comma-separated list of elements to exclude from the response | 
 **filters** | **string** | General filtering expression. | 
 **unwatched** | [**BoolInt**](BoolInt.md) | Filter to unwatched only (1 &#x3D; true). | [default to 0]
 **genre** | **string** | Filter by genre. | 
 **studio** | **string** | Filter by studio. | 
 **contentRating** | **string** | Filter by content rating. | 
 **resolution** | **string** | Filter by resolution. | 
 **year** | **int32** | Filter by year. | 
 **firstCharacter** | **string** | Filter by first character of title. | 

### Return type

[**LibrarySectionListingResponse**](LibrarySectionListingResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMoments

> MediaContainerWithArtwork ListMoments(ctx, sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Set section moments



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
	sectionId := int32(56) // int32 | Section identifier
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
	resp, r, err := apiClient.ContentAPI.ListMoments(context.Background(), sectionId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContentAPI.ListMoments``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMoments`: MediaContainerWithArtwork
	fmt.Fprintf(os.Stdout, "Response from `ContentAPI.ListMoments`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**sectionId** | **int32** | Section identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMomentsRequest struct via the builder pattern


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

### Return type

[**MediaContainerWithArtwork**](MediaContainerWithArtwork.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

