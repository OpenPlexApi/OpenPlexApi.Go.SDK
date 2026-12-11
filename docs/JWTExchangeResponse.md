# JWTExchangeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthToken** | Pointer to **string** | The Plex authentication token | [optional] 

## Methods

### NewJWTExchangeResponse

`func NewJWTExchangeResponse() *JWTExchangeResponse`

NewJWTExchangeResponse instantiates a new JWTExchangeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJWTExchangeResponseWithDefaults

`func NewJWTExchangeResponseWithDefaults() *JWTExchangeResponse`

NewJWTExchangeResponseWithDefaults instantiates a new JWTExchangeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthToken

`func (o *JWTExchangeResponse) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *JWTExchangeResponse) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *JWTExchangeResponse) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *JWTExchangeResponse) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


