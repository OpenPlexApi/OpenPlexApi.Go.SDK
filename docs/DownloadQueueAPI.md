# \DownloadQueueAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddDownloadQueueItems**](DownloadQueueAPI.md#AddDownloadQueueItems) | **Post** /downloadQueue/{queueId}/add | Add to download queue
[**CreateDownloadQueue**](DownloadQueueAPI.md#CreateDownloadQueue) | **Post** /downloadQueue | Create download queue
[**GetDownloadQueue**](DownloadQueueAPI.md#GetDownloadQueue) | **Get** /downloadQueue/{queueId} | Get a download queue
[**GetDownloadQueueItems**](DownloadQueueAPI.md#GetDownloadQueueItems) | **Get** /downloadQueue/{queueId}/items/{itemId} | Get download queue items
[**GetDownloadQueueMedia**](DownloadQueueAPI.md#GetDownloadQueueMedia) | **Get** /downloadQueue/{queueId}/item/{itemId}/media | Grab download queue media
[**GetItemDecision**](DownloadQueueAPI.md#GetItemDecision) | **Get** /downloadQueue/{queueId}/item/{itemId}/decision | Grab download queue item decision
[**ListDownloadQueueItems**](DownloadQueueAPI.md#ListDownloadQueueItems) | **Get** /downloadQueue/{queueId}/items | Get download queue items
[**RemoveDownloadQueueItems**](DownloadQueueAPI.md#RemoveDownloadQueueItems) | **Delete** /downloadQueue/{queueId}/items/{itemId} | Delete download queue items
[**RestartProcessingDownloadQueueItems**](DownloadQueueAPI.md#RestartProcessingDownloadQueueItems) | **Post** /downloadQueue/{queueId}/items/{itemId}/restart | Restart processing of items from the decision



## AddDownloadQueueItems

> AddedItemsResponse AddDownloadQueueItems(ctx, queueId).XPlexClientIdentifier(xPlexClientIdentifier).Keys(keys).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).AdvancedSubtitles(advancedSubtitles).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).VideoBitrate(videoBitrate).VideoQuality(videoQuality).VideoResolution(videoResolution).Execute()

Add to download queue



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
	queueId := int32(56) // int32 | The queue id
	keys := []string{"Inner_example"} // []string | Keys to add
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	xPlexClientProfileExtra := "add-limitation(scope=videoCodec&scopeName=*&type=upperBound&name=video.frameRate&value=60&replace=true)" // string | Client profile augmentations applied when deciding how to prepare the download. (optional)
	xPlexClientProfileName := "generic" // string | Built-in client profile used for the decision, normally generic when explicitly selected. (optional)
	advancedSubtitles := "burn" // string | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * 'burn' - Burn incompatible advanced text subtitles into the video stream * 'text' - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost (optional)
	audioBoost := int32(50) // int32 | Percentage of original audio loudness to use when transcoding (100 is equivalent to original volume, 50 is half, 200 is double, etc) (optional)
	audioChannelCount := int32(5) // int32 | Target video number of audio channels. (optional)
	normalizeLoudness := openapiclient.BoolInt(0) // BoolInt | Normalize audio loudness using the track's loudness analysis results. (optional) (default to 0)
	boostDialog := openapiclient.BoolInt(0) // BoolInt | Boost dialog in the audio track. (optional) (default to 0)
	autoAdjustQuality := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports ABR. (optional) (default to 0)
	autoAdjustSubtitle := openapiclient.BoolInt(0) // BoolInt | Indicates if the server should adjust subtitles based on Voice Activity Data. (optional) (default to 0)
	directPlay := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct playing the indicated content. (optional) (default to 0)
	directStream := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct streaming the video of the indicated content. (optional) (default to 0)
	directStreamAudio := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct streaming the audio of the indicated content. (optional) (default to 0)
	disableResolutionRotation := openapiclient.BoolInt(0) // BoolInt | Indicates if resolution should be adjusted for orientation. (optional) (default to 0)
	hasMDE := openapiclient.BoolInt(0) // BoolInt | Ignore client profiles when determining if direct play is possible. Only has an effect when directPlay=1 and both mediaIndex and partIndex are specified and neither are -1 (optional) (default to 0)
	location := "location_example" // string | Network type of the client, can be used to help determine target bitrate. (optional)
	mediaBufferSize := int32(102400) // int32 | Buffer size used in playback (in KB). Clients should specify a lower bound if not known exactly. This value could make the difference between transcoding and direct play on bandwidth constrained networks. (optional)
	mediaIndex := int32(0) // int32 | Index of the media to transcode. -1 or not specified indicates let the server choose. (optional)
	musicBitrate := int32(5000) // int32 | Target bitrate for audio only files (in kbps, used to transcode). (optional)
	offset := float32(90.5) // float32 | Offset from the start of the media (in seconds). (optional)
	partIndex := int32(0) // int32 | Index of the part to transcode. -1 or not specified indicates the server should join parts together in a transcode (optional)
	path := "/library/metadata/151671" // string | Internal PMS path of the media to transcode. (optional)
	peakBitrate := int32(12000) // int32 | Maximum bitrate (in kbps) to use in ABR. (optional)
	photoResolution := "1080x1080" // string | Target photo resolution. (optional)
	protocol := "protocol_example" // string | Indicates the network streaming protocol to be used for the transcode session: * 'http' - include the file in the http response such as MKV streaming * 'hls' - hls stream (RFC 8216) * 'dash' - dash stream (ISO/IEC 23009-1:2022) (optional)
	secondsPerSegment := int32(5) // int32 | Number of seconds to include in each transcoded segment (optional)
	subtitleSize := int32(50) // int32 | Percentage of original subtitle size to use when burning subtitles (100 is equivalent to original size, 50 is half, ect) (optional)
	subtitles := "subtitles_example" // string | Indicates how subtitles should be included: * 'auto' - Compute the appropriate subtitle setting automatically * 'burn' - Burn the selected subtitle; auto if no selected subtitle * 'none' - Ignore all subtitle streams * 'sidecar' - The selected subtitle should be provided as a sidecar * 'embedded' - The selected subtitle should be provided as an embedded stream * 'segmented' - The selected subtitle should be provided as a segmented stream (optional)
	videoBitrate := int32(12000) // int32 | Target video bitrate (in kbps). (optional)
	videoQuality := int32(50) // int32 | Target video quality. (optional)
	videoResolution := "1080x1080" // string | Target maximum video resolution. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DownloadQueueAPI.AddDownloadQueueItems(context.Background(), queueId).XPlexClientIdentifier(xPlexClientIdentifier).Keys(keys).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).AdvancedSubtitles(advancedSubtitles).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).VideoBitrate(videoBitrate).VideoQuality(videoQuality).VideoResolution(videoResolution).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.AddDownloadQueueItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDownloadQueueItems`: AddedItemsResponse
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.AddDownloadQueueItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddDownloadQueueItemsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 

 **keys** | **[]string** | Keys to add | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **xPlexClientProfileExtra** | **string** | Client profile augmentations applied when deciding how to prepare the download. | 
 **xPlexClientProfileName** | **string** | Built-in client profile used for the decision, normally generic when explicitly selected. | 
 **advancedSubtitles** | **string** | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * &#39;burn&#39; - Burn incompatible advanced text subtitles into the video stream * &#39;text&#39; - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost | 
 **audioBoost** | **int32** | Percentage of original audio loudness to use when transcoding (100 is equivalent to original volume, 50 is half, 200 is double, etc) | 
 **audioChannelCount** | **int32** | Target video number of audio channels. | 
 **normalizeLoudness** | [**BoolInt**](BoolInt.md) | Normalize audio loudness using the track&#39;s loudness analysis results. | [default to 0]
 **boostDialog** | [**BoolInt**](BoolInt.md) | Boost dialog in the audio track. | [default to 0]
 **autoAdjustQuality** | [**BoolInt**](BoolInt.md) | Indicates the client supports ABR. | [default to 0]
 **autoAdjustSubtitle** | [**BoolInt**](BoolInt.md) | Indicates if the server should adjust subtitles based on Voice Activity Data. | [default to 0]
 **directPlay** | [**BoolInt**](BoolInt.md) | Indicates the client supports direct playing the indicated content. | [default to 0]
 **directStream** | [**BoolInt**](BoolInt.md) | Indicates the client supports direct streaming the video of the indicated content. | [default to 0]
 **directStreamAudio** | [**BoolInt**](BoolInt.md) | Indicates the client supports direct streaming the audio of the indicated content. | [default to 0]
 **disableResolutionRotation** | [**BoolInt**](BoolInt.md) | Indicates if resolution should be adjusted for orientation. | [default to 0]
 **hasMDE** | [**BoolInt**](BoolInt.md) | Ignore client profiles when determining if direct play is possible. Only has an effect when directPlay&#x3D;1 and both mediaIndex and partIndex are specified and neither are -1 | [default to 0]
 **location** | **string** | Network type of the client, can be used to help determine target bitrate. | 
 **mediaBufferSize** | **int32** | Buffer size used in playback (in KB). Clients should specify a lower bound if not known exactly. This value could make the difference between transcoding and direct play on bandwidth constrained networks. | 
 **mediaIndex** | **int32** | Index of the media to transcode. -1 or not specified indicates let the server choose. | 
 **musicBitrate** | **int32** | Target bitrate for audio only files (in kbps, used to transcode). | 
 **offset** | **float32** | Offset from the start of the media (in seconds). | 
 **partIndex** | **int32** | Index of the part to transcode. -1 or not specified indicates the server should join parts together in a transcode | 
 **path** | **string** | Internal PMS path of the media to transcode. | 
 **peakBitrate** | **int32** | Maximum bitrate (in kbps) to use in ABR. | 
 **photoResolution** | **string** | Target photo resolution. | 
 **protocol** | **string** | Indicates the network streaming protocol to be used for the transcode session: * &#39;http&#39; - include the file in the http response such as MKV streaming * &#39;hls&#39; - hls stream (RFC 8216) * &#39;dash&#39; - dash stream (ISO/IEC 23009-1:2022) | 
 **secondsPerSegment** | **int32** | Number of seconds to include in each transcoded segment | 
 **subtitleSize** | **int32** | Percentage of original subtitle size to use when burning subtitles (100 is equivalent to original size, 50 is half, ect) | 
 **subtitles** | **string** | Indicates how subtitles should be included: * &#39;auto&#39; - Compute the appropriate subtitle setting automatically * &#39;burn&#39; - Burn the selected subtitle; auto if no selected subtitle * &#39;none&#39; - Ignore all subtitle streams * &#39;sidecar&#39; - The selected subtitle should be provided as a sidecar * &#39;embedded&#39; - The selected subtitle should be provided as an embedded stream * &#39;segmented&#39; - The selected subtitle should be provided as a segmented stream | 
 **videoBitrate** | **int32** | Target video bitrate (in kbps). | 
 **videoQuality** | **int32** | Target video quality. | 
 **videoResolution** | **string** | Target maximum video resolution. | 

### Return type

[**AddedItemsResponse**](AddedItemsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDownloadQueue

> DownloadQueuesResponse CreateDownloadQueue(ctx).Execute()

Create download queue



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
	resp, r, err := apiClient.DownloadQueueAPI.CreateDownloadQueue(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.CreateDownloadQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDownloadQueue`: DownloadQueuesResponse
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.CreateDownloadQueue`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiCreateDownloadQueueRequest struct via the builder pattern


### Return type

[**DownloadQueuesResponse**](DownloadQueuesResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDownloadQueue

> DownloadQueuesResponse GetDownloadQueue(ctx, queueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get a download queue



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
	queueId := int32(56) // int32 | The queue id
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
	resp, r, err := apiClient.DownloadQueueAPI.GetDownloadQueue(context.Background(), queueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.GetDownloadQueue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDownloadQueue`: DownloadQueuesResponse
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.GetDownloadQueue`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDownloadQueueRequest struct via the builder pattern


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

[**DownloadQueuesResponse**](DownloadQueuesResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDownloadQueueItems

> DownloadItemsResponse GetDownloadQueueItems(ctx, queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get download queue items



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
	queueId := int32(56) // int32 | The queue id
	itemId := []int32{int32(123)} // []int32 | The item ids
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
	resp, r, err := apiClient.DownloadQueueAPI.GetDownloadQueueItems(context.Background(), queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.GetDownloadQueueItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDownloadQueueItems`: DownloadItemsResponse
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.GetDownloadQueueItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 
**itemId** | [**[]int32**](int32.md) | The item ids | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDownloadQueueItemsRequest struct via the builder pattern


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

[**DownloadItemsResponse**](DownloadItemsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDownloadQueueMedia

> *os.File GetDownloadQueueMedia(ctx, queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Grab download queue media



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
	queueId := int32(56) // int32 | The queue id
	itemId := int32(32) // int32 | The item ids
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
	resp, r, err := apiClient.DownloadQueueAPI.GetDownloadQueueMedia(context.Background(), queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.GetDownloadQueueMedia``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDownloadQueueMedia`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.GetDownloadQueueMedia`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 
**itemId** | **int32** | The item ids | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDownloadQueueMediaRequest struct via the builder pattern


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

[***os.File**](*os.File.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/octet-stream, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetItemDecision

> MediaContainerWithDecision GetItemDecision(ctx, queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Grab download queue item decision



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
	queueId := int32(56) // int32 | The queue id
	itemId := int32(32) // int32 | The item ids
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
	resp, r, err := apiClient.DownloadQueueAPI.GetItemDecision(context.Background(), queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.GetItemDecision``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetItemDecision`: MediaContainerWithDecision
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.GetItemDecision`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 
**itemId** | **int32** | The item ids | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetItemDecisionRequest struct via the builder pattern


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

[**MediaContainerWithDecision**](MediaContainerWithDecision.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDownloadQueueItems

> DownloadItemsResponse ListDownloadQueueItems(ctx, queueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get download queue items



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
	queueId := int32(56) // int32 | The queue id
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
	resp, r, err := apiClient.DownloadQueueAPI.ListDownloadQueueItems(context.Background(), queueId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.ListDownloadQueueItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDownloadQueueItems`: DownloadItemsResponse
	fmt.Fprintf(os.Stdout, "Response from `DownloadQueueAPI.ListDownloadQueueItems`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 

### Other Parameters

Other parameters are passed through a pointer to a apiListDownloadQueueItemsRequest struct via the builder pattern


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

[**DownloadItemsResponse**](DownloadItemsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveDownloadQueueItems

> RemoveDownloadQueueItems(ctx, queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Delete download queue items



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
	queueId := int32(56) // int32 | The queue id
	itemId := []int32{int32(123)} // []int32 | The item ids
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
	r, err := apiClient.DownloadQueueAPI.RemoveDownloadQueueItems(context.Background(), queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.RemoveDownloadQueueItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 
**itemId** | [**[]int32**](int32.md) | The item ids | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveDownloadQueueItemsRequest struct via the builder pattern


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


## RestartProcessingDownloadQueueItems

> RestartProcessingDownloadQueueItems(ctx, queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Restart processing of items from the decision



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
	queueId := int32(56) // int32 | The queue id
	itemId := []int32{int32(123)} // []int32 | The item ids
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
	r, err := apiClient.DownloadQueueAPI.RestartProcessingDownloadQueueItems(context.Background(), queueId, itemId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DownloadQueueAPI.RestartProcessingDownloadQueueItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**queueId** | **int32** | The queue id | 
**itemId** | [**[]int32**](int32.md) | The item ids | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestartProcessingDownloadQueueItemsRequest struct via the builder pattern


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

