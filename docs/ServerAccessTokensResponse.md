# ServerAccessTokensResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessTokens** | Pointer to [**[]ServerAccessToken**](ServerAccessToken.md) |  | [optional] 

## Methods

### NewServerAccessTokensResponse

`func NewServerAccessTokensResponse() *ServerAccessTokensResponse`

NewServerAccessTokensResponse instantiates a new ServerAccessTokensResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServerAccessTokensResponseWithDefaults

`func NewServerAccessTokensResponseWithDefaults() *ServerAccessTokensResponse`

NewServerAccessTokensResponseWithDefaults instantiates a new ServerAccessTokensResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessTokens

`func (o *ServerAccessTokensResponse) GetAccessTokens() []ServerAccessToken`

GetAccessTokens returns the AccessTokens field if non-nil, zero value otherwise.

### GetAccessTokensOk

`func (o *ServerAccessTokensResponse) GetAccessTokensOk() (*[]ServerAccessToken, bool)`

GetAccessTokensOk returns a tuple with the AccessTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessTokens

`func (o *ServerAccessTokensResponse) SetAccessTokens(v []ServerAccessToken)`

SetAccessTokens sets AccessTokens field to given value.

### HasAccessTokens

`func (o *ServerAccessTokensResponse) HasAccessTokens() bool`

HasAccessTokens returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


