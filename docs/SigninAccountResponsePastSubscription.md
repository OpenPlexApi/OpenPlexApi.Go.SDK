# SigninAccountResponsePastSubscription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Billing** | [**SigninAccountResponsePastSubscriptionBilling**](SigninAccountResponsePastSubscriptionBilling.md) |  | 
**Canceled** | **bool** |  | [default to false]
**CanConvert** | **bool** |  | [default to false]
**CanDowngrade** | **bool** |  | [default to false]
**CanReactivate** | **bool** |  | [default to false]
**CanUpgrade** | **bool** |  | [default to false]
**EndsAt** | **NullableInt64** | Subscription end time in Unix seconds, or null. | 
**GracePeriod** | **bool** |  | [default to false]
**Id** | **NullableString** |  | 
**Mode** | **NullableString** |  | 
**OnHold** | **bool** |  | [default to false]
**RenewsAt** | **NullableInt64** | Subscription renewal time in Unix seconds, or null. | 
**State** | [**SigninAccountResponsePastSubscriptionState**](SigninAccountResponsePastSubscriptionState.md) |  | 
**Transfer** | **NullableString** |  | 

## Methods

### NewSigninAccountResponsePastSubscription

`func NewSigninAccountResponsePastSubscription(type_ string, billing SigninAccountResponsePastSubscriptionBilling, canceled bool, canConvert bool, canDowngrade bool, canReactivate bool, canUpgrade bool, endsAt NullableInt64, gracePeriod bool, id NullableString, mode NullableString, onHold bool, renewsAt NullableInt64, state SigninAccountResponsePastSubscriptionState, transfer NullableString, ) *SigninAccountResponsePastSubscription`

NewSigninAccountResponsePastSubscription instantiates a new SigninAccountResponsePastSubscription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSigninAccountResponsePastSubscriptionWithDefaults

`func NewSigninAccountResponsePastSubscriptionWithDefaults() *SigninAccountResponsePastSubscription`

NewSigninAccountResponsePastSubscriptionWithDefaults instantiates a new SigninAccountResponsePastSubscription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *SigninAccountResponsePastSubscription) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SigninAccountResponsePastSubscription) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SigninAccountResponsePastSubscription) SetType(v string)`

SetType sets Type field to given value.


### GetBilling

`func (o *SigninAccountResponsePastSubscription) GetBilling() SigninAccountResponsePastSubscriptionBilling`

GetBilling returns the Billing field if non-nil, zero value otherwise.

### GetBillingOk

`func (o *SigninAccountResponsePastSubscription) GetBillingOk() (*SigninAccountResponsePastSubscriptionBilling, bool)`

GetBillingOk returns a tuple with the Billing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilling

`func (o *SigninAccountResponsePastSubscription) SetBilling(v SigninAccountResponsePastSubscriptionBilling)`

SetBilling sets Billing field to given value.


### GetCanceled

`func (o *SigninAccountResponsePastSubscription) GetCanceled() bool`

GetCanceled returns the Canceled field if non-nil, zero value otherwise.

### GetCanceledOk

`func (o *SigninAccountResponsePastSubscription) GetCanceledOk() (*bool, bool)`

GetCanceledOk returns a tuple with the Canceled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanceled

`func (o *SigninAccountResponsePastSubscription) SetCanceled(v bool)`

SetCanceled sets Canceled field to given value.


### GetCanConvert

`func (o *SigninAccountResponsePastSubscription) GetCanConvert() bool`

GetCanConvert returns the CanConvert field if non-nil, zero value otherwise.

### GetCanConvertOk

`func (o *SigninAccountResponsePastSubscription) GetCanConvertOk() (*bool, bool)`

GetCanConvertOk returns a tuple with the CanConvert field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanConvert

`func (o *SigninAccountResponsePastSubscription) SetCanConvert(v bool)`

SetCanConvert sets CanConvert field to given value.


### GetCanDowngrade

`func (o *SigninAccountResponsePastSubscription) GetCanDowngrade() bool`

GetCanDowngrade returns the CanDowngrade field if non-nil, zero value otherwise.

### GetCanDowngradeOk

`func (o *SigninAccountResponsePastSubscription) GetCanDowngradeOk() (*bool, bool)`

GetCanDowngradeOk returns a tuple with the CanDowngrade field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanDowngrade

`func (o *SigninAccountResponsePastSubscription) SetCanDowngrade(v bool)`

SetCanDowngrade sets CanDowngrade field to given value.


### GetCanReactivate

`func (o *SigninAccountResponsePastSubscription) GetCanReactivate() bool`

GetCanReactivate returns the CanReactivate field if non-nil, zero value otherwise.

### GetCanReactivateOk

`func (o *SigninAccountResponsePastSubscription) GetCanReactivateOk() (*bool, bool)`

GetCanReactivateOk returns a tuple with the CanReactivate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanReactivate

`func (o *SigninAccountResponsePastSubscription) SetCanReactivate(v bool)`

SetCanReactivate sets CanReactivate field to given value.


### GetCanUpgrade

`func (o *SigninAccountResponsePastSubscription) GetCanUpgrade() bool`

GetCanUpgrade returns the CanUpgrade field if non-nil, zero value otherwise.

### GetCanUpgradeOk

`func (o *SigninAccountResponsePastSubscription) GetCanUpgradeOk() (*bool, bool)`

GetCanUpgradeOk returns a tuple with the CanUpgrade field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanUpgrade

`func (o *SigninAccountResponsePastSubscription) SetCanUpgrade(v bool)`

SetCanUpgrade sets CanUpgrade field to given value.


### GetEndsAt

`func (o *SigninAccountResponsePastSubscription) GetEndsAt() int64`

GetEndsAt returns the EndsAt field if non-nil, zero value otherwise.

### GetEndsAtOk

`func (o *SigninAccountResponsePastSubscription) GetEndsAtOk() (*int64, bool)`

GetEndsAtOk returns a tuple with the EndsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndsAt

`func (o *SigninAccountResponsePastSubscription) SetEndsAt(v int64)`

SetEndsAt sets EndsAt field to given value.


### SetEndsAtNil

`func (o *SigninAccountResponsePastSubscription) SetEndsAtNil(b bool)`

 SetEndsAtNil sets the value for EndsAt to be an explicit nil

### UnsetEndsAt
`func (o *SigninAccountResponsePastSubscription) UnsetEndsAt()`

UnsetEndsAt ensures that no value is present for EndsAt, not even an explicit nil
### GetGracePeriod

`func (o *SigninAccountResponsePastSubscription) GetGracePeriod() bool`

GetGracePeriod returns the GracePeriod field if non-nil, zero value otherwise.

### GetGracePeriodOk

`func (o *SigninAccountResponsePastSubscription) GetGracePeriodOk() (*bool, bool)`

GetGracePeriodOk returns a tuple with the GracePeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGracePeriod

`func (o *SigninAccountResponsePastSubscription) SetGracePeriod(v bool)`

SetGracePeriod sets GracePeriod field to given value.


### GetId

`func (o *SigninAccountResponsePastSubscription) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SigninAccountResponsePastSubscription) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SigninAccountResponsePastSubscription) SetId(v string)`

SetId sets Id field to given value.


### SetIdNil

`func (o *SigninAccountResponsePastSubscription) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *SigninAccountResponsePastSubscription) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetMode

