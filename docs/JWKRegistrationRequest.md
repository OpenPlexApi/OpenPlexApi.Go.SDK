# JWKRegistrationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jwk** | Pointer to [**Jwk**](Jwk.md) |  | [optional] 
**Strong** | Pointer to **bool** | Request strong authentication | [optional] [default to false]

## Methods

### NewJWKRegistrationRequest

`func NewJWKRegistrationRequest() *JWKRegistrationRequest`

NewJWKRegistrationRequest instantiates a new JWKRegistrationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJWKRegistrationRequestWithDefaults

`func NewJWKRegistrationRequestWithDefaults() *JWKRegistrationRequest`

NewJWKRegistrationRequestWithDefaults instantiates a new JWKRegistrationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJwk

`func (o *JWKRegistrationRequest) GetJwk() Jwk`

GetJwk returns the Jwk field if non-nil, zero value otherwise.

### GetJwkOk

`func (o *JWKRegistrationRequest) GetJwkOk() (*Jwk, bool)`

GetJwkOk returns a tuple with the Jwk field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJwk

`func (o *JWKRegistrationRequest) SetJwk(v Jwk)`

SetJwk sets Jwk field to given value.

### HasJwk

`func (o *JWKRegistrationRequest) HasJwk() bool`

HasJwk returns a boolean if a field has been set.

### GetStrong

`func (o *JWKRegistrationRequest) GetStrong() bool`

GetStrong returns the Strong field if non-nil, zero value otherwise.

### GetStrongOk

`func (o *JWKRegistrationRequest) GetStrongOk() (*bool, bool)`

GetStrongOk returns a tuple with the Strong field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrong

`func (o *JWKRegistrationRequest) SetStrong(v bool)`

SetStrong sets Strong field to given value.

### HasStrong

`func (o *JWKRegistrationRequest) HasStrong() bool`

HasStrong returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


