# TokenExchangeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientIdentifier** | Pointer to **string** |  | [optional] 
**Jwt** | Pointer to **string** | JWT token for device authentication | [optional] 
**Scope** | Pointer to **string** | Requested scope for the token | [optional] 

## Methods

### NewTokenExchangeRequest

`func NewTokenExchangeRequest() *TokenExchangeRequest`

NewTokenExchangeRequest instantiates a new TokenExchangeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTokenExchangeRequestWithDefaults

`func NewTokenExchangeRequestWithDefaults() *TokenExchangeRequest`

NewTokenExchangeRequestWithDefaults instantiates a new TokenExchangeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientIdentifier

`func (o *TokenExchangeRequest) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *TokenExchangeRequest) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *TokenExchangeRequest) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.

### HasClientIdentifier

`func (o *TokenExchangeRequest) HasClientIdentifier() bool`

HasClientIdentifier returns a boolean if a field has been set.

### GetJwt

`func (o *TokenExchangeRequest) GetJwt() string`

GetJwt returns the Jwt field if non-nil, zero value otherwise.

### GetJwtOk

`func (o *TokenExchangeRequest) GetJwtOk() (*string, bool)`

GetJwtOk returns a tuple with the Jwt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJwt

`func (o *TokenExchangeRequest) SetJwt(v string)`

SetJwt sets Jwt field to given value.

### HasJwt

`func (o *TokenExchangeRequest) HasJwt() bool`

HasJwt returns a boolean if a field has been set.

### GetScope

`func (o *TokenExchangeRequest) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *TokenExchangeRequest) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *TokenExchangeRequest) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *TokenExchangeRequest) HasScope() bool`

HasScope returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


