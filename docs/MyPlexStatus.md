# MyPlexStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | Pointer to **string** | Account name reported by the server&#39;s MyPlex status. | [optional] 
**SignInState** | Pointer to **string** | Server sign-in state reported by PMS. The documented signed-in value is ok; other states are not excluded. | [optional] 
**MappingState** | Pointer to **string** | Remote-access mapping state. A mapped value alone does not confirm external reachability. | [optional] 
**MappingError** | Pointer to **string** | Mapping error text; empty when no mapping error is reported. | [optional] 
**ReachabilityPending** | Pointer to **bool** | Whether Plex is still checking reachability after the mapping was established. Added in PMS API 1.2.4; mapped with no error is not confirmed reachable until this is false. | [optional] 
**PublicAddress** | Pointer to **string** | Public address of the server&#39;s remote-access mapping. | [optional] 
**PublicPort** | Pointer to **int32** | Public port of the server&#39;s remote-access mapping. | [optional] 
**PrivateAddress** | Pointer to **string** | Private address used by the server&#39;s remote-access mapping. | [optional] 
**PrivatePort** | Pointer to **int32** | Private port of the server&#39;s remote-access mapping. | [optional] 
**SubscriptionActive** | Pointer to **bool** | Whether PMS reports an active subscription for its linked account. | [optional] 
**SubscriptionState** | Pointer to **string** | Subscription status reported by PMS for its linked account. | [optional] 
**SubscriptionFeatures** | Pointer to **string** | Subscription feature string reported by PMS; not a JSON array. | [optional] 
**Error** | Pointer to [**[]MyPlexError**](MyPlexError.md) |  | [optional] 

## Methods

### NewMyPlexStatus

`func NewMyPlexStatus() *MyPlexStatus`

NewMyPlexStatus instantiates a new MyPlexStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMyPlexStatusWithDefaults

`func NewMyPlexStatusWithDefaults() *MyPlexStatus`

NewMyPlexStatusWithDefaults instantiates a new MyPlexStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *MyPlexStatus) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *MyPlexStatus) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *MyPlexStatus) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *MyPlexStatus) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetSignInState

`func (o *MyPlexStatus) GetSignInState() string`

GetSignInState returns the SignInState field if non-nil, zero value otherwise.

### GetSignInStateOk

`func (o *MyPlexStatus) GetSignInStateOk() (*string, bool)`

GetSignInStateOk returns a tuple with the SignInState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignInState

`func (o *MyPlexStatus) SetSignInState(v string)`

SetSignInState sets SignInState field to given value.

### HasSignInState

`func (o *MyPlexStatus) HasSignInState() bool`

HasSignInState returns a boolean if a field has been set.

### GetMappingState

`func (o *MyPlexStatus) GetMappingState() string`

GetMappingState returns the MappingState field if non-nil, zero value otherwise.

### GetMappingStateOk

`func (o *MyPlexStatus) GetMappingStateOk() (*string, bool)`

GetMappingStateOk returns a tuple with the MappingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappingState

`func (o *MyPlexStatus) SetMappingState(v string)`

SetMappingState sets MappingState field to given value.

### HasMappingState

`func (o *MyPlexStatus) HasMappingState() bool`

HasMappingState returns a boolean if a field has been set.

### GetMappingError

`func (o *MyPlexStatus) GetMappingError() string`

GetMappingError returns the MappingError field if non-nil, zero value otherwise.

### GetMappingErrorOk

`func (o *MyPlexStatus) GetMappingErrorOk() (*string, bool)`

GetMappingErrorOk returns a tuple with the MappingError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappingError

`func (o *MyPlexStatus) SetMappingError(v string)`

SetMappingError sets MappingError field to given value.

### HasMappingError

`func (o *MyPlexStatus) HasMappingError() bool`

HasMappingError returns a boolean if a field has been set.

### GetReachabilityPending

`func (o *MyPlexStatus) GetReachabilityPending() bool`

GetReachabilityPending returns the ReachabilityPending field if non-nil, zero value otherwise.

### GetReachabilityPendingOk

`func (o *MyPlexStatus) GetReachabilityPendingOk() (*bool, bool)`

GetReachabilityPendingOk returns a tuple with the ReachabilityPending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReachabilityPending

`func (o *MyPlexStatus) SetReachabilityPending(v bool)`

SetReachabilityPending sets ReachabilityPending field to given value.

### HasReachabilityPending

`func (o *MyPlexStatus) HasReachabilityPending() bool`

HasReachabilityPending returns a boolean if a field has been set.

### GetPublicAddress

`func (o *MyPlexStatus) GetPublicAddress() string`

GetPublicAddress returns the PublicAddress field if non-nil, zero value otherwise.

### GetPublicAddressOk

`func (o *MyPlexStatus) GetPublicAddressOk() (*string, bool)`

