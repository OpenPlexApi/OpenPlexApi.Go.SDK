# \TimelineAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetConversionQueue**](TimelineAPI.md#GetConversionQueue) | **Get** /playQueues/1 | Get Conversion Queue
[**MarkPlayed**](TimelineAPI.md#MarkPlayed) | **Put** /:/scrobble | Mark an item as played
[**Report**](TimelineAPI.md#Report) | **Post** /:/timeline | Report media timeline
[**Unscrobble**](TimelineAPI.md#Unscrobble) | **Put** /:/unscrobble | Mark an item as unplayed



## GetConversionQueue

> MediaContainerWithPlayQueue GetConversionQueue(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get Conversion Queue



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TimelineAPI.GetConversionQueue(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TimelineAPI.GetConversionQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetConversionQueue`: MediaContainerWithPlayQueue
	fmt.Fprintf(os.Stdout, "Response from `TimelineAPI.GetConversionQueue`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetConversionQueueRequest struct via the builder pattern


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

[**MediaContainerWithPlayQueue**](MediaContainerWithPlayQueue.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MarkPlayed

> MarkPlayed(ctx).XPlexClientIdentifier(xPlexClientIdentifier).Identifier(identifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Key(key).Uri(uri).Execute()

Mark an item as played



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
	identifier := "identifier_example" // string | The identifier of the media provider containing the media to rate.  Typically `com.plexapp.plugins.library`
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	key := "key_example" // string | The key of the item to rate.  This is the `ratingKey` found in metadata items (optional)
	uri := "uri_example" // string | URI of the item to scrobble. Format is `library://<section-uuid>/item/<url-encoded-key>` or `plex://movie/<guid>` or `plex://episode/<guid>`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TimelineAPI.MarkPlayed(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).Identifier(identifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Key(key).Uri(uri).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TimelineAPI.MarkPlayed``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMarkPlayedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **identifier** | **string** | The identifier of the media provider containing the media to rate.  Typically &#x60;com.plexapp.plugins.library&#x60; | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **key** | **string** | The key of the item to rate.  This is the &#x60;ratingKey&#x60; found in metadata items | 
 **uri** | **string** | URI of the item to scrobble. Format is &#x60;library://&lt;section-uuid&gt;/item/&lt;url-encoded-key&gt;&#x60; or &#x60;plex://movie/&lt;guid&gt;&#x60; or &#x60;plex://episode/&lt;guid&gt;&#x60;. | 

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


## Report

> TimelineReportResponse Report(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Key(key).RatingKey(ratingKey).State(state).PlayQueueItemID(playQueueItemID).Time(time).Duration(duration).Continuing(continuing).Updated(updated).Offline(offline).TimeToFirstFrame(timeToFirstFrame).TimeStalled(timeStalled).Bandwidth(bandwidth).BufferedTime(bufferedTime).BufferedSize(bufferedSize).ContainerKey(containerKey).GuidValue(guidValue).PlayQueueID(playQueueID).Url(url).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()

Report media timeline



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
	key := "/foo" // string | The details key for the item. (optional)
	ratingKey := "xyz" // string | The rating key attribute for the item. (optional)
	state := "playing" // string | The current state of the media. (optional)
	playQueueItemID := "123" // string | If playing media from a play queue, the play queue's ID. (optional)
	time := int32(0) // int32 | The current time offset of playback in ms. (optional)
	duration := int32(10000) // int32 | The total duration of the item in ms. (optional)
	continuing := openapiclient.BoolInt(0) // BoolInt | When state is `stopped`, a flag indicating whether or not the client is going to continue playing anothe item. (optional) (default to 0)
	updated := int32(14200000) // int32 | Used when a sync client comes online and is syncing media timelines, holds the time at which the playback state was last updated. (optional)
	offline := openapiclient.BoolInt(0) // BoolInt | Also used by sync clients, used to indicate that a timeline is being synced from being offline, as opposed to being \"live\". (optional) (default to 0)
	timeToFirstFrame := int32(1000) // int32 | Time in seconds till first frame is displayed.  Sent only on the first playing timeline request. (optional)
	timeStalled := int32(1000) // int32 | Time in seconds spent buffering since last request. (optional)
	bandwidth := int32(100) // int32 | Bandwidth in kbps as estimated by the client. (optional)
	bufferedTime := int32(100) // int32 | Amount of time in seconds buffered by client.  Omit if computed by `bufferedSize` below. (optional)
	bufferedSize := int32(1024) // int32 | Size in kilobytes of data buffered by client.  Omit if computed by `bufferedTime` above (optional)
	containerKey := "containerKey_example" // string | Groups timeline reports (e.g. /playQueues/123). (optional)
	guidValue := "guidValue_example" // string | Global unique identifier for the item. (optional)
	playQueueID := int32(56) // int32 | Identifies the play queue itself (distinct from playQueueItemID). (optional)
	url := "url_example" // string | Alternative to key/ratingKey (legacy). (optional)
	xPlexSessionIdentifier := "xPlexSessionIdentifier_example" // string | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TimelineAPI.Report(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Key(key).RatingKey(ratingKey).State(state).PlayQueueItemID(playQueueItemID).Time(time).Duration(duration).Continuing(continuing).Updated(updated).Offline(offline).TimeToFirstFrame(timeToFirstFrame).TimeStalled(timeStalled).Bandwidth(bandwidth).BufferedTime(bufferedTime).BufferedSize(bufferedSize).ContainerKey(containerKey).GuidValue(guidValue).PlayQueueID(playQueueID).Url(url).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TimelineAPI.Report``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Report`: TimelineReportResponse
	fmt.Fprintf(os.Stdout, "Response from `TimelineAPI.Report`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReportRequest struct via the builder pattern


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
 **key** | **string** | The details key for the item. | 
 **ratingKey** | **string** | The rating key attribute for the item. | 
 **state** | **string** | The current state of the media. | 
 **playQueueItemID** | **string** | If playing media from a play queue, the play queue&#39;s ID. | 
 **time** | **int32** | The current time offset of playback in ms. | 
 **duration** | **int32** | The total duration of the item in ms. | 
 **continuing** | [**BoolInt**](BoolInt.md) | When state is &#x60;stopped&#x60;, a flag indicating whether or not the client is going to continue playing anothe item. | [default to 0]
 **updated** | **int32** | Used when a sync client comes online and is syncing media timelines, holds the time at which the playback state was last updated. | 
 **offline** | [**BoolInt**](BoolInt.md) | Also used by sync clients, used to indicate that a timeline is being synced from being offline, as opposed to being \&quot;live\&quot;. | [default to 0]
 **timeToFirstFrame** | **int32** | Time in seconds till first frame is displayed.  Sent only on the first playing timeline request. | 
 **timeStalled** | **int32** | Time in seconds spent buffering since last request. | 
 **bandwidth** | **int32** | Bandwidth in kbps as estimated by the client. | 
 **bufferedTime** | **int32** | Amount of time in seconds buffered by client.  Omit if computed by &#x60;bufferedSize&#x60; below. | 
 **bufferedSize** | **int32** | Size in kilobytes of data buffered by client.  Omit if computed by &#x60;bufferedTime&#x60; above | 
 **containerKey** | **string** | Groups timeline reports (e.g. /playQueues/123). | 
 **guidValue** | **string** | Global unique identifier for the item. | 
 **playQueueID** | **int32** | Identifies the play queue itself (distinct from playQueueItemID). | 
 **url** | **string** | Alternative to key/ratingKey (legacy). | 
 **xPlexSessionIdentifier** | **string** | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) | 

### Return type

[**TimelineReportResponse**](TimelineReportResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Unscrobble

> Unscrobble(ctx).XPlexClientIdentifier(xPlexClientIdentifier).Identifier(identifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Key(key).Uri(uri).Execute()

Mark an item as unplayed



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
	identifier := "identifier_example" // string | The identifier of the media provider containing the media to rate.  Typically `com.plexapp.plugins.library`
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	key := "key_example" // string | The key of the item to rate.  This is the `ratingKey` found in metadata items (optional)
	uri := "uri_example" // string | URI of the item to scrobble. Format is `library://<section-uuid>/item/<url-encoded-key>` or `plex://movie/<guid>` or `plex://episode/<guid>`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TimelineAPI.Unscrobble(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).Identifier(identifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Key(key).Uri(uri).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TimelineAPI.Unscrobble``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUnscrobbleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **identifier** | **string** | The identifier of the media provider containing the media to rate.  Typically &#x60;com.plexapp.plugins.library&#x60; | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **key** | **string** | The key of the item to rate.  This is the &#x60;ratingKey&#x60; found in metadata items | 
 **uri** | **string** | URI of the item to scrobble. Format is &#x60;library://&lt;section-uuid&gt;/item/&lt;url-encoded-key&gt;&#x60; or &#x60;plex://movie/&lt;guid&gt;&#x60; or &#x60;plex://episode/&lt;guid&gt;&#x60;. | 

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

