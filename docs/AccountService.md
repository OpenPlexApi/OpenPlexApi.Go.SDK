# AccountService

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Endpoint** | **string** |  | 
**Identifier** | **string** |  | 
**Secret** | **NullableString** |  | 
**Status** | [**UserPlexAccountServicesStatus**](UserPlexAccountServicesStatus.md) |  | 
**Token** | **NullableString** |  | 

## Methods

### NewAccountService

`func NewAccountService(endpoint string, identifier string, secret NullableString, status UserPlexAccountServicesStatus, token NullableString, ) *AccountService`

NewAccountService instantiates a new AccountService object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountServiceWithDefaults

`func NewAccountServiceWithDefaults() *AccountService`

NewAccountServiceWithDefaults instantiates a new AccountService object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndpoint

`func (o *AccountService) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *AccountService) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *AccountService) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetIdentifier

`func (o *AccountService) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *AccountService) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *AccountService) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.


### GetSecret

`func (o *AccountService) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *AccountService) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *AccountService) SetSecret(v string)`

SetSecret sets Secret field to given value.


### SetSecretNil

`func (o *AccountService) SetSecretNil(b bool)`

 SetSecretNil sets the value for Secret to be an explicit nil

### UnsetSecret
`func (o *AccountService) UnsetSecret()`

UnsetSecret ensures that no value is present for Secret, not even an explicit nil
### GetStatus

`func (o *AccountService) GetStatus() UserPlexAccountServicesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AccountService) GetStatusOk() (*UserPlexAccountServicesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AccountService) SetStatus(v UserPlexAccountServicesStatus)`

SetStatus sets Status field to given value.


### GetToken

`func (o *AccountService) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *AccountService) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *AccountService) SetToken(v string)`

SetToken sets Token field to given value.


### SetTokenNil

`func (o *AccountService) SetTokenNil(b bool)`

 SetTokenNil sets the value for Token to be an explicit nil

### UnsetToken
`func (o *AccountService) UnsetToken()`

UnsetToken ensures that no value is present for Token, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


