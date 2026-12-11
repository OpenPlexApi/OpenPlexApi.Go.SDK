# OAuthPinResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthToken** | Pointer to **NullableString** |  | [optional] 
**ClientIdentifier** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **string** |  | [optional] 
**ExpiresIn** | Pointer to **int32** |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**NewRegistration** | Pointer to **NullableBool** | Whether the linked device is newly registered; null was observed for unlinked PINs. | [optional] 
**Product** | Pointer to **string** |  | [optional] 
**Qr** | Pointer to **string** |  | [optional] 
**Trusted** | Pointer to **bool** |  | [optional] 
**Location** | Pointer to [**GeoIPResponse**](GeoIPResponse.md) |  | [optional] 

## Methods

### NewOAuthPinResponse

`func NewOAuthPinResponse() *OAuthPinResponse`

NewOAuthPinResponse instantiates a new OAuthPinResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOAuthPinResponseWithDefaults

`func NewOAuthPinResponseWithDefaults() *OAuthPinResponse`

NewOAuthPinResponseWithDefaults instantiates a new OAuthPinResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthToken

`func (o *OAuthPinResponse) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *OAuthPinResponse) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *OAuthPinResponse) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *OAuthPinResponse) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.

### SetAuthTokenNil

`func (o *OAuthPinResponse) SetAuthTokenNil(b bool)`

 SetAuthTokenNil sets the value for AuthToken to be an explicit nil

### UnsetAuthToken
`func (o *OAuthPinResponse) UnsetAuthToken()`

UnsetAuthToken ensures that no value is present for AuthToken, not even an explicit nil
### GetClientIdentifier

`func (o *OAuthPinResponse) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *OAuthPinResponse) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *OAuthPinResponse) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.

### HasClientIdentifier

`func (o *OAuthPinResponse) HasClientIdentifier() bool`

HasClientIdentifier returns a boolean if a field has been set.

### GetCode

`func (o *OAuthPinResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *OAuthPinResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *OAuthPinResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *OAuthPinResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetCreatedAt

`func (o *OAuthPinResponse) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OAuthPinResponse) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OAuthPinResponse) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *OAuthPinResponse) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetExpiresAt

`func (o *OAuthPinResponse) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *OAuthPinResponse) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *OAuthPinResponse) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *OAuthPinResponse) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetExpiresIn

`func (o *OAuthPinResponse) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *OAuthPinResponse) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *OAuthPinResponse) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *OAuthPinResponse) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetId

`func (o *OAuthPinResponse) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OAuthPinResponse) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OAuthPinResponse) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *OAuthPinResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetNewRegistration

`func (o *OAuthPinResponse) GetNewRegistration() bool`

GetNewRegistration returns the NewRegistration field if non-nil, zero value otherwise.

### GetNewRegistrationOk

`func (o *OAuthPinResponse) GetNewRegistrationOk() (*bool, bool)`

GetNewRegistrationOk returns a tuple with the NewRegistration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewRegistration

`func (o *OAuthPinResponse) SetNewRegistration(v bool)`

SetNewRegistration sets NewRegistration field to given value.

### HasNewRegistration

`func (o *OAuthPinResponse) HasNewRegistration() bool`

HasNewRegistration returns a boolean if a field has been set.

### SetNewRegistrationNil

`func (o *OAuthPinResponse) SetNewRegistrationNil(b bool)`

 SetNewRegistrationNil sets the value for NewRegistration to be an explicit nil

### UnsetNewRegistration
`func (o *OAuthPinResponse) UnsetNewRegistration()`

UnsetNewRegistration ensures that no value is present for NewRegistration, not even an explicit nil
### GetProduct

`func (o *OAuthPinResponse) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *OAuthPinResponse) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *OAuthPinResponse) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *OAuthPinResponse) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetQr

`func (o *OAuthPinResponse) GetQr() string`

GetQr returns the Qr field if non-nil, zero value otherwise.

### GetQrOk

`func (o *OAuthPinResponse) GetQrOk() (*string, bool)`

GetQrOk returns a tuple with the Qr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQr

`func (o *OAuthPinResponse) SetQr(v string)`

SetQr sets Qr field to given value.

### HasQr

`func (o *OAuthPinResponse) HasQr() bool`

HasQr returns a boolean if a field has been set.

### GetTrusted

`func (o *OAuthPinResponse) GetTrusted() bool`

GetTrusted returns the Trusted field if non-nil, zero value otherwise.

### GetTrustedOk

`func (o *OAuthPinResponse) GetTrustedOk() (*bool, bool)`

GetTrustedOk returns a tuple with the Trusted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrusted

`func (o *OAuthPinResponse) SetTrusted(v bool)`

SetTrusted sets Trusted field to given value.

### HasTrusted

`func (o *OAuthPinResponse) HasTrusted() bool`

HasTrusted returns a boolean if a field has been set.

### GetLocation

`func (o *OAuthPinResponse) GetLocation() GeoIPResponse`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *OAuthPinResponse) GetLocationOk() (*GeoIPResponse, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *OAuthPinResponse) SetLocation(v GeoIPResponse)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *OAuthPinResponse) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