GetPublicAddressOk returns a tuple with the PublicAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicAddress

`func (o *MyPlexStatus) SetPublicAddress(v string)`

SetPublicAddress sets PublicAddress field to given value.

### HasPublicAddress

`func (o *MyPlexStatus) HasPublicAddress() bool`

HasPublicAddress returns a boolean if a field has been set.

### GetPublicPort

`func (o *MyPlexStatus) GetPublicPort() int32`

GetPublicPort returns the PublicPort field if non-nil, zero value otherwise.

### GetPublicPortOk

`func (o *MyPlexStatus) GetPublicPortOk() (*int32, bool)`

GetPublicPortOk returns a tuple with the PublicPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicPort

`func (o *MyPlexStatus) SetPublicPort(v int32)`

SetPublicPort sets PublicPort field to given value.

### HasPublicPort

`func (o *MyPlexStatus) HasPublicPort() bool`

HasPublicPort returns a boolean if a field has been set.

### GetPrivateAddress

`func (o *MyPlexStatus) GetPrivateAddress() string`

GetPrivateAddress returns the PrivateAddress field if non-nil, zero value otherwise.

### GetPrivateAddressOk

`func (o *MyPlexStatus) GetPrivateAddressOk() (*string, bool)`

GetPrivateAddressOk returns a tuple with the PrivateAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateAddress

`func (o *MyPlexStatus) SetPrivateAddress(v string)`

SetPrivateAddress sets PrivateAddress field to given value.

### HasPrivateAddress

`func (o *MyPlexStatus) HasPrivateAddress() bool`

HasPrivateAddress returns a boolean if a field has been set.

### GetPrivatePort

`func (o *MyPlexStatus) GetPrivatePort() int32`

GetPrivatePort returns the PrivatePort field if non-nil, zero value otherwise.

### GetPrivatePortOk

`func (o *MyPlexStatus) GetPrivatePortOk() (*int32, bool)`

GetPrivatePortOk returns a tuple with the PrivatePort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivatePort

`func (o *MyPlexStatus) SetPrivatePort(v int32)`

SetPrivatePort sets PrivatePort field to given value.

### HasPrivatePort

`func (o *MyPlexStatus) HasPrivatePort() bool`

HasPrivatePort returns a boolean if a field has been set.

### GetSubscriptionActive

`func (o *MyPlexStatus) GetSubscriptionActive() bool`

GetSubscriptionActive returns the SubscriptionActive field if non-nil, zero value otherwise.

### GetSubscriptionActiveOk

`func (o *MyPlexStatus) GetSubscriptionActiveOk() (*bool, bool)`

GetSubscriptionActiveOk returns a tuple with the SubscriptionActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionActive

`func (o *MyPlexStatus) SetSubscriptionActive(v bool)`

SetSubscriptionActive sets SubscriptionActive field to given value.

### HasSubscriptionActive

`func (o *MyPlexStatus) HasSubscriptionActive() bool`

HasSubscriptionActive returns a boolean if a field has been set.

### GetSubscriptionState

`func (o *MyPlexStatus) GetSubscriptionState() string`

GetSubscriptionState returns the SubscriptionState field if non-nil, zero value otherwise.

### GetSubscriptionStateOk

`func (o *MyPlexStatus) GetSubscriptionStateOk() (*string, bool)`

GetSubscriptionStateOk returns a tuple with the SubscriptionState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionState

`func (o *MyPlexStatus) SetSubscriptionState(v string)`

SetSubscriptionState sets SubscriptionState field to given value.

### HasSubscriptionState

`func (o *MyPlexStatus) HasSubscriptionState() bool`

HasSubscriptionState returns a boolean if a field has been set.

### GetSubscriptionFeatures

`func (o *MyPlexStatus) GetSubscriptionFeatures() string`

GetSubscriptionFeatures returns the SubscriptionFeatures field if non-nil, zero value otherwise.

### GetSubscriptionFeaturesOk

`func (o *MyPlexStatus) GetSubscriptionFeaturesOk() (*string, bool)`

GetSubscriptionFeaturesOk returns a tuple with the SubscriptionFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionFeatures

`func (o *MyPlexStatus) SetSubscriptionFeatures(v string)`

SetSubscriptionFeatures sets SubscriptionFeatures field to given value.

### HasSubscriptionFeatures

`func (o *MyPlexStatus) HasSubscriptionFeatures() bool`

HasSubscriptionFeatures returns a boolean if a field has been set.

### GetError

`func (o *MyPlexStatus) GetError() []MyPlexError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *MyPlexStatus) GetErrorOk() (*[]MyPlexError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *MyPlexStatus) SetError(v []MyPlexError)`

SetError sets Error field to given value.

### HasError

`func (o *MyPlexStatus) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


