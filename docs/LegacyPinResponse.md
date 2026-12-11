# LegacyPinResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthToken** | Pointer to **string** | The Plex authentication token | [optional] 
**ClientIdentifier** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** | The 4-character PIN code | [optional] 
**ExpiresIn** | Pointer to **int32** |  | [optional] 
**Id** | Pointer to **int32** | The PIN ID | [optional] 
**Trusted** | Pointer to **bool** |  | [optional] 

## Methods

### NewLegacyPinResponse

`func NewLegacyPinResponse() *LegacyPinResponse`

NewLegacyPinResponse instantiates a new LegacyPinResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyPinResponseWithDefaults

`func NewLegacyPinResponseWithDefaults() *LegacyPinResponse`

NewLegacyPinResponseWithDefaults instantiates a new LegacyPinResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthToken

`func (o *LegacyPinResponse) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *LegacyPinResponse) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *LegacyPinResponse) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *LegacyPinResponse) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.

### GetClientIdentifier

`func (o *LegacyPinResponse) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *LegacyPinResponse) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *LegacyPinResponse) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.

### HasClientIdentifier

`func (o *LegacyPinResponse) HasClientIdentifier() bool`

HasClientIdentifier returns a boolean if a field has been set.

### GetCode

`func (o *LegacyPinResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *LegacyPinResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *LegacyPinResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *LegacyPinResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetExpiresIn

`func (o *LegacyPinResponse) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *LegacyPinResponse) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *LegacyPinResponse) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *LegacyPinResponse) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetId

`func (o *LegacyPinResponse) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LegacyPinResponse) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LegacyPinResponse) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *LegacyPinResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTrusted

`func (o *LegacyPinResponse) GetTrusted() bool`

GetTrusted returns the Trusted field if non-nil, zero value otherwise.

### GetTrustedOk

`func (o *LegacyPinResponse) GetTrustedOk() (*bool, bool)`

GetTrustedOk returns a tuple with the Trusted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrusted

`func (o *LegacyPinResponse) SetTrusted(v bool)`

SetTrusted sets Trusted field to given value.

### HasTrusted

`func (o *LegacyPinResponse) HasTrusted() bool`

HasTrusted returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


