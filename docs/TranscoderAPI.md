# \TranscoderAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetDASHSegment**](TranscoderAPI.md#GetDASHSegment) | **Get** /{transcodeType}/:/transcode/universal/session/{sessionId}/{segmentId}.m4s | Get DASH Segment
[**GetHLSSegment**](TranscoderAPI.md#GetHLSSegment) | **Get** /{transcodeType}/:/transcode/universal/session/{sessionId}/{segmentId}.ts | Get HLS Segment
[**GetTranscodeSessions**](TranscoderAPI.md#GetTranscodeSessions) | **Get** /transcode/sessions | Get Transcode Sessions
[**MakeDecision**](TranscoderAPI.md#MakeDecision) | **Get** /{transcodeType}/:/transcode/universal/decision | Make a decision on media playback
[**StartTranscodeSession**](TranscoderAPI.md#StartTranscodeSession) | **Get** /{transcodeType}/:/transcode/universal/start.{extension} | Start A Transcoding Session
[**TranscodeImage**](TranscoderAPI.md#TranscodeImage) | **Get** /photo/:/transcode | Transcode an image
[**TranscodeMusic**](TranscoderAPI.md#TranscodeMusic) | **Get** /music/:/transcode | Transcode Music
[**TranscodeSubtitles**](TranscoderAPI.md#TranscodeSubtitles) | **Get** /{transcodeType}/:/transcode/universal/subtitles | Transcode subtitles
[**TriggerFallback**](TranscoderAPI.md#TriggerFallback) | **Post** /{transcodeType}/:/transcode/universal/fallback | Manually trigger a transcoder fallback



## GetDASHSegment

> *os.File GetDASHSegment(ctx, transcodeType, sessionId, segmentId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get DASH Segment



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
	transcodeType := "transcodeType_example" // string | The type of transcoding (e.g., video, audio)
	sessionId := "sessionId_example" // string | The unique identifier of the session
	segmentId := "segmentId_example" // string | The unique identifier of the media segment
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
	resp, r, err := apiClient.TranscoderAPI.GetDASHSegment(context.Background(), transcodeType, sessionId, segmentId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.GetDASHSegment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDASHSegment`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.GetDASHSegment`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transcodeType** | **string** | The type of transcoding (e.g., video, audio) | 
**sessionId** | **string** | The unique identifier of the session | 
**segmentId** | **string** | The unique identifier of the media segment | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDASHSegmentRequest struct via the builder pattern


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
- **Accept**: video/mp4, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHLSSegment

> *os.File GetHLSSegment(ctx, transcodeType, sessionId, segmentId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Get HLS Segment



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
	transcodeType := "transcodeType_example" // string | The type of transcoding (e.g., video, audio)
	sessionId := "sessionId_example" // string | The unique identifier of the session
	segmentId := "segmentId_example" // string | The unique identifier of the media segment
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
	resp, r, err := apiClient.TranscoderAPI.GetHLSSegment(context.Background(), transcodeType, sessionId, segmentId).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.GetHLSSegment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHLSSegment`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.GetHLSSegment`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transcodeType** | **string** | The type of transcoding (e.g., video, audio) | 
**sessionId** | **string** | The unique identifier of the session | 
**segmentId** | **string** | The unique identifier of the media segment | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetHLSSegmentRequest struct via the builder pattern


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
- **Accept**: video/mp2t, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTranscodeSessions

> MediaContainerWithMetadata GetTranscodeSessions(ctx).Execute()

Get Transcode Sessions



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
	resp, r, err := apiClient.TranscoderAPI.GetTranscodeSessions(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.GetTranscodeSessions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTranscodeSessions`: MediaContainerWithMetadata
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.GetTranscodeSessions`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetTranscodeSessionsRequest struct via the builder pattern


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


## MakeDecision

> MediaContainerWithDecision MakeDecision(ctx, transcodeType).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).AdvancedSubtitles(advancedSubtitles).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).Platform(platform).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).MaxVideoBitrate(maxVideoBitrate).VideoResolution(videoResolution).Copyts(copyts).VideoBitrate(videoBitrate).VideoQuality(videoQuality).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()

Make a decision on media playback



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
	transcodeType := "transcodeType_example" // string | Type of transcode media
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	transcodeSessionId := "transcodeSessionId_example" // string | Transcode session UUID (optional)
	advancedSubtitles := "burn" // string | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * 'burn' - Burn incompatible advanced text subtitles into the video stream * 'text' - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost (optional)
	normalizeLoudness := openapiclient.BoolInt(0) // BoolInt | Normalize audio loudness using analysis results (PMS API 1.2.5). (optional) (default to 0)
	boostDialog := openapiclient.BoolInt(0) // BoolInt | Boost dialog in the audio track (PMS API 1.2.5). (optional) (default to 0)
	platform := "platform_example" // string | Client platform (some clients send this in addition to headers). (optional)
	audioBoost := int32(50) // int32 | Percentage of original audio loudness to use when transcoding (100 is equivalent to original volume, 50 is half, 200 is double, etc) (optional)
	audioChannelCount := int32(5) // int32 | Target video number of audio channels. (optional)
	autoAdjustQuality := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports ABR. (optional) (default to 0)
	autoAdjustSubtitle := openapiclient.BoolInt(0) // BoolInt | Indicates if the server should adjust subtitles based on Voice Activity Data. (optional) (default to 0)
	directPlay := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct playing the indicated content. (optional) (default to 0)
	directStream := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct streaming the video of the indicated content. (optional) (default to 0)
	directStreamAudio := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct streaming the audio of the indicated content. (optional) (default to 0)
	disableResolutionRotation := openapiclient.BoolInt(0) // BoolInt | Indicates if resolution should be adjusted for orientation. (optional) (default to 0)
	hasMDE := openapiclient.BoolInt(0) // BoolInt | Ignore client profiles when determining if direct play is possible. Only has an effect when directPlay=1 and both mediaIndex and partIndex are specified and neither are -1 (optional) (default to 0)
	location := "wan" // string | Network type of the client, can be used to help determine target bitrate. (optional)
	mediaBufferSize := int32(102400) // int32 | Buffer size used in playback (in KB). Clients should specify a lower bound if not known exactly. This value could make the difference between transcoding and direct play on bandwidth constrained networks. (optional)
	mediaIndex := int32(0) // int32 | Index of the media to transcode. -1 or not specified indicates let the server choose. (optional)
	musicBitrate := int32(5000) // int32 | Target bitrate for audio only files (in kbps, used to transcode). (optional)
	offset := float32(90.5) // float32 | Offset from the start of the media (in seconds). (optional)
	partIndex := int32(0) // int32 | Index of the part to transcode. -1 or not specified indicates the server should join parts together in a transcode (optional)
	path := "/library/metadata/151671" // string | Internal PMS path of the media to transcode. (optional)
	peakBitrate := int32(12000) // int32 | Maximum bitrate (in kbps) to use in ABR. (optional)
	photoResolution := "1080x1080" // string | Target photo resolution. (optional)
	protocol := "dash" // string | Indicates the network streaming protocol to be used for the transcode session: * 'http' - include the file in the http response such as MKV streaming * 'hls' - hls stream (RFC 8216) * 'dash' - dash stream (ISO/IEC 23009-1:2022) (optional)
	secondsPerSegment := int32(5) // int32 | Number of seconds to include in each transcoded segment (optional)
	subtitleSize := int32(50) // int32 | Percentage of original subtitle size to use when burning subtitles (100 is equivalent to original size, 50 is half, ect) (optional)
	subtitles := "burn" // string | Indicates how subtitles should be included: * 'auto' - Compute the appropriate subtitle setting automatically * 'burn' - Burn the selected subtitle; auto if no selected subtitle * 'none' - Ignore all subtitle streams * 'sidecar' - The selected subtitle should be provided as a sidecar * 'embedded' - The selected subtitle should be provided as an embedded stream * 'segmented' - The selected subtitle should be provided as a segmented stream (optional)
	maxVideoBitrate := int32(56) // int32 | Client-side maximum video bitrate cap in kbps (optional)
	videoResolution := "videoResolution_example" // string | Cap resolution string (e.g. 1920x1080) (optional)
	copyts := openapiclient.BoolInt(0) // BoolInt | Copy timestamps instead of re-encoding them (optional) (default to 0)
	videoBitrate := int32(12000) // int32 | Target video bitrate (in kbps). (optional)
	videoQuality := int32(50) // int32 | Target video quality. (optional)
	xPlexClientProfileExtra := "add-limitation(scope=videoCodec&scopeName=*&type=upperBound&name=video.frameRate&value=60&replace=true)+append-transcode-target-codec(type=videoProfile&context=streaming&videoCodec=h264%2Chevc&audioCodec=aac&protocol=dash)" // string | See [Profile Augmentations](#section/API-Info/Profile-Augmentations) . (optional)
	xPlexClientProfileName := "generic" // string | Which built in Client Profile to use in the decision. Generally should only be used to specify the Generic profile. (optional)
	xPlexSessionIdentifier := "xPlexSessionIdentifier_example" // string | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranscoderAPI.MakeDecision(context.Background(), transcodeType).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).AdvancedSubtitles(advancedSubtitles).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).Platform(platform).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).MaxVideoBitrate(maxVideoBitrate).VideoResolution(videoResolution).Copyts(copyts).VideoBitrate(videoBitrate).VideoQuality(videoQuality).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.MakeDecision``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MakeDecision`: MediaContainerWithDecision
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.MakeDecision`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transcodeType** | **string** | Type of transcode media | 

### Other Parameters

Other parameters are passed through a pointer to a apiMakeDecisionRequest struct via the builder pattern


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
 **transcodeSessionId** | **string** | Transcode session UUID | 
 **advancedSubtitles** | **string** | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * &#39;burn&#39; - Burn incompatible advanced text subtitles into the video stream * &#39;text&#39; - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost | 
 **normalizeLoudness** | [**BoolInt**](BoolInt.md) | Normalize audio loudness using analysis results (PMS API 1.2.5). | [default to 0]
 **boostDialog** | [**BoolInt**](BoolInt.md) | Boost dialog in the audio track (PMS API 1.2.5). | [default to 0]
 **platform** | **string** | Client platform (some clients send this in addition to headers). | 
 **audioBoost** | **int32** | Percentage of original audio loudness to use when transcoding (100 is equivalent to original volume, 50 is half, 200 is double, etc) | 
 **audioChannelCount** | **int32** | Target video number of audio channels. | 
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
 **maxVideoBitrate** | **int32** | Client-side maximum video bitrate cap in kbps | 
 **videoResolution** | **string** | Cap resolution string (e.g. 1920x1080) | 
 **copyts** | [**BoolInt**](BoolInt.md) | Copy timestamps instead of re-encoding them | [default to 0]
 **videoBitrate** | **int32** | Target video bitrate (in kbps). | 
 **videoQuality** | **int32** | Target video quality. | 
 **xPlexClientProfileExtra** | **string** | See [Profile Augmentations](#section/API-Info/Profile-Augmentations) . | 
 **xPlexClientProfileName** | **string** | Which built in Client Profile to use in the decision. Generally should only be used to specify the Generic profile. | 
 **xPlexSessionIdentifier** | **string** | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) | 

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


## StartTranscodeSession

> *os.File StartTranscodeSession(ctx, transcodeType, extension).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).AdvancedSubtitles(advancedSubtitles).Platform(platform).XPlexPlatform2(xPlexPlatform2).FastSeek(fastSeek).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).MaxVideoBitrate(maxVideoBitrate).VideoResolution(videoResolution).Copyts(copyts).VideoBitrate(videoBitrate).VideoQuality(videoQuality).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()

Start A Transcoding Session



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
	transcodeType := "transcodeType_example" // string | Type of transcode media
	extension := "extension_example" // string | Requested streaming resource extension, such as m3u8 or mpd for manifests; HTTP streaming can return a media container instead.
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	transcodeSessionId := "transcodeSessionId_example" // string | Transcode session UUID (optional)
	advancedSubtitles := "burn" // string | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * 'burn' - Burn incompatible advanced text subtitles into the video stream * 'text' - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost (optional)
	platform := "platform_example" // string | Client platform (some clients send this in addition to headers). (optional)
	xPlexPlatform2 := "xPlexPlatform_example" // string | Platform query form emitted by Playable.getStreamURL in Python PlexAPI revision 2423fbfff7cb293b58dc2007806dfdeb3233e2bd for external-player URLs; distinct from the header and lowercase platform selector. (optional)
	fastSeek := int32(56) // int32 | Fast-seek selector emitted as integer 0 or 1 by the same pinned streaming URL consumer. No server default is established. (optional)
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
	location := "wan" // string | Network type of the client, can be used to help determine target bitrate. (optional)
	mediaBufferSize := int32(102400) // int32 | Buffer size used in playback (in KB). Clients should specify a lower bound if not known exactly. This value could make the difference between transcoding and direct play on bandwidth constrained networks. (optional)
	mediaIndex := int32(0) // int32 | Index of the media to transcode. -1 or not specified indicates let the server choose. (optional)
	musicBitrate := int32(5000) // int32 | Target bitrate for audio only files (in kbps, used to transcode). (optional)
	offset := float32(90.5) // float32 | Offset from the start of the media (in seconds). (optional)
	partIndex := int32(0) // int32 | Index of the part to transcode. -1 or not specified indicates the server should join parts together in a transcode (optional)
	path := "/library/metadata/151671" // string | Internal PMS path of the media to transcode. (optional)
	peakBitrate := int32(12000) // int32 | Maximum bitrate (in kbps) to use in ABR. (optional)
	photoResolution := "1080x1080" // string | Target photo resolution. (optional)
	protocol := "dash" // string | Indicates the network streaming protocol to be used for the transcode session: * 'http' - include the file in the http response such as MKV streaming * 'hls' - hls stream (RFC 8216) * 'dash' - dash stream (ISO/IEC 23009-1:2022) (optional)
	secondsPerSegment := int32(5) // int32 | Number of seconds to include in each transcoded segment (optional)
	subtitleSize := int32(50) // int32 | Percentage of original subtitle size to use when burning subtitles (100 is equivalent to original size, 50 is half, ect) (optional)
	subtitles := "burn" // string | Indicates how subtitles should be included: * 'auto' - Compute the appropriate subtitle setting automatically * 'burn' - Burn the selected subtitle; auto if no selected subtitle * 'none' - Ignore all subtitle streams * 'sidecar' - The selected subtitle should be provided as a sidecar * 'embedded' - The selected subtitle should be provided as an embedded stream * 'segmented' - The selected subtitle should be provided as a segmented stream (optional)
	maxVideoBitrate := int32(56) // int32 | Client-side maximum video bitrate cap in kbps (optional)
	videoResolution := "videoResolution_example" // string | Cap resolution string (e.g. 1920x1080) (optional)
	copyts := openapiclient.BoolInt(0) // BoolInt | Copy timestamps instead of re-encoding them (optional) (default to 0)
	videoBitrate := int32(12000) // int32 | Target video bitrate (in kbps). (optional)
	videoQuality := int32(50) // int32 | Target video quality. (optional)
	xPlexClientProfileExtra := "add-limitation(scope=videoCodec&scopeName=*&type=upperBound&name=video.frameRate&value=60&replace=true)+append-transcode-target-codec(type=videoProfile&context=streaming&videoCodec=h264%2Chevc&audioCodec=aac&protocol=dash)" // string | See [Profile Augmentations](#section/API-Info/Profile-Augmentations) . (optional)
	xPlexClientProfileName := "generic" // string | Which built in Client Profile to use in the decision. Generally should only be used to specify the Generic profile. (optional)
	xPlexSessionIdentifier := "xPlexSessionIdentifier_example" // string | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranscoderAPI.StartTranscodeSession(context.Background(), transcodeType, extension).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).AdvancedSubtitles(advancedSubtitles).Platform(platform).XPlexPlatform2(xPlexPlatform2).FastSeek(fastSeek).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).MaxVideoBitrate(maxVideoBitrate).VideoResolution(videoResolution).Copyts(copyts).VideoBitrate(videoBitrate).VideoQuality(videoQuality).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.StartTranscodeSession``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartTranscodeSession`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.StartTranscodeSession`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transcodeType** | **string** | Type of transcode media | 
**extension** | **string** | Requested streaming resource extension, such as m3u8 or mpd for manifests; HTTP streaming can return a media container instead. | 

### Other Parameters

Other parameters are passed through a pointer to a apiStartTranscodeSessionRequest struct via the builder pattern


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
 **transcodeSessionId** | **string** | Transcode session UUID | 
 **advancedSubtitles** | **string** | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * &#39;burn&#39; - Burn incompatible advanced text subtitles into the video stream * &#39;text&#39; - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost | 
 **platform** | **string** | Client platform (some clients send this in addition to headers). | 
 **xPlexPlatform2** | **string** | Platform query form emitted by Playable.getStreamURL in Python PlexAPI revision 2423fbfff7cb293b58dc2007806dfdeb3233e2bd for external-player URLs; distinct from the header and lowercase platform selector. | 
 **fastSeek** | **int32** | Fast-seek selector emitted as integer 0 or 1 by the same pinned streaming URL consumer. No server default is established. | 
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
 **maxVideoBitrate** | **int32** | Client-side maximum video bitrate cap in kbps | 
 **videoResolution** | **string** | Cap resolution string (e.g. 1920x1080) | 
 **copyts** | [**BoolInt**](BoolInt.md) | Copy timestamps instead of re-encoding them | [default to 0]
 **videoBitrate** | **int32** | Target video bitrate (in kbps). | 
 **videoQuality** | **int32** | Target video quality. | 
 **xPlexClientProfileExtra** | **string** | See [Profile Augmentations](#section/API-Info/Profile-Augmentations) . | 
 **xPlexClientProfileName** | **string** | Which built in Client Profile to use in the decision. Generally should only be used to specify the Generic profile. | 
 **xPlexSessionIdentifier** | **string** | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/vnd.apple.mpegurl, text/html, video/x-matroska

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TranscodeImage

> *os.File TranscodeImage(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Url(url).Format(format).Width(width).Height(height).Quality(quality).Background(background).Upscale(upscale).MinSize(minSize).Rotate(rotate).Blur(blur).Saturation(saturation).Opacity(opacity).ChromaSubsampling(chromaSubsampling).BlendColor(blendColor).Execute()

Transcode an image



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
	url := "/library/metadata/265/thumb/1715112705" // string | The source URL for the image to transcode.  Note, if this URL requires a token such as `X-Plex-Token`, it should be given as a query parameter to this url. (optional)
	format := "format_example" // string | The output format for the image; defaults to jpg (optional)
	width := int32(56) // int32 | The desired width of the output image (optional)
	height := int32(56) // int32 | The desired height of the output image (optional)
	quality := int32(56) // int32 | The desired quality of the output.  -1 means the highest quality.  Defaults to -1 (optional)
	background := "#ff5522" // string | The background color to apply before painting the image.  Only really applicable if image has transparency.  Defaults to none (optional)
	upscale := openapiclient.BoolInt(0) // BoolInt | Indicates if image should be upscaled to the desired width/height.  Defaults to false (optional) (default to 0)
	minSize := openapiclient.BoolInt(0) // BoolInt | Indicates if image should be scaled to fit the smaller dimension.  By default (false) the image is scaled to fit within the width/height specified but if this parameter is true, it will allow overflowing one dimension to fit the other.  Essentially it is making the width/height minimum sizes of the image or sizing the image to fill the entire width/height even if it overflows one dimension. (optional) (default to 0)
	rotate := int32(56) // int32 | Obey EXIF rotation when 1; defaults to 1 according to the official PMS API 1.2.5 reference. (optional) (default to 1)
	blur := int32(56) // int32 | Apply a blur to the image, Defaults to 0 (none) (optional)
	saturation := int32(56) // int32 | Scale the image saturation by the specified percentage.  Defaults to 100 (optional)
	opacity := int32(56) // int32 | Render the image at the specified opacity percentage.  Defaults to 100 (optional)
	chromaSubsampling := int32(56) // int32 | Use the specified chroma subsambling.   - 0: 411   - 1: 420   - 2: 422   - 3: 444 Defaults to 3 (444) (optional)
	blendColor := "#ff5522" // string | The color to blend with the image.  Defaults to none (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranscoderAPI.TranscodeImage(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Url(url).Format(format).Width(width).Height(height).Quality(quality).Background(background).Upscale(upscale).MinSize(minSize).Rotate(rotate).Blur(blur).Saturation(saturation).Opacity(opacity).ChromaSubsampling(chromaSubsampling).BlendColor(blendColor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.TranscodeImage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranscodeImage`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.TranscodeImage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTranscodeImageRequest struct via the builder pattern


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
 **url** | **string** | The source URL for the image to transcode.  Note, if this URL requires a token such as &#x60;X-Plex-Token&#x60;, it should be given as a query parameter to this url. | 
 **format** | **string** | The output format for the image; defaults to jpg | 
 **width** | **int32** | The desired width of the output image | 
 **height** | **int32** | The desired height of the output image | 
 **quality** | **int32** | The desired quality of the output.  -1 means the highest quality.  Defaults to -1 | 
 **background** | **string** | The background color to apply before painting the image.  Only really applicable if image has transparency.  Defaults to none | 
 **upscale** | [**BoolInt**](BoolInt.md) | Indicates if image should be upscaled to the desired width/height.  Defaults to false | [default to 0]
 **minSize** | [**BoolInt**](BoolInt.md) | Indicates if image should be scaled to fit the smaller dimension.  By default (false) the image is scaled to fit within the width/height specified but if this parameter is true, it will allow overflowing one dimension to fit the other.  Essentially it is making the width/height minimum sizes of the image or sizing the image to fill the entire width/height even if it overflows one dimension. | [default to 0]
 **rotate** | **int32** | Obey EXIF rotation when 1; defaults to 1 according to the official PMS API 1.2.5 reference. | [default to 1]
 **blur** | **int32** | Apply a blur to the image, Defaults to 0 (none) | 
 **saturation** | **int32** | Scale the image saturation by the specified percentage.  Defaults to 100 | 
 **opacity** | **int32** | Render the image at the specified opacity percentage.  Defaults to 100 | 
 **chromaSubsampling** | **int32** | Use the specified chroma subsambling.   - 0: 411   - 1: 420   - 2: 422   - 3: 444 Defaults to 3 (444) | 
 **blendColor** | **string** | The color to blend with the image.  Defaults to none | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: image/jpeg, image/png, image/x-portable-pixmap, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TranscodeMusic

> SuccessResponse TranscodeMusic(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()

Transcode Music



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
	resp, r, err := apiClient.TranscoderAPI.TranscodeMusic(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.TranscodeMusic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranscodeMusic`: SuccessResponse
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.TranscodeMusic`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTranscodeMusicRequest struct via the builder pattern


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


## TranscodeSubtitles

> *os.File TranscodeSubtitles(ctx, transcodeType).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).AdvancedSubtitles(advancedSubtitles).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).Platform(platform).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).MaxVideoBitrate(maxVideoBitrate).VideoResolution(videoResolution).Copyts(copyts).VideoBitrate(videoBitrate).VideoQuality(videoQuality).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()

Transcode subtitles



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
	transcodeType := "transcodeType_example" // string | Type of transcode media
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	transcodeSessionId := "transcodeSessionId_example" // string | Transcode session UUID (optional)
	advancedSubtitles := "burn" // string | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * 'burn' - Burn incompatible advanced text subtitles into the video stream * 'text' - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost (optional)
	normalizeLoudness := openapiclient.BoolInt(0) // BoolInt | Audio loudness normalization option accepted in the shared transcoding request parameters (PMS API 1.2.5). (optional) (default to 0)
	boostDialog := openapiclient.BoolInt(0) // BoolInt | Dialog enhancement option accepted in the shared transcoding request parameters (PMS API 1.2.5). (optional) (default to 0)
	platform := "platform_example" // string | Client platform (some clients send this in addition to headers). (optional)
	audioBoost := int32(50) // int32 | Percentage of original audio loudness to use when transcoding (100 is equivalent to original volume, 50 is half, 200 is double, etc) (optional)
	audioChannelCount := int32(5) // int32 | Target video number of audio channels. (optional)
	autoAdjustQuality := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports ABR. (optional) (default to 0)
	autoAdjustSubtitle := openapiclient.BoolInt(0) // BoolInt | Indicates if the server should adjust subtitles based on Voice Activity Data. (optional) (default to 0)
	directPlay := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct playing the indicated content. (optional) (default to 0)
	directStream := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct streaming the video of the indicated content. (optional) (default to 0)
	directStreamAudio := openapiclient.BoolInt(0) // BoolInt | Indicates the client supports direct streaming the audio of the indicated content. (optional) (default to 0)
	disableResolutionRotation := openapiclient.BoolInt(0) // BoolInt | Indicates if resolution should be adjusted for orientation. (optional) (default to 0)
	hasMDE := openapiclient.BoolInt(0) // BoolInt | Ignore client profiles when determining if direct play is possible. Only has an effect when directPlay=1 and both mediaIndex and partIndex are specified and neither are -1 (optional) (default to 0)
	location := "wan" // string | Network type of the client, can be used to help determine target bitrate. (optional)
	mediaBufferSize := int32(102400) // int32 | Buffer size used in playback (in KB). Clients should specify a lower bound if not known exactly. This value could make the difference between transcoding and direct play on bandwidth constrained networks. (optional)
	mediaIndex := int32(0) // int32 | Index of the media to transcode. -1 or not specified indicates let the server choose. (optional)
	musicBitrate := int32(5000) // int32 | Target bitrate for audio only files (in kbps, used to transcode). (optional)
	offset := float32(90.5) // float32 | Offset from the start of the media (in seconds). (optional)
	partIndex := int32(0) // int32 | Index of the part to transcode. -1 or not specified indicates the server should join parts together in a transcode (optional)
	path := "/library/metadata/151671" // string | Internal PMS path of the media to transcode. (optional)
	peakBitrate := int32(12000) // int32 | Maximum bitrate (in kbps) to use in ABR. (optional)
	photoResolution := "1080x1080" // string | Target photo resolution. (optional)
	protocol := "dash" // string | Indicates the network streaming protocol to be used for the transcode session: * 'http' - include the file in the http response such as MKV streaming * 'hls' - hls stream (RFC 8216) * 'dash' - dash stream (ISO/IEC 23009-1:2022) (optional)
	secondsPerSegment := int32(5) // int32 | Number of seconds to include in each transcoded segment (optional)
	subtitleSize := int32(50) // int32 | Percentage of original subtitle size to use when burning subtitles (100 is equivalent to original size, 50 is half, ect) (optional)
	subtitles := "burn" // string | Indicates how subtitles should be included: * 'auto' - Compute the appropriate subtitle setting automatically * 'burn' - Burn the selected subtitle; auto if no selected subtitle * 'none' - Ignore all subtitle streams * 'sidecar' - The selected subtitle should be provided as a sidecar * 'embedded' - The selected subtitle should be provided as an embedded stream * 'segmented' - The selected subtitle should be provided as a segmented stream (optional)
	maxVideoBitrate := int32(56) // int32 | Client-side maximum video bitrate cap in kbps (optional)
	videoResolution := "videoResolution_example" // string | Cap resolution string (e.g. 1920x1080) (optional)
	copyts := openapiclient.BoolInt(0) // BoolInt | Copy timestamps instead of re-encoding them (optional) (default to 0)
	videoBitrate := int32(12000) // int32 | Target video bitrate (in kbps). (optional)
	videoQuality := int32(50) // int32 | Target video quality. (optional)
	xPlexClientProfileExtra := "add-limitation(scope=videoCodec&scopeName=*&type=upperBound&name=video.frameRate&value=60&replace=true)+append-transcode-target-codec(type=videoProfile&context=streaming&videoCodec=h264%2Chevc&audioCodec=aac&protocol=dash)" // string | See [Profile Augmentations](#section/API-Info/Profile-Augmentations) . (optional)
	xPlexClientProfileName := "generic" // string | Which built in Client Profile to use in the decision. Generally should only be used to specify the Generic profile. (optional)
	xPlexSessionIdentifier := "xPlexSessionIdentifier_example" // string | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TranscoderAPI.TranscodeSubtitles(context.Background(), transcodeType).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).AdvancedSubtitles(advancedSubtitles).NormalizeLoudness(normalizeLoudness).BoostDialog(boostDialog).Platform(platform).AudioBoost(audioBoost).AudioChannelCount(audioChannelCount).AutoAdjustQuality(autoAdjustQuality).AutoAdjustSubtitle(autoAdjustSubtitle).DirectPlay(directPlay).DirectStream(directStream).DirectStreamAudio(directStreamAudio).DisableResolutionRotation(disableResolutionRotation).HasMDE(hasMDE).Location(location).MediaBufferSize(mediaBufferSize).MediaIndex(mediaIndex).MusicBitrate(musicBitrate).Offset(offset).PartIndex(partIndex).Path(path).PeakBitrate(peakBitrate).PhotoResolution(photoResolution).Protocol(protocol).SecondsPerSegment(secondsPerSegment).SubtitleSize(subtitleSize).Subtitles(subtitles).MaxVideoBitrate(maxVideoBitrate).VideoResolution(videoResolution).Copyts(copyts).VideoBitrate(videoBitrate).VideoQuality(videoQuality).XPlexClientProfileExtra(xPlexClientProfileExtra).XPlexClientProfileName(xPlexClientProfileName).XPlexSessionIdentifier(xPlexSessionIdentifier).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.TranscodeSubtitles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TranscodeSubtitles`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `TranscoderAPI.TranscodeSubtitles`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transcodeType** | **string** | Type of transcode media | 

### Other Parameters

Other parameters are passed through a pointer to a apiTranscodeSubtitlesRequest struct via the builder pattern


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
 **transcodeSessionId** | **string** | Transcode session UUID | 
 **advancedSubtitles** | **string** | Indicates how incompatible advanced subtitles (such as ass/ssa) should be included: * &#39;burn&#39; - Burn incompatible advanced text subtitles into the video stream * &#39;text&#39; - Transcode incompatible advanced text subtitles to a compatible text format, even if some markup is lost | 
 **normalizeLoudness** | [**BoolInt**](BoolInt.md) | Audio loudness normalization option accepted in the shared transcoding request parameters (PMS API 1.2.5). | [default to 0]
 **boostDialog** | [**BoolInt**](BoolInt.md) | Dialog enhancement option accepted in the shared transcoding request parameters (PMS API 1.2.5). | [default to 0]
 **platform** | **string** | Client platform (some clients send this in addition to headers). | 
 **audioBoost** | **int32** | Percentage of original audio loudness to use when transcoding (100 is equivalent to original volume, 50 is half, 200 is double, etc) | 
 **audioChannelCount** | **int32** | Target video number of audio channels. | 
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
 **maxVideoBitrate** | **int32** | Client-side maximum video bitrate cap in kbps | 
 **videoResolution** | **string** | Cap resolution string (e.g. 1920x1080) | 
 **copyts** | [**BoolInt**](BoolInt.md) | Copy timestamps instead of re-encoding them | [default to 0]
 **videoBitrate** | **int32** | Target video bitrate (in kbps). | 
 **videoQuality** | **int32** | Target video quality. | 
 **xPlexClientProfileExtra** | **string** | See [Profile Augmentations](#section/API-Info/Profile-Augmentations) . | 
 **xPlexClientProfileName** | **string** | Which built in Client Profile to use in the decision. Generally should only be used to specify the Generic profile. | 
 **xPlexSessionIdentifier** | **string** | Unique per client playback session.  Used if a client can playback multiple items at a time (such as a browser with multiple tabs) | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/srt, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TriggerFallback

> TriggerFallback(ctx, transcodeType).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).Execute()

Manually trigger a transcoder fallback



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
	transcodeType := "transcodeType_example" // string | Type of transcode media
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	transcodeSessionId := "transcodeSessionId_example" // string | Transcode session UUID (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TranscoderAPI.TriggerFallback(context.Background(), transcodeType).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TranscodeSessionId(transcodeSessionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TranscoderAPI.TriggerFallback``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transcodeType** | **string** | Type of transcode media | 

### Other Parameters

Other parameters are passed through a pointer to a apiTriggerFallbackRequest struct via the builder pattern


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
 **transcodeSessionId** | **string** | Transcode session UUID | 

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

