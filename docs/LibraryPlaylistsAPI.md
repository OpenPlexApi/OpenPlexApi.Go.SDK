# \LibraryPlaylistsAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddPlaylistItems**](LibraryPlaylistsAPI.md#AddPlaylistItems) | **Put** /playlists/{playlistId}/items | Adding to  a Playlist
[**ClearPlaylistItems**](LibraryPlaylistsAPI.md#ClearPlaylistItems) | **Delete** /playlists/{playlistId}/items | Clearing a playlist
[**CreatePlaylist**](LibraryPlaylistsAPI.md#CreatePlaylist) | **Post** /playlists | Create a Playlist
[**DeletePlaylist**](LibraryPlaylistsAPI.md#DeletePlaylist) | **Delete** /playlists/{playlistId} | Delete a Playlist
[**DeletePlaylistItem**](LibraryPlaylistsAPI.md#DeletePlaylistItem) | **Delete** /playlists/{playlistId}/items/{generatorId} | Delete a Generator
[**GetPlaylistGenerator**](LibraryPlaylistsAPI.md#GetPlaylistGenerator) | **Get** /playlists/{playlistId}/items/{generatorId} | Get a playlist generator
[**GetPlaylistGeneratorItems**](LibraryPlaylistsAPI.md#GetPlaylistGeneratorItems) | **Get** /playlists/{playlistId}/items/{generatorId}/items | Get a playlist generator&#39;s items
[**GetPlaylistGenerators**](LibraryPlaylistsAPI.md#GetPlaylistGenerators) | **Get** /playlists/{playlistId}/generators | Get a playlist&#39;s generators
[**ModifyPlaylistGenerator**](LibraryPlaylistsAPI.md#ModifyPlaylistGenerator) | **Put** /playlists/{playlistId}/items/{generatorId} | Modify a Generator
[**MovePlaylistItem**](LibraryPlaylistsAPI.md#MovePlaylistItem) | **Put** /playlists/{playlistId}/items/{playlistItemId}/move | Moving items in a playlist
[**RefreshPlaylist**](LibraryPlaylistsAPI.md#RefreshPlaylist) | **Put** /playlists/{playlistId}/items/{generatorId}/{metadataId}/{action} | Reprocess a generator
[**UpdatePlaylist**](LibraryPlaylistsAPI.md#UpdatePlaylist) | **Put** /playlists/{playlistId} | Editing a Playlist
[**UploadPlaylist**](LibraryPlaylistsAPI.md#UploadPlaylist) | **Post** /playlists/upload | Import server-side playlists



## AddPlaylistItems

> MediaContainerWithPlaylistMetadata AddPlaylistItems(ctx, playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlayQueueID(playQueueID).ItemType(itemType).ItemTitle(itemTitle).ItemTarget(itemTarget).ItemTargetTagID(itemTargetTagID).ItemLocationID(itemLocationID).ItemLocationUri(itemLocationUri).ItemDeviceProfile(itemDeviceProfile).ItemPolicyScope(itemPolicyScope).ItemPolicyValue(itemPolicyValue).ItemPolicyUnwatched(itemPolicyUnwatched).ItemMediaSettingsVideoQuality(itemMediaSettingsVideoQuality).ItemMediaSettingsVideoResolution(itemMediaSettingsVideoResolution).ItemMediaSettingsMaxVideoBitrate(itemMediaSettingsMaxVideoBitrate).ItemMediaSettingsAudioBoost(itemMediaSettingsAudioBoost).ItemMediaSettingsSubtitleSize(itemMediaSettingsSubtitleSize).ItemMediaSettingsMusicBitrate(itemMediaSettingsMusicBitrate).ItemMediaSettingsPhotoQuality(itemMediaSettingsPhotoQuality).ItemMediaSettingsPhotoResolution(itemMediaSettingsPhotoResolution).Execute()

Adding to  a Playlist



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
	playlistId := int32(56) // int32 | The ID of the playlist
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	uri := "uri_example" // string | The content URI for the playlist. (optional)
	playQueueID := int32(56) // int32 | The play queue to add to a playlist. (optional)
	itemType := int32(56) // int32 | Optimizer generator type; the pinned consumer sends 42. (optional)
	itemTitle := "itemTitle_example" // string | Title of the optimized version. (optional)
	itemTarget := "itemTarget_example" // string | Target profile name, or empty when selecting a target tag. (optional)
	itemTargetTagID := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Target tag identifier, or an empty value for a custom profile. (optional)
	itemLocationID := int32(56) // int32 | Library location identifier; -1 selects the original item's folder in the pinned consumer. (optional)
	itemLocationUri := "itemLocationUri_example" // string | Library URI selecting the source item or directory. (optional)
	itemDeviceProfile := "itemDeviceProfile_example" // string | Device profile for a custom optimization target. (optional)
	itemPolicyScope := "itemPolicyScope_example" // string | Optimization policy scope emitted by the pinned consumer. (optional)
	itemPolicyValue := int32(56) // int32 | Number of items for a count policy; the consumer sends 0 for an unlimited policy. (optional)
	itemPolicyUnwatched := int32(56) // int32 | Restrict optimization to unwatched items when 1. (optional)
	itemMediaSettingsVideoQuality := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Video quality setting, or empty for original quality. (optional)
	itemMediaSettingsVideoResolution := "itemMediaSettingsVideoResolution_example" // string | Video resolution setting, or empty for original quality. (optional)
	itemMediaSettingsMaxVideoBitrate := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Maximum video bitrate setting, or empty for original quality. (optional)
	itemMediaSettingsAudioBoost := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Audio boost setting; the pinned video consumer sends an empty value. (optional)
	itemMediaSettingsSubtitleSize := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Subtitle size setting; the pinned video consumer sends an empty value. (optional)
	itemMediaSettingsMusicBitrate := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Music bitrate setting; the pinned video consumer sends an empty value. (optional)
	itemMediaSettingsPhotoQuality := openapiclient.addPlaylistItems_Item_targetTagID__parameter{Int32: new(int32)} // AddPlaylistItemsItemTargetTagIDParameter | Photo quality setting; the pinned video consumer sends an empty value. (optional)
	itemMediaSettingsPhotoResolution := "itemMediaSettingsPhotoResolution_example" // string | Photo resolution setting; the pinned video consumer sends an empty value. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LibraryPlaylistsAPI.AddPlaylistItems(context.Background(), playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlayQueueID(playQueueID).ItemType(itemType).ItemTitle(itemTitle).ItemTarget(itemTarget).ItemTargetTagID(itemTargetTagID).ItemLocationID(itemLocationID).ItemLocationUri(itemLocationUri).ItemDeviceProfile(itemDeviceProfile).ItemPolicyScope(itemPolicyScope).ItemPolicyValue(itemPolicyValue).ItemPolicyUnwatched(itemPolicyUnwatched).ItemMediaSettingsVideoQuality(itemMediaSettingsVideoQuality).ItemMediaSettingsVideoResolution(itemMediaSettingsVideoResolution).ItemMediaSettingsMaxVideoBitrate(itemMediaSettingsMaxVideoBitrate).ItemMediaSettingsAudioBoost(itemMediaSettingsAudioBoost).ItemMediaSettingsSubtitleSize(itemMediaSettingsSubtitleSize).ItemMediaSettingsMusicBitrate(itemMediaSettingsMusicBitrate).ItemMediaSettingsPhotoQuality(itemMediaSettingsPhotoQuality).ItemMediaSettingsPhotoResolution(itemMediaSettingsPhotoResolution).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.AddPlaylistItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddPlaylistItems`: MediaContainerWithPlaylistMetadata
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.AddPlaylistItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddPlaylistItemsRequest struct via the builder pattern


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
 **uri** | **string** | The content URI for the playlist. | 
 **playQueueID** | **int32** | The play queue to add to a playlist. | 
 **itemType** | **int32** | Optimizer generator type; the pinned consumer sends 42. | 
 **itemTitle** | **string** | Title of the optimized version. | 
 **itemTarget** | **string** | Target profile name, or empty when selecting a target tag. | 
 **itemTargetTagID** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Target tag identifier, or an empty value for a custom profile. | 
 **itemLocationID** | **int32** | Library location identifier; -1 selects the original item&#39;s folder in the pinned consumer. | 
 **itemLocationUri** | **string** | Library URI selecting the source item or directory. | 
 **itemDeviceProfile** | **string** | Device profile for a custom optimization target. | 
 **itemPolicyScope** | **string** | Optimization policy scope emitted by the pinned consumer. | 
 **itemPolicyValue** | **int32** | Number of items for a count policy; the consumer sends 0 for an unlimited policy. | 
 **itemPolicyUnwatched** | **int32** | Restrict optimization to unwatched items when 1. | 
 **itemMediaSettingsVideoQuality** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Video quality setting, or empty for original quality. | 
 **itemMediaSettingsVideoResolution** | **string** | Video resolution setting, or empty for original quality. | 
 **itemMediaSettingsMaxVideoBitrate** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Maximum video bitrate setting, or empty for original quality. | 
 **itemMediaSettingsAudioBoost** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Audio boost setting; the pinned video consumer sends an empty value. | 
 **itemMediaSettingsSubtitleSize** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Subtitle size setting; the pinned video consumer sends an empty value. | 
 **itemMediaSettingsMusicBitrate** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Music bitrate setting; the pinned video consumer sends an empty value. | 
 **itemMediaSettingsPhotoQuality** | [**AddPlaylistItemsItemTargetTagIDParameter**](AddPlaylistItemsItemTargetTagIDParameter.md) | Photo quality setting; the pinned video consumer sends an empty value. | 
 **itemMediaSettingsPhotoResolution** | **string** | Photo resolution setting; the pinned video consumer sends an empty value. | 

### Return type

[**MediaContainerWithPlaylistMetadata**](MediaContainerWithPlaylistMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClearPlaylistItems

> MediaContainerWithPlaylistMetadata ClearPlaylistItems(ctx, playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Clearing a playlist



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
	playlistId := int32(42) // int32 | The ID of the playlist.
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
	resp, r, err := apiClient.LibraryPlaylistsAPI.ClearPlaylistItems(context.Background(), playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.ClearPlaylistItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClearPlaylistItems`: MediaContainerWithPlaylistMetadata
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.ClearPlaylistItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiClearPlaylistItemsRequest struct via the builder pattern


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

[**MediaContainerWithPlaylistMetadata**](MediaContainerWithPlaylistMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreatePlaylist

> MediaContainerWithPlaylistMetadata CreatePlaylist(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlayQueueID(playQueueID).Execute()

Create a Playlist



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
	uri := "uri_example" // string | The content URI for what we're playing (e.g. `library://...`). (optional)
	playQueueID := int32(56) // int32 | To create a playlist from an existing play queue. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LibraryPlaylistsAPI.CreatePlaylist(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlayQueueID(playQueueID).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.CreatePlaylist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreatePlaylist`: MediaContainerWithPlaylistMetadata
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.CreatePlaylist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreatePlaylistRequest struct via the builder pattern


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
 **uri** | **string** | The content URI for what we&#39;re playing (e.g. &#x60;library://...&#x60;). | 
 **playQueueID** | **int32** | To create a playlist from an existing play queue. | 

### Return type

[**MediaContainerWithPlaylistMetadata**](MediaContainerWithPlaylistMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeletePlaylist

> DeletePlaylist(ctx, playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Delete a Playlist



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
	playlistId := int32(42) // int32 | The ID of the playlist.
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
	r, err := apiClient.LibraryPlaylistsAPI.DeletePlaylist(context.Background(), playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.DeletePlaylist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePlaylistRequest struct via the builder pattern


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

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeletePlaylistItem

> MediaContainerWithPlaylistMetadata DeletePlaylistItem(ctx, playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Delete a Generator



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
	playlistId := int32(42) // int32 | The ID of the playlist.
	generatorId := int32(7) // int32 | The ID of the generator within the playlist.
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
	resp, r, err := apiClient.LibraryPlaylistsAPI.DeletePlaylistItem(context.Background(), playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.DeletePlaylistItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePlaylistItem`: MediaContainerWithPlaylistMetadata
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.DeletePlaylistItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 
**generatorId** | **int32** | The ID of the generator within the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePlaylistItemRequest struct via the builder pattern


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

[**MediaContainerWithPlaylistMetadata**](MediaContainerWithPlaylistMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPlaylistGenerator

> PlaylistGeneratorResponse GetPlaylistGenerator(ctx, playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get a playlist generator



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
	playlistId := int32(42) // int32 | The ID of the playlist.
	generatorId := int32(7) // int32 | The ID of the generator within the playlist.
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
	resp, r, err := apiClient.LibraryPlaylistsAPI.GetPlaylistGenerator(context.Background(), playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.GetPlaylistGenerator``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPlaylistGenerator`: PlaylistGeneratorResponse
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.GetPlaylistGenerator`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 
**generatorId** | **int32** | The ID of the generator within the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPlaylistGeneratorRequest struct via the builder pattern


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

[**PlaylistGeneratorResponse**](PlaylistGeneratorResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPlaylistGeneratorItems

> GeneratorItemsResponse GetPlaylistGeneratorItems(ctx, playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get a playlist generator's items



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
	playlistId := int32(42) // int32 | The ID of the playlist.
	generatorId := int32(7) // int32 | The ID of the generator within the playlist.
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
	resp, r, err := apiClient.LibraryPlaylistsAPI.GetPlaylistGeneratorItems(context.Background(), playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.GetPlaylistGeneratorItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPlaylistGeneratorItems`: GeneratorItemsResponse
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.GetPlaylistGeneratorItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 
**generatorId** | **int32** | The ID of the generator within the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPlaylistGeneratorItemsRequest struct via the builder pattern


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

[**GeneratorItemsResponse**](GeneratorItemsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPlaylistGenerators

> PlaylistGeneratorsResponse GetPlaylistGenerators(ctx, playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get a playlist's generators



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
	playlistId := int32(42) // int32 | The ID of the playlist.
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
	resp, r, err := apiClient.LibraryPlaylistsAPI.GetPlaylistGenerators(context.Background(), playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.GetPlaylistGenerators``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPlaylistGenerators`: PlaylistGeneratorsResponse
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.GetPlaylistGenerators`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPlaylistGeneratorsRequest struct via the builder pattern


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

[**PlaylistGeneratorsResponse**](PlaylistGeneratorsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyPlaylistGenerator

> MediaContainerWithPlaylistMetadata ModifyPlaylistGenerator(ctx, playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Item(item).Execute()

Modify a Generator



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
	playlistId := int32(42) // int32 | The ID of the playlist.
	generatorId := int32(7) // int32 | The ID of the generator within the playlist.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	item := *openapiclient.NewModifyPlaylistGeneratorItemParameter() // ModifyPlaylistGeneratorItemParameter | Note: OpenAPI cannot properly render this query parameter example ([See GHI](https://github.com/OAI/OpenAPI-Specification/issues/1706)).  It should be rendered as:  Item[type]=42&Item[title]=Jack-Jack Attack&Item[target]=&Item[targetTagID]=1&Item[locationID]=-1&Item[Location][uri]=library://82503060-0d68-4603-b594-8b071d54819e/item//library/metadata/146&Item[Policy][scope]=all&Item[Policy][value]=&Item[Policy][unwatched]=0 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LibraryPlaylistsAPI.ModifyPlaylistGenerator(context.Background(), playlistId, generatorId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Item(item).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.ModifyPlaylistGenerator``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPlaylistGenerator`: MediaContainerWithPlaylistMetadata
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.ModifyPlaylistGenerator`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 
**generatorId** | **int32** | The ID of the generator within the playlist. | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyPlaylistGeneratorRequest struct via the builder pattern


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
 **item** | [**ModifyPlaylistGeneratorItemParameter**](ModifyPlaylistGeneratorItemParameter.md) | Note: OpenAPI cannot properly render this query parameter example ([See GHI](https://github.com/OAI/OpenAPI-Specification/issues/1706)).  It should be rendered as:  Item[type]&#x3D;42&amp;Item[title]&#x3D;Jack-Jack Attack&amp;Item[target]&#x3D;&amp;Item[targetTagID]&#x3D;1&amp;Item[locationID]&#x3D;-1&amp;Item[Location][uri]&#x3D;library://82503060-0d68-4603-b594-8b071d54819e/item//library/metadata/146&amp;Item[Policy][scope]&#x3D;all&amp;Item[Policy][value]&#x3D;&amp;Item[Policy][unwatched]&#x3D;0 | 

### Return type

[**MediaContainerWithPlaylistMetadata**](MediaContainerWithPlaylistMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MovePlaylistItem

> MediaContainerWithPlaylistMetadata MovePlaylistItem(ctx, playlistId, playlistItemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).After(after).Execute()

Moving items in a playlist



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
	playlistId := int32(42) // int32 | The ID of the playlist.
	playlistItemId := int32(123) // int32 | The ID of this item within the playlist, distinct from its media ratingKey.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	after := int32(56) // int32 | The playlist item ID to insert the new item after.  If not provided, item is moved to beginning of playlist (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LibraryPlaylistsAPI.MovePlaylistItem(context.Background(), playlistId, playlistItemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).After(after).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.MovePlaylistItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MovePlaylistItem`: MediaContainerWithPlaylistMetadata
	fmt.Fprintf(os.Stdout, "Response from `LibraryPlaylistsAPI.MovePlaylistItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 
**playlistItemId** | **int32** | The ID of this item within the playlist, distinct from its media ratingKey. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMovePlaylistItemRequest struct via the builder pattern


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
 **after** | **int32** | The playlist item ID to insert the new item after.  If not provided, item is moved to beginning of playlist | 

### Return type

[**MediaContainerWithPlaylistMetadata**](MediaContainerWithPlaylistMetadata.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RefreshPlaylist

> RefreshPlaylist(ctx, playlistId, generatorId, metadataId, action).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Reprocess a generator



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
	playlistId := int32(42) // int32 | The ID of the playlist.
	generatorId := int32(7) // int32 | The ID of the generator within the playlist.
	metadataId := int32(56) // int32 | The metadata item ID to act on
	action := "action_example" // string | The action to perform for this item on this optimizer queue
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
	r, err := apiClient.LibraryPlaylistsAPI.RefreshPlaylist(context.Background(), playlistId, generatorId, metadataId, action).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.RefreshPlaylist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist. | 
**generatorId** | **int32** | The ID of the generator within the playlist. | 
**metadataId** | **int32** | The metadata item ID to act on | 
**action** | **string** | The action to perform for this item on this optimizer queue | 

### Other Parameters

Other parameters are passed through a pointer to a apiRefreshPlaylistRequest struct via the builder pattern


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

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdatePlaylist

> UpdatePlaylist(ctx, playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Editing a Playlist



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
	playlistId := int32(56) // int32 | The ID of the playlist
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
	r, err := apiClient.LibraryPlaylistsAPI.UpdatePlaylist(context.Background(), playlistId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.UpdatePlaylist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playlistId** | **int32** | The ID of the playlist | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdatePlaylistRequest struct via the builder pattern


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

 (empty response body)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadPlaylist

> UploadPlaylist(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Path(path).SectionID(sectionID).Force(force).Execute()

Import server-side playlists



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
	path := "/home/barkley/playlist.m3u" // string | Absolute path to a directory on the server where m3u files are stored, or the absolute path to a playlist file on the server. If the `path` argument is a directory, that path will be scanned for playlist files to be processed. Each file in that directory creates a separate playlist, with a name based on the filename of the file that created it. The GUID of each playlist is based on the filename. If the `path` argument is a file, that file will be used to create a new playlist, with the name based on the filename of the file that created it. The GUID of each playlist is based on the filename. (optional)
	sectionID := int32(56) // int32 | Library section used for M3U import. Sent by Playlist._createFromM3U in [Python PlexAPI at 2423fbfff7cb293b58dc2007806dfdeb3233e2bd](https://github.com/pkkid/python-plexapi/blob/2423fbfff7cb293b58dc2007806dfdeb3233e2bd/plexapi/playlist.py). This consumer evidence does not establish that the selector is required for every import mode. (optional)
	force := int32(56) // int32 | Force overwriting of duplicate playlists. By default, a playlist file uploaded with the same path will overwrite the existing playlist. The `force` argument is used to disable overwriting. If the `force` argument is set to 0, a new playlist will be created suffixed with the date and time that the duplicate was uploaded. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.LibraryPlaylistsAPI.UploadPlaylist(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Path(path).SectionID(sectionID).Force(force).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LibraryPlaylistsAPI.UploadPlaylist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUploadPlaylistRequest struct via the builder pattern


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
 **path** | **string** | Absolute path to a directory on the server where m3u files are stored, or the absolute path to a playlist file on the server. If the &#x60;path&#x60; argument is a directory, that path will be scanned for playlist files to be processed. Each file in that directory creates a separate playlist, with a name based on the filename of the file that created it. The GUID of each playlist is based on the filename. If the &#x60;path&#x60; argument is a file, that file will be used to create a new playlist, with the name based on the filename of the file that created it. The GUID of each playlist is based on the filename. | 
 **sectionID** | **int32** | Library section used for M3U import. Sent by Playlist._createFromM3U in [Python PlexAPI at 2423fbfff7cb293b58dc2007806dfdeb3233e2bd](https://github.com/pkkid/python-plexapi/blob/2423fbfff7cb293b58dc2007806dfdeb3233e2bd/plexapi/playlist.py). This consumer evidence does not establish that the selector is required for every import mode. | 
 **force** | **int32** | Force overwriting of duplicate playlists. By default, a playlist file uploaded with the same path will overwrite the existing playlist. The &#x60;force&#x60; argument is used to disable overwriting. If the &#x60;force&#x60; argument is set to 0, a new playlist will be created suffixed with the date and time that the duplicate was uploaded. | 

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

