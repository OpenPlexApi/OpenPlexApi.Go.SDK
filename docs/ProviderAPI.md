# \ProviderAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddProvider**](ProviderAPI.md#AddProvider) | **Post** /media/providers | Add a media provider
[**DeleteMediaProvider**](ProviderAPI.md#DeleteMediaProvider) | **Delete** /media/providers/{provider} | Delete a media provider
[**DeleteMetadataAgentProvider**](ProviderAPI.md#DeleteMetadataAgentProvider) | **Delete** /media/providers/metadata/{providerId} | Delete a metadata agent provider
[**DeleteMetadataAgentProviderGroup**](ProviderAPI.md#DeleteMetadataAgentProviderGroup) | **Delete** /media/providers/metadata/group/{groupId} | Delete a metadata agent provider group
[**DeleteMetadataAgentProviderGroupItem**](ProviderAPI.md#DeleteMetadataAgentProviderGroupItem) | **Delete** /media/providers/metadata/group/{groupId}/items/{providerId} | Delete a metadata agent provider group item
[**GetMetadataAgentProvider**](ProviderAPI.md#GetMetadataAgentProvider) | **Get** /media/providers/metadata/{providerId} | Get a metadata agent provider
[**GetMetadataAgentProviderGroup**](ProviderAPI.md#GetMetadataAgentProviderGroup) | **Get** /media/providers/metadata/group/{groupId} | Get a metadata agent provider group
[**GetMetadataAgentProviderGroups**](ProviderAPI.md#GetMetadataAgentProviderGroups) | **Get** /media/providers/metadata/group | Get metadata agent provider groups
[**GetMetadataAgentProviders**](ProviderAPI.md#GetMetadataAgentProviders) | **Get** /media/providers/metadata | Get metadata agent providers
[**ListProviders**](ProviderAPI.md#ListProviders) | **Get** /media/providers | Get the list of available media providers
[**PostMetadataAgentProviderGroups**](ProviderAPI.md#PostMetadataAgentProviderGroups) | **Post** /media/providers/metadata/group | Add a metadata agent provider group
[**PostMetadataAgentProviders**](ProviderAPI.md#PostMetadataAgentProviders) | **Post** /media/providers/metadata | Add a metadata agent provider
[**PutMetadataAgentProvider**](ProviderAPI.md#PutMetadataAgentProvider) | **Put** /media/providers/metadata/{providerId} | Modify a metadata agent provider
[**PutMetadataAgentProviderGroup**](ProviderAPI.md#PutMetadataAgentProviderGroup) | **Put** /media/providers/metadata/group/{groupId} | Modify a metadata agent provider group
[**PutMetadataAgentProviderGroupItem**](ProviderAPI.md#PutMetadataAgentProviderGroupItem) | **Put** /media/providers/metadata/group/{groupId}/items/{providerId} | Modify a metadata agent provider group&#39;s items
[**RefreshProviders**](ProviderAPI.md#RefreshProviders) | **Post** /media/providers/refresh | Refresh media providers



## AddProvider

> AddProvider(ctx).XPlexClientIdentifier(xPlexClientIdentifier).Url(url).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Add a media provider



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
	url := "url_example" // string | The URL of the media provider to add.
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
	r, err := apiClient.ProviderAPI.AddProvider(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).Url(url).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.AddProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAddProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **url** | **string** | The URL of the media provider to add. | 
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

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMediaProvider

> SuccessResponse DeleteMediaProvider(ctx, provider).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Delete a media provider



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
	provider := "provider_example" // string | The ID of the media provider to delete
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
	resp, r, err := apiClient.ProviderAPI.DeleteMediaProvider(context.Background(), provider).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.DeleteMediaProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteMediaProvider`: SuccessResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.DeleteMediaProvider`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** | The ID of the media provider to delete | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMediaProviderRequest struct via the builder pattern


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

[**SuccessResponse**](SuccessResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMetadataAgentProvider

> DeleteMetadataAgentProvider(ctx, providerId).Execute()

Delete a metadata agent provider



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
	providerId := int32(56) // int32 | Numeric identifier of the metadata provider.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ProviderAPI.DeleteMetadataAgentProvider(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.DeleteMetadataAgentProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **int32** | Numeric identifier of the metadata provider. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMetadataAgentProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMetadataAgentProviderGroup

> DeleteMetadataAgentProviderGroup(ctx, groupId).Execute()

Delete a metadata agent provider group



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
	groupId := int32(56) // int32 | Numeric identifier of the metadata provider group.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ProviderAPI.DeleteMetadataAgentProviderGroup(context.Background(), groupId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.DeleteMetadataAgentProviderGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **int32** | Numeric identifier of the metadata provider group. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMetadataAgentProviderGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMetadataAgentProviderGroupItem

> DeleteMetadataAgentProviderGroupItem(ctx, groupId, providerId).Execute()

Delete a metadata agent provider group item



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
	groupId := int32(56) // int32 | Numeric identifier of the metadata provider group.
	providerId := int32(56) // int32 | Numeric identifier of the metadata provider.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ProviderAPI.DeleteMetadataAgentProviderGroupItem(context.Background(), groupId, providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.DeleteMetadataAgentProviderGroupItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **int32** | Numeric identifier of the metadata provider group. | 
**providerId** | **int32** | Numeric identifier of the metadata provider. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMetadataAgentProviderGroupItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMetadataAgentProvider

> MetadataAgentProviderResponse GetMetadataAgentProvider(ctx, providerId).Execute()

Get a metadata agent provider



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
	providerId := int32(56) // int32 | Numeric identifier of the metadata provider.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.GetMetadataAgentProvider(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.GetMetadataAgentProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMetadataAgentProvider`: MetadataAgentProviderResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.GetMetadataAgentProvider`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **int32** | Numeric identifier of the metadata provider. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMetadataAgentProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetadataAgentProviderResponse**](MetadataAgentProviderResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMetadataAgentProviderGroup

> MetadataAgentProviderGroupResponse GetMetadataAgentProviderGroup(ctx, groupId).Execute()

Get a metadata agent provider group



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
	groupId := int32(56) // int32 | Numeric identifier of the metadata provider group.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.GetMetadataAgentProviderGroup(context.Background(), groupId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.GetMetadataAgentProviderGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMetadataAgentProviderGroup`: MetadataAgentProviderGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.GetMetadataAgentProviderGroup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **int32** | Numeric identifier of the metadata provider group. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMetadataAgentProviderGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetadataAgentProviderGroupResponse**](MetadataAgentProviderGroupResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMetadataAgentProviderGroups

> MetadataAgentProviderGroupResponse GetMetadataAgentProviderGroups(ctx).Execute()

Get metadata agent provider groups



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
	resp, r, err := apiClient.ProviderAPI.GetMetadataAgentProviderGroups(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.GetMetadataAgentProviderGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMetadataAgentProviderGroups`: MetadataAgentProviderGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.GetMetadataAgentProviderGroups`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetMetadataAgentProviderGroupsRequest struct via the builder pattern


### Return type

[**MetadataAgentProviderGroupResponse**](MetadataAgentProviderGroupResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMetadataAgentProviders

> MetadataAgentProviderResponse GetMetadataAgentProviders(ctx).MetadataTypes(metadataTypes).Execute()

Get metadata agent providers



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
	metadataTypes := []int32{int32(123)} // []int32 | Comma-separated numeric metadata types used to filter providers; if omitted, no type filter is applied. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.GetMetadataAgentProviders(context.Background()).MetadataTypes(metadataTypes).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.GetMetadataAgentProviders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMetadataAgentProviders`: MetadataAgentProviderResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.GetMetadataAgentProviders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetMetadataAgentProvidersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metadataTypes** | **[]int32** | Comma-separated numeric metadata types used to filter providers; if omitted, no type filter is applied. | 

### Return type

[**MetadataAgentProviderResponse**](MetadataAgentProviderResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListProviders

> ProvidersResponse ListProviders(ctx).IncludeStorage(includeStorage).Execute()

Get the list of available media providers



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
	includeStorage := int32(56) // int32 | Request library duration/storage totals, as sent by LibrarySection._getTotalDurationStorage in Python PlexAPI revision 2423fbfff7cb293b58dc2007806dfdeb3233e2bd. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.ListProviders(context.Background()).IncludeStorage(includeStorage).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.ListProviders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListProviders`: ProvidersResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.ListProviders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListProvidersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **includeStorage** | **int32** | Request library duration/storage totals, as sent by LibrarySection._getTotalDurationStorage in Python PlexAPI revision 2423fbfff7cb293b58dc2007806dfdeb3233e2bd. | 

### Return type

[**ProvidersResponse**](ProvidersResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostMetadataAgentProviderGroups

> MetadataAgentProviderGroupResponse PostMetadataAgentProviderGroups(ctx).Title(title).PrimaryIdentifier(primaryIdentifier).Execute()

Add a metadata agent provider group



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
	title := "title_example" // string | Title of the provider group.
	primaryIdentifier := "primaryIdentifier_example" // string | Identifier of the provider that will be primary for the group.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.PostMetadataAgentProviderGroups(context.Background()).Title(title).PrimaryIdentifier(primaryIdentifier).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.PostMetadataAgentProviderGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostMetadataAgentProviderGroups`: MetadataAgentProviderGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.PostMetadataAgentProviderGroups`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPostMetadataAgentProviderGroupsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **title** | **string** | Title of the provider group. | 
 **primaryIdentifier** | **string** | Identifier of the provider that will be primary for the group. | 

### Return type

[**MetadataAgentProviderGroupResponse**](MetadataAgentProviderGroupResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostMetadataAgentProviders

> MetadataAgentProviderResponse PostMetadataAgentProviders(ctx).Uri(uri).Execute()

Add a metadata agent provider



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
	uri := "uri_example" // string | URI of the metadata provider to register.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.PostMetadataAgentProviders(context.Background()).Uri(uri).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.PostMetadataAgentProviders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostMetadataAgentProviders`: MetadataAgentProviderResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.PostMetadataAgentProviders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPostMetadataAgentProvidersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **uri** | **string** | URI of the metadata provider to register. | 

### Return type

[**MetadataAgentProviderResponse**](MetadataAgentProviderResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PutMetadataAgentProvider

> MetadataAgentProviderResponse PutMetadataAgentProvider(ctx, providerId).Uri(uri).Execute()

Modify a metadata agent provider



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
	providerId := int32(56) // int32 | Numeric identifier of the metadata provider.
	uri := "uri_example" // string | New URI of the metadata provider. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.PutMetadataAgentProvider(context.Background(), providerId).Uri(uri).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.PutMetadataAgentProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PutMetadataAgentProvider`: MetadataAgentProviderResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.PutMetadataAgentProvider`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **int32** | Numeric identifier of the metadata provider. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPutMetadataAgentProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **uri** | **string** | New URI of the metadata provider. | 

### Return type

[**MetadataAgentProviderResponse**](MetadataAgentProviderResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PutMetadataAgentProviderGroup

> MetadataAgentProviderGroupResponse PutMetadataAgentProviderGroup(ctx, groupId).Title(title).Execute()

Modify a metadata agent provider group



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
	groupId := int32(56) // int32 | Numeric identifier of the metadata provider group.
	title := "title_example" // string | New title of the provider group. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.PutMetadataAgentProviderGroup(context.Background(), groupId).Title(title).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.PutMetadataAgentProviderGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PutMetadataAgentProviderGroup`: MetadataAgentProviderGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.PutMetadataAgentProviderGroup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **int32** | Numeric identifier of the metadata provider group. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPutMetadataAgentProviderGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **title** | **string** | New title of the provider group. | 

### Return type

[**MetadataAgentProviderGroupResponse**](MetadataAgentProviderGroupResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PutMetadataAgentProviderGroupItem

> MetadataAgentProviderGroupItemResponse PutMetadataAgentProviderGroupItem(ctx, groupId, providerId).After(after).Execute()

Modify a metadata agent provider group's items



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
	groupId := int32(56) // int32 | Numeric identifier of the metadata provider group.
	providerId := int32(56) // int32 | Numeric identifier of the metadata provider.
	after := float32(8.14) // float32 | ID of the group item to place this item after; movement applies only to existing group items; `-1` places it first. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProviderAPI.PutMetadataAgentProviderGroupItem(context.Background(), groupId, providerId).After(after).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.PutMetadataAgentProviderGroupItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PutMetadataAgentProviderGroupItem`: MetadataAgentProviderGroupItemResponse
	fmt.Fprintf(os.Stdout, "Response from `ProviderAPI.PutMetadataAgentProviderGroupItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **int32** | Numeric identifier of the metadata provider group. | 
**providerId** | **int32** | Numeric identifier of the metadata provider. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPutMetadataAgentProviderGroupItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **after** | **float32** | ID of the group item to place this item after; movement applies only to existing group items; &#x60;-1&#x60; places it first. | 

### Return type

[**MetadataAgentProviderGroupItemResponse**](MetadataAgentProviderGroupItemResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RefreshProviders

> RefreshProviders(ctx).Execute()

Refresh media providers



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
	r, err := apiClient.ProviderAPI.RefreshProviders(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProviderAPI.RefreshProviders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiRefreshProvidersRequest struct via the builder pattern


### Return type

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

