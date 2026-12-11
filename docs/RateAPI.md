# \RateAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SetRating**](RateAPI.md#SetRating) | **Put** /:/rate | Rate an item



## SetRating

> SetRating(ctx).XPlexClientIdentifier(xPlexClientIdentifier).Identifier(identifier).Key(key).RatingValue(ratingValue).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).RatedAt(ratedAt).Execute()

Rate an item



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
	key := "key_example" // string | The key of the item to rate.  This is the `ratingKey` found in metadata items
	ratingValue := openapiclient.setRating_rating_parameter{Float32: new(float32)} // SetRatingRatingParameter | Rating from 0 to 10, or -1 to clear the user rating. The reset sentinel is emitted by RatingMixin.rate and checked by edit_rating in [Python PlexAPI at 2423fbfff7cb293b58dc2007806dfdeb3233e2bd](https://github.com/pkkid/python-plexapi/blob/2423fbfff7cb293b58dc2007806dfdeb3233e2bd/plexapi/mixins/rating.py).
	xPlexProduct := "Plex for Roku" // string | The name of the client product (optional)
	xPlexVersion := "2.4.1" // string | The version of the client application (optional)
	xPlexPlatform := "Roku" // string | The platform of the client (optional)
	xPlexPlatformVersion := "4.3 build 1057" // string | The version of the platform (optional)
	xPlexDevice := "Roku 3" // string | A relatively friendly name for the client device (optional)
	xPlexModel := "4200X" // string | A potentially less friendly identifier for the device model (optional)
	xPlexDeviceVendor := "Roku" // string | The device vendor (optional)
	xPlexDeviceName := "Living Room TV" // string | A friendly name for the client (optional)
	xPlexMarketplace := "googlePlay" // string | The marketplace on which the client application is distributed (optional)
	ratedAt := int32(56) // int32 | The time when the rating occurred.  If not present, interpreted as now. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.RateAPI.SetRating(context.Background()).XPlexClientIdentifier(xPlexClientIdentifier).Identifier(identifier).Key(key).RatingValue(ratingValue).XPlexProduct(xPlexProduct).XPlexVersion(xPlexVersion).XPlexPlatform(xPlexPlatform).XPlexPlatformVersion(xPlexPlatformVersion).XPlexDevice(xPlexDevice).XPlexModel(xPlexModel).XPlexDeviceVendor(xPlexDeviceVendor).XPlexDeviceName(xPlexDeviceName).XPlexMarketplace(xPlexMarketplace).RatedAt(ratedAt).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RateAPI.SetRating``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetRatingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xPlexClientIdentifier** | **string** | An opaque identifier unique to the client | 
 **identifier** | **string** | The identifier of the media provider containing the media to rate.  Typically &#x60;com.plexapp.plugins.library&#x60; | 
 **key** | **string** | The key of the item to rate.  This is the &#x60;ratingKey&#x60; found in metadata items | 
 **ratingValue** | [**SetRatingRatingParameter**](SetRatingRatingParameter.md) | Rating from 0 to 10, or -1 to clear the user rating. The reset sentinel is emitted by RatingMixin.rate and checked by edit_rating in [Python PlexAPI at 2423fbfff7cb293b58dc2007806dfdeb3233e2bd](https://github.com/pkkid/python-plexapi/blob/2423fbfff7cb293b58dc2007806dfdeb3233e2bd/plexapi/mixins/rating.py). | 
 **xPlexProduct** | **string** | The name of the client product | 
 **xPlexVersion** | **string** | The version of the client application | 
 **xPlexPlatform** | **string** | The platform of the client | 
 **xPlexPlatformVersion** | **string** | The version of the platform | 
 **xPlexDevice** | **string** | A relatively friendly name for the client device | 
 **xPlexModel** | **string** | A potentially less friendly identifier for the device model | 
 **xPlexDeviceVendor** | **string** | The device vendor | 
 **xPlexDeviceName** | **string** | A friendly name for the client | 
 **xPlexMarketplace** | **string** | The marketplace on which the client application is distributed | 
 **ratedAt** | **int32** | The time when the rating occurred.  If not present, interpreted as now. | 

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