`func (o *SigninAccountResponsePastSubscription) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *SigninAccountResponsePastSubscription) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *SigninAccountResponsePastSubscription) SetMode(v string)`

SetMode sets Mode field to given value.


### SetModeNil

`func (o *SigninAccountResponsePastSubscription) SetModeNil(b bool)`

 SetModeNil sets the value for Mode to be an explicit nil

### UnsetMode
`func (o *SigninAccountResponsePastSubscription) UnsetMode()`

UnsetMode ensures that no value is present for Mode, not even an explicit nil
### GetOnHold

`func (o *SigninAccountResponsePastSubscription) GetOnHold() bool`

GetOnHold returns the OnHold field if non-nil, zero value otherwise.

### GetOnHoldOk

`func (o *SigninAccountResponsePastSubscription) GetOnHoldOk() (*bool, bool)`

GetOnHoldOk returns a tuple with the OnHold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnHold

`func (o *SigninAccountResponsePastSubscription) SetOnHold(v bool)`

SetOnHold sets OnHold field to given value.


### GetRenewsAt

`func (o *SigninAccountResponsePastSubscription) GetRenewsAt() int64`

GetRenewsAt returns the RenewsAt field if non-nil, zero value otherwise.

### GetRenewsAtOk

`func (o *SigninAccountResponsePastSubscription) GetRenewsAtOk() (*int64, bool)`

GetRenewsAtOk returns a tuple with the RenewsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewsAt

`func (o *SigninAccountResponsePastSubscription) SetRenewsAt(v int64)`

SetRenewsAt sets RenewsAt field to given value.


### SetRenewsAtNil

`func (o *SigninAccountResponsePastSubscription) SetRenewsAtNil(b bool)`

 SetRenewsAtNil sets the value for RenewsAt to be an explicit nil

### UnsetRenewsAt
`func (o *SigninAccountResponsePastSubscription) UnsetRenewsAt()`

UnsetRenewsAt ensures that no value is present for RenewsAt, not even an explicit nil
### GetState

`func (o *SigninAccountResponsePastSubscription) GetState() SigninAccountResponsePastSubscriptionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *SigninAccountResponsePastSubscription) GetStateOk() (*SigninAccountResponsePastSubscriptionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *SigninAccountResponsePastSubscription) SetState(v SigninAccountResponsePastSubscriptionState)`

SetState sets State field to given value.


### GetTransfer

`func (o *SigninAccountResponsePastSubscription) GetTransfer() string`

GetTransfer returns the Transfer field if non-nil, zero value otherwise.

### GetTransferOk

`func (o *SigninAccountResponsePastSubscription) GetTransferOk() (*string, bool)`

GetTransferOk returns a tuple with the Transfer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransfer

`func (o *SigninAccountResponsePastSubscription) SetTransfer(v string)`

SetTransfer sets Transfer field to given value.


### SetTransferNil

`func (o *SigninAccountResponsePastSubscription) SetTransferNil(b bool)`

 SetTransferNil sets the value for Transfer to be an explicit nil

### UnsetTransfer
`func (o *SigninAccountResponsePastSubscription) UnsetTransfer()`

UnsetTransfer ensures that no value is present for Transfer, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


