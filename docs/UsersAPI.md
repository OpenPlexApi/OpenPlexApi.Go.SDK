# \UsersAPI

All URIs are relative to *https://1-2-3-4.0123456789abcdef0123456789abcdef.plex.direct:32400*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetMyPlexAccount**](UsersAPI.md#GetMyPlexAccount) | **Get** /myplex/account | Get MyPlex Account
[**UnclaimMyPlexAccount**](UsersAPI.md#UnclaimMyPlexAccount) | **Delete** /myplex/account | Unclaim the server



## GetMyPlexAccount

> MyPlexStatusResponse GetMyPlexAccount(ctx).Execute()

Get MyPlex Account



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
	resp, r, err := apiClient.UsersAPI.GetMyPlexAccount(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsersAPI.GetMyPlexAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMyPlexAccount`: MyPlexStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `UsersAPI.GetMyPlexAccount`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetMyPlexAccountRequest struct via the builder pattern


### Return type

[**MyPlexStatusResponse**](MyPlexStatusResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnclaimMyPlexAccount

> MyPlexStatusResponse UnclaimMyPlexAccount(ctx).Execute()

Unclaim the server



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
	resp, r, err := apiClient.UsersAPI.UnclaimMyPlexAccount(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsersAPI.UnclaimMyPlexAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnclaimMyPlexAccount`: MyPlexStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `UsersAPI.UnclaimMyPlexAccount`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiUnclaimMyPlexAccountRequest struct via the builder pattern


### Return type

[**MyPlexStatusResponse**](MyPlexStatusResponse.md)

### Authorization

[token](../README.md#token)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, text/html

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

