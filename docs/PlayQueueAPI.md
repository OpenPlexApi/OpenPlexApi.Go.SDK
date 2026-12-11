# \PlayQueueAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddToPlayQueue**](PlayQueueAPI.md#AddToPlayQueue) | **Put** /playQueues/{playQueueId} | Add a generator or playlist to a play queue
[**ClearPlayQueue**](PlayQueueAPI.md#ClearPlayQueue) | **Delete** /playQueues/{playQueueId}/items | Clear a play queue
[**CreatePlayQueue**](PlayQueueAPI.md#CreatePlayQueue) | **Post** /playQueues | Create a play queue
[**DeletePlayQueueItem**](PlayQueueAPI.md#DeletePlayQueueItem) | **Delete** /playQueues/{playQueueId}/items/{playQueueItemId} | Delete an item from a play queue
[**GetPlayQueue**](PlayQueueAPI.md#GetPlayQueue) | **Get** /playQueues/{playQueueId} | Retrieve a play queue
[**MovePlayQueueItem**](PlayQueueAPI.md#MovePlayQueueItem) | **Put** /playQueues/{playQueueId}/items/{playQueueItemId}/move | Move an item in a play queue
[**ResetPlayQueue**](PlayQueueAPI.md#ResetPlayQueue) | **Put** /playQueues/{playQueueId}/reset | Reset a play queue
[**Shuffle**](PlayQueueAPI.md#Shuffle) | **Put** /playQueues/{playQueueId}/shuffle | Shuffle a play queue
[**Unshuffle**](PlayQueueAPI.md#Unshuffle) | **Put** /playQueues/{playQueueId}/unshuffle | Unshuffle a play queue



## AddToPlayQueue

> UpdatedPlayQueueResponse AddToPlayQueue(ctx, playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlaylistID(playlistID).Next(next).Execute()

Add a generator or playlist to a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	uri := "uri_example" // string | The content URI for what we're adding to the queue. (optional)
	playlistID := "playlistID_example" // string | The ID of the playlist to add to the playQueue. (optional)
	next := openapiclient.BoolInt(0) // BoolInt | Play this item next (defaults to 0 - queueing at the end of manually queued items). (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlayQueueAPI.AddToPlayQueue(context.Background(), playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlaylistID(playlistID).Next(next).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.AddToPlayQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddToPlayQueue`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.AddToPlayQueue`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddToPlayQueueRequest struct via the builder pattern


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
 **uri** | **string** | The content URI for what we&#39;re adding to the queue. | 
 **playlistID** | **string** | The ID of the playlist to add to the playQueue. | 
 **next** | [**BoolInt**](BoolInt.md) | Play this item next (defaults to 0 - queueing at the end of manually queued items). | [default to 0]

### Return type

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClearPlayQueue

> UpdatedPlayQueueResponse ClearPlayQueue(ctx, playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Clear a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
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
	resp, r, err := apiClient.PlayQueueAPI.ClearPlayQueue(context.Background(), playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.ClearPlayQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClearPlayQueue`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.ClearPlayQueue`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiClearPlayQueueRequest struct via the builder pattern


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

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreatePlayQueue

> UpdatedPlayQueueResponse CreatePlayQueue(ctx).XPlexClientIdentifier(xPlexClientIdentifier).Type_(type_).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlaylistID(playlistID).Key(key).Shuffle(shuffle).Repeat(repeat).Continuous(continuous).ExtrasPrefixCount(extrasPrefixCount).Recursive(recursive).OnDeck(onDeck).IncludeChapters(includeChapters).IncludeRelated(includeRelated).Execute()

Create a play queue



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
	type_ := "type__example" // string | The type of play queue to create
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	uri := "uri_example" // string | The content URI for what we're playing. (optional)
	playlistID := int32(56) // int32 | the ID of the playlist we're playing. (optional)
	key := "key_example" // string | The key of the first item to play, defaults to the first in the play queue. (optional)
	shuffle := openapiclient.BoolInt(0) // BoolInt | Whether to shuffle the playlist, defaults to 0. (optional) (default to 0)
	repeat := openapiclient.BoolInt(0) // BoolInt | If the PQ is bigger than the window, fill any empty space with wraparound items, defaults to 0. (optional) (default to 0)
	continuous := openapiclient.BoolInt(0) // BoolInt | Whether to create a continuous play queue (e.g. from an episode), defaults to 0. (optional) (default to 0)
	extrasPrefixCount := int32(56) // int32 | Number of trailers to prepend a movie with not including the pre-roll. If omitted the pre-roll will not be returned in the play queue. When resuming a movie `extrasPrefixCount` should be omitted as a parameter instead of passing 0. (optional)
	recursive := int32(56) // int32 | Only applies to queues of type photo, whether to retrieve all descendent photos from an album or section, defaults to 1. (optional) (default to 1)
	onDeck := openapiclient.BoolInt(0) // BoolInt | Only applies to queues of type show or seasons, whether to return a queue that is started on the On Deck episode if one exists. Otherwise begins the play queue on the beginning of the show or season. (optional) (default to 0)
	includeChapters := int32(56) // int32 | Chapter expansion selector sent by PlayQueue._createArgs in Python PlexAPI revision 2423fbfff7cb293b58dc2007806dfdeb3233e2bd; no server default or response presence guarantee is inferred. (optional)
	includeRelated := int32(56) // int32 | Related-item expansion selector sent by the same pinned queue consumer. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlayQueueAPI.CreatePlayQueue(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).Type_(type_).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Uri(uri).PlaylistID(playlistID).Key(key).Shuffle(shuffle).Repeat(repeat).Continuous(continuous).ExtrasPrefixCount(extrasPrefixCount).Recursive(recursive).OnDeck(onDeck).IncludeChapters(includeChapters).IncludeRelated(includeRelated).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.CreatePlayQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreatePlayQueue`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.CreatePlayQueue`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreatePlayQueueRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **type_** | **string** | The type of play queue to create | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **uri** | **string** | The content URI for what we&#39;re playing. | 
 **playlistID** | **int32** | the ID of the playlist we&#39;re playing. | 
 **key** | **string** | The key of the first item to play, defaults to the first in the play queue. | 
 **shuffle** | [**BoolInt**](BoolInt.md) | Whether to shuffle the playlist, defaults to 0. | [default to 0]
 **repeat** | [**BoolInt**](BoolInt.md) | If the PQ is bigger than the window, fill any empty space with wraparound items, defaults to 0. | [default to 0]
 **continuous** | [**BoolInt**](BoolInt.md) | Whether to create a continuous play queue (e.g. from an episode), defaults to 0. | [default to 0]
 **extrasPrefixCount** | **int32** | Number of trailers to prepend a movie with not including the pre-roll. If omitted the pre-roll will not be returned in the play queue. When resuming a movie &#x60;extrasPrefixCount&#x60; should be omitted as a parameter instead of passing 0. | 
 **recursive** | **int32** | Only applies to queues of type photo, whether to retrieve all descendent photos from an album or section, defaults to 1. | [default to 1]
 **onDeck** | [**BoolInt**](BoolInt.md) | Only applies to queues of type show or seasons, whether to return a queue that is started on the On Deck episode if one exists. Otherwise begins the play queue on the beginning of the show or season. | [default to 0]
 **includeChapters** | **int32** | Chapter expansion selector sent by PlayQueue._createArgs in Python PlexAPI revision 2423fbfff7cb293b58dc2007806dfdeb3233e2bd; no server default or response presence guarantee is inferred. | 
 **includeRelated** | **int32** | Related-item expansion selector sent by the same pinned queue consumer. | 

### Return type

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeletePlayQueueItem

> UpdatedPlayQueueResponse DeletePlayQueueItem(ctx, playQueueId, playQueueItemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Delete an item from a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
	playQueueItemId := int32(123) // int32 | The unique ID assigned to an item within this play queue. Unlike a media item's ratingKey, it distinguishes repeated occurrences of the same item.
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
	resp, r, err := apiClient.PlayQueueAPI.DeletePlayQueueItem(context.Background(), playQueueId, playQueueItemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.DeletePlayQueueItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePlayQueueItem`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.DeletePlayQueueItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 
**playQueueItemId** | **int32** | The unique ID assigned to an item within this play queue. Unlike a media item&#39;s ratingKey, it distinguishes repeated occurrences of the same item. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePlayQueueItemRequest struct via the builder pattern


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

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPlayQueue

> PlayQueueResponse GetPlayQueue(ctx, playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Own(own).Owner(owner).Center(center).Window(window).IncludeBefore(includeBefore).IncludeAfter(includeAfter).Execute()

Retrieve a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	own := openapiclient.BoolInt(0) // BoolInt | Hand the queue to the requesting client or the client specified by `owner`, replacing that client's existing queue of the same account and type without changing the owning account. Without a client identifier, no handoff occurs. The background processing queue cannot be handed off. (optional) (default to 0)
	owner := "owner_example" // string | With `own=1`, the receiving client's identifier. Defaults to the request's `X-Plex-Client-Identifier`. (optional)
	center := "123" // string | The item ID at the center of the window, without changing the selection. An item belonging to a different queue is treated as unknown. (optional)
	window := int32(5) // int32 | How many items on each side of the center of the window. In isolated PMS 1.43.4.10903 observations, window=0 returned no metadata items, not the center item alone. Read the returned window rather than assuming a fixed count. (optional)
	includeBefore := int32(1) // int32 | Whether to include the items before the center; if 0, the center is not included either. Defaults to 1. (optional) (default to 1)
	includeAfter := int32(1) // int32 | Whether to include the items after the center; if 0, the center is not included either. Defaults to 1. (optional) (default to 1)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlayQueueAPI.GetPlayQueue(context.Background(), playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Own(own).Owner(owner).Center(center).Window(window).IncludeBefore(includeBefore).IncludeAfter(includeAfter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.GetPlayQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPlayQueue`: PlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.GetPlayQueue`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPlayQueueRequest struct via the builder pattern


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
 **own** | [**BoolInt**](BoolInt.md) | Hand the queue to the requesting client or the client specified by &#x60;owner&#x60;, replacing that client&#39;s existing queue of the same account and type without changing the owning account. Without a client identifier, no handoff occurs. The background processing queue cannot be handed off. | [default to 0]
 **owner** | **string** | With &#x60;own&#x3D;1&#x60;, the receiving client&#39;s identifier. Defaults to the request&#39;s &#x60;X-Plex-Client-Identifier&#x60;. | 
 **center** | **string** | The item ID at the center of the window, without changing the selection. An item belonging to a different queue is treated as unknown. | 
 **window** | **int32** | How many items on each side of the center of the window. In isolated PMS 1.43.4.10903 observations, window&#x3D;0 returned no metadata items, not the center item alone. Read the returned window rather than assuming a fixed count. | 
 **includeBefore** | **int32** | Whether to include the items before the center; if 0, the center is not included either. Defaults to 1. | [default to 1]
 **includeAfter** | **int32** | Whether to include the items after the center; if 0, the center is not included either. Defaults to 1. | [default to 1]

### Return type

[**PlayQueueResponse**](PlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MovePlayQueueItem

> UpdatedPlayQueueResponse MovePlayQueueItem(ctx, playQueueId, playQueueItemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).After(after).Execute()

Move an item in a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
	playQueueItemId := int32(123) // int32 | The unique ID assigned to an item within this play queue. Unlike a media item's ratingKey, it distinguishes repeated occurrences of the same item.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	after := int32(56) // int32 | The queue item after which to place the moved item. If omitted, move to the beginning. An item belonging to a different queue is treated as unknown. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PlayQueueAPI.MovePlayQueueItem(context.Background(), playQueueId, playQueueItemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).After(after).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.MovePlayQueueItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MovePlayQueueItem`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.MovePlayQueueItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 
**playQueueItemId** | **int32** | The unique ID assigned to an item within this play queue. Unlike a media item&#39;s ratingKey, it distinguishes repeated occurrences of the same item. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMovePlayQueueItemRequest struct via the builder pattern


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
 **after** | **int32** | The queue item after which to place the moved item. If omitted, move to the beginning. An item belonging to a different queue is treated as unknown. | 

### Return type

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ResetPlayQueue

> SuccessResponse ResetPlayQueue(ctx, playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Reset a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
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
	resp, r, err := apiClient.PlayQueueAPI.ResetPlayQueue(context.Background(), playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.ResetPlayQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ResetPlayQueue`: SuccessResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.ResetPlayQueue`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiResetPlayQueueRequest struct via the builder pattern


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


## Shuffle

> UpdatedPlayQueueResponse Shuffle(ctx, playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Shuffle a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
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
	resp, r, err := apiClient.PlayQueueAPI.Shuffle(context.Background(), playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.Shuffle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Shuffle`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.Shuffle`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiShuffleRequest struct via the builder pattern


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

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Unshuffle

> UpdatedPlayQueueResponse Unshuffle(ctx, playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Unshuffle a play queue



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
	playQueueId := int32(42) // int32 | The ID of the play queue.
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
	resp, r, err := apiClient.PlayQueueAPI.Unshuffle(context.Background(), playQueueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PlayQueueAPI.Unshuffle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Unshuffle`: UpdatedPlayQueueResponse
	fmt.Fprintf(os.Stdout, "Response from `PlayQueueAPI.Unshuffle`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**playQueueId** | **int32** | The ID of the play queue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUnshuffleRequest struct via the builder pattern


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

[**UpdatedPlayQueueResponse**](UpdatedPlayQueueResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

