# AuthNonceResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Nonce** | Pointer to **string** | A random nonce string for authentication | [optional] 

## Methods

### NewAuthNonceResponse

`func NewAuthNonceResponse() *AuthNonceResponse`

NewAuthNonceResponse instantiates a new AuthNonceResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthNonceResponseWithDefaults

`func NewAuthNonceResponseWithDefaults() *AuthNonceResponse`

NewAuthNonceResponseWithDefaults instantiates a new AuthNonceResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNonce

`func (o *AuthNonceResponse) GetNonce() string`

GetNonce returns the Nonce field if non-nil, zero value otherwise.

### GetNonceOk

`func (o *AuthNonceResponse) GetNonceOk() (*string, bool)`

GetNonceOk returns a tuple with the Nonce field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonce

`func (o *AuthNonceResponse) SetNonce(v string)`

SetNonce sets Nonce field to given value.

### HasNonce

`func (o *AuthNonceResponse) HasNonce() bool`

HasNonce returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


