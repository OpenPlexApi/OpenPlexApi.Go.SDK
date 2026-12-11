# AuthTokenResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthToken** | Pointer to **string** | The Plex authentication token | [optional] 
**ClientIdentifier** | Pointer to **string** |  | [optional] 
**Jwt** | Pointer to **string** | JWT token for device authentication | [optional] 

## Methods

### NewAuthTokenResponse

`func NewAuthTokenResponse() *AuthTokenResponse`

NewAuthTokenResponse instantiates a new AuthTokenResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthTokenResponseWithDefaults

`func NewAuthTokenResponseWithDefaults() *AuthTokenResponse`

NewAuthTokenResponseWithDefaults instantiates a new AuthTokenResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthToken

`func (o *AuthTokenResponse) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *AuthTokenResponse) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *AuthTokenResponse) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *AuthTokenResponse) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.

### GetClientIdentifier

`func (o *AuthTokenResponse) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *AuthTokenResponse) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *AuthTokenResponse) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.

### HasClientIdentifier

`func (o *AuthTokenResponse) HasClientIdentifier() bool`

HasClientIdentifier returns a boolean if a field has been set.

### GetJwt

`func (o *AuthTokenResponse) GetJwt() string`

GetJwt returns the Jwt field if non-nil, zero value otherwise.

### GetJwtOk

`func (o *AuthTokenResponse) GetJwtOk() (*string, bool)`

GetJwtOk returns a tuple with the Jwt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJwt

`func (o *AuthTokenResponse) SetJwt(v string)`

SetJwt sets Jwt field to given value.

### HasJwt

`func (o *AuthTokenResponse) HasJwt() bool`

HasJwt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


