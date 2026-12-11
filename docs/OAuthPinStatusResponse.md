# OAuthPinStatusResponse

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
**PmsIdentifier** | Pointer to **NullableString** |  | [optional] 
**PmsVersion** | Pointer to **NullableString** |  | [optional] 
**Product** | Pointer to **string** |  | [optional] 
**Qr** | Pointer to **string** |  | [optional] 
**Trusted** | Pointer to **bool** |  | [optional] 
**Location** | Pointer to [**GeoIPResponse**](GeoIPResponse.md) |  | [optional] 

## Methods

### NewOAuthPinStatusResponse

`func NewOAuthPinStatusResponse() *OAuthPinStatusResponse`

NewOAuthPinStatusResponse instantiates a new OAuthPinStatusResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOAuthPinStatusResponseWithDefaults

`func NewOAuthPinStatusResponseWithDefaults() *OAuthPinStatusResponse`

NewOAuthPinStatusResponseWithDefaults instantiates a new OAuthPinStatusResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthToken

`func (o *OAuthPinStatusResponse) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *OAuthPinStatusResponse) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *OAuthPinStatusResponse) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *OAuthPinStatusResponse) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.

### SetAuthTokenNil

`func (o *OAuthPinStatusResponse) SetAuthTokenNil(b bool)`

 SetAuthTokenNil sets the value for AuthToken to be an explicit nil

### UnsetAuthToken
`func (o *OAuthPinStatusResponse) UnsetAuthToken()`

UnsetAuthToken ensures that no value is present for AuthToken, not even an explicit nil
### GetClientIdentifier

`func (o *OAuthPinStatusResponse) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *OAuthPinStatusResponse) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *OAuthPinStatusResponse) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.

### HasClientIdentifier

`func (o *OAuthPinStatusResponse) HasClientIdentifier() bool`

HasClientIdentifier returns a boolean if a field has been set.

### GetCode

`func (o *OAuthPinStatusResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *OAuthPinStatusResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *OAuthPinStatusResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *OAuthPinStatusResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetCreatedAt

`func (o *OAuthPinStatusResponse) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OAuthPinStatusResponse) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OAuthPinStatusResponse) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *OAuthPinStatusResponse) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetExpiresAt

`func (o *OAuthPinStatusResponse) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *OAuthPinStatusResponse) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *OAuthPinStatusResponse) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *OAuthPinStatusResponse) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetExpiresIn

`func (o *OAuthPinStatusResponse) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *OAuthPinStatusResponse) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *OAuthPinStatusResponse) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *OAuthPinStatusResponse) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetId

`func (o *OAuthPinStatusResponse) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OAuthPinStatusResponse) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OAuthPinStatusResponse) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *OAuthPinStatusResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetNewRegistration

`func (o *OAuthPinStatusResponse) GetNewRegistration() bool`

GetNewRegistration returns the NewRegistration field if non-nil, zero value otherwise.

### GetNewRegistrationOk

`func (o *OAuthPinStatusResponse) GetNewRegistrationOk() (*bool, bool)`

GetNewRegistrationOk returns a tuple with the NewRegistration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewRegistration

`func (o *OAuthPinStatusResponse) SetNewRegistration(v bool)`

SetNewRegistration sets NewRegistration field to given value.

### HasNewRegistration

`func (o *OAuthPinStatusResponse) HasNewRegistration() bool`

HasNewRegistration returns a boolean if a field has been set.

### SetNewRegistrationNil

`func (o *OAuthPinStatusResponse) SetNewRegistrationNil(b bool)`

 SetNewRegistrationNil sets the value for NewRegistration to be an explicit nil

### UnsetNewRegistration
`func (o *OAuthPinStatusResponse) UnsetNewRegistration()`

UnsetNewRegistration ensures that no value is present for NewRegistration, not even an explicit nil
### GetPmsIdentifier

`func (o *OAuthPinStatusResponse) GetPmsIdentifier() string`

GetPmsIdentifier returns the PmsIdentifier field if non-nil, zero value otherwise.

### GetPmsIdentifierOk

`func (o *OAuthPinStatusResponse) GetPmsIdentifierOk() (*string, bool)`

GetPmsIdentifierOk returns a tuple with the PmsIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPmsIdentifier

`func (o *OAuthPinStatusResponse) SetPmsIdentifier(v string)`

SetPmsIdentifier sets PmsIdentifier field to given value.

### HasPmsIdentifier

`func (o *OAuthPinStatusResponse) HasPmsIdentifier() bool`

HasPmsIdentifier returns a boolean if a field has been set.

### SetPmsIdentifierNil

`func (o *OAuthPinStatusResponse) SetPmsIdentifierNil(b bool)`

 SetPmsIdentifierNil sets the value for PmsIdentifier to be an explicit nil

### UnsetPmsIdentifier
`func (o *OAuthPinStatusResponse) UnsetPmsIdentifier()`

UnsetPmsIdentifier ensures that no value is present for PmsIdentifier, not even an explicit nil
### GetPmsVersion

`func (o *OAuthPinStatusResponse) GetPmsVersion() string`

GetPmsVersion returns the PmsVersion field if non-nil, zero value otherwise.

### GetPmsVersionOk

`func (o *OAuthPinStatusResponse) GetPmsVersionOk() (*string, bool)`

GetPmsVersionOk returns a tuple with the PmsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPmsVersion

`func (o *OAuthPinStatusResponse) SetPmsVersion(v string)`

SetPmsVersion sets PmsVersion field to given value.

### HasPmsVersion

`func (o *OAuthPinStatusResponse) HasPmsVersion() bool`

HasPmsVersion returns a boolean if a field has been set.

### SetPmsVersionNil

`func (o *OAuthPinStatusResponse) SetPmsVersionNil(b bool)`

 SetPmsVersionNil sets the value for PmsVersion to be an explicit nil

### UnsetPmsVersion
`func (o *OAuthPinStatusResponse) UnsetPmsVersion()`

UnsetPmsVersion ensures that no value is present for PmsVersion, not even an explicit nil
### GetProduct

`func (o *OAuthPinStatusResponse) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *OAuthPinStatusResponse) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *OAuthPinStatusResponse) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *OAuthPinStatusResponse) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetQr

`func (o *OAuthPinStatusResponse) GetQr() string`

GetQr returns the Qr field if non-nil, zero value otherwise.

### GetQrOk

`func (o *OAuthPinStatusResponse) GetQrOk() (*string, bool)`

GetQrOk returns a tuple with the Qr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQr

`func (o *OAuthPinStatusResponse) SetQr(v string)`

SetQr sets Qr field to given value.

### HasQr

`func (o *OAuthPinStatusResponse) HasQr() bool`

HasQr returns a boolean if a field has been set.

### GetTrusted

`func (o *OAuthPinStatusResponse) GetTrusted() bool`

GetTrusted returns the Trusted field if non-nil, zero value otherwise.

### GetTrustedOk

`func (o *OAuthPinStatusResponse) GetTrustedOk() (*bool, bool)`

GetTrustedOk returns a tuple with the Trusted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrusted

`func (o *OAuthPinStatusResponse) SetTrusted(v bool)`

SetTrusted sets Trusted field to given value.

### HasTrusted

`func (o *OAuthPinStatusResponse) HasTrusted() bool`

HasTrusted returns a boolean if a field has been set.

### GetLocation

`func (o *OAuthPinStatusResponse) GetLocation() GeoIPResponse`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *OAuthPinStatusResponse) GetLocationOk() (*GeoIPResponse, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *OAuthPinStatusResponse) SetLocation(v GeoIPResponse)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *OAuthPinStatusResponse) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


