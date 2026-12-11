# OAuthPinLinkRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthToken** | Pointer to **string** |  | [optional] 
**Pin** | Pointer to **string** |  | [optional] 

## Methods

### NewOAuthPinLinkRequest

`func NewOAuthPinLinkRequest() *OAuthPinLinkRequest`

NewOAuthPinLinkRequest instantiates a new OAuthPinLinkRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOAuthPinLinkRequestWithDefaults

`func NewOAuthPinLinkRequestWithDefaults() *OAuthPinLinkRequest`

NewOAuthPinLinkRequestWithDefaults instantiates a new OAuthPinLinkRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthToken

`func (o *OAuthPinLinkRequest) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *OAuthPinLinkRequest) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *OAuthPinLinkRequest) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *OAuthPinLinkRequest) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.

### GetPin

`func (o *OAuthPinLinkRequest) GetPin() string`

GetPin returns the Pin field if non-nil, zero value otherwise.

### GetPinOk

`func (o *OAuthPinLinkRequest) GetPinOk() (*string, bool)`

GetPinOk returns a tuple with the Pin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPin

`func (o *OAuthPinLinkRequest) SetPin(v string)`

SetPin sets Pin field to given value.

### HasPin

`func (o *OAuthPinLinkRequest) HasPin() bool`

HasPin returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


