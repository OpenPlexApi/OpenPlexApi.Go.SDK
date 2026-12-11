# \UltraBlurAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetColors**](UltraBlurAPI.md#GetColors) | **Get** /services/ultrablur/colors | Get UltraBlur Colors
[**GetImage**](UltraBlurAPI.md#GetImage) | **Get** /services/ultrablur/image | Get UltraBlur Image



## GetColors

> UltraBlurColorsResponse GetColors(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Url(url).Execute()

Get UltraBlur Colors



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
	url := "/library/metadata/217745/art/1718931408" // string | Url for image which requires color extraction. Can be relative PMS library path or absolute url. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UltraBlurAPI.GetColors(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).Url(url).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UltraBlurAPI.GetColors``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetColors`: UltraBlurColorsResponse
	fmt.Fprintf(os.Stdout, "Response from `UltraBlurAPI.GetColors`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetColorsRequest struct via the builder pattern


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
 **url** | **string** | Url for image which requires color extraction. Can be relative PMS library path or absolute url. | 

### Return type

[**UltraBlurColorsResponse**](UltraBlurColorsResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetImage

> *os.File GetImage(ctx).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TopLeft(topLeft).TopRight(topRight).BottomRight(bottomRight).BottomLeft(bottomLeft).Width(width).Height(height).Noise(noise).Execute()

Get UltraBlur Image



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
	topLeft := "3f280a" // string | The base color (hex) for the top left quadrant. (optional)
	topRight := "6b4713" // string | The base color (hex) for the top right quadrant. (optional)
	bottomRight := "0f2a43" // string | The base color (hex) for the bottom right quadrant. (optional)
	bottomLeft := "1c425d" // string | The base color (hex) for the bottom left quadrant. (optional)
	width := int32(1920) // int32 | Width in pixels for the image. (optional)
	height := int32(1080) // int32 | Height in pixels for the image. (optional)
	noise := openapiclient.BoolInt(0) // BoolInt | Whether to add noise to the ouput image. Noise can reduce color banding with the gradients. Image sizes with noise will be larger. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UltraBlurAPI.GetImage(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).TopLeft(topLeft).TopRight(topRight).BottomRight(bottomRight).BottomLeft(bottomLeft).Width(width).Height(height).Noise(noise).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UltraBlurAPI.GetImage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetImage`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `UltraBlurAPI.GetImage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetImageRequest struct via the builder pattern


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
 **topLeft** | **string** | The base color (hex) for the top left quadrant. | 
 **topRight** | **string** | The base color (hex) for the top right quadrant. | 
 **bottomRight** | **string** | The base color (hex) for the bottom right quadrant. | 
 **bottomLeft** | **string** | The base color (hex) for the bottom left quadrant. | 
 **width** | **int32** | Width in pixels for the image. | 
 **height** | **int32** | Height in pixels for the image. | 
 **noise** | [**BoolInt**](BoolInt.md) | Whether to add noise to the ouput image. Noise can reduce color banding with the gradients. Image sizes with noise will be larger. | [default to 0]

### Return type

[***os.File**](*os.File.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: image/png, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

