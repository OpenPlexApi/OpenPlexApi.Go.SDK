# UserPlexAccountSubscriptionListItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to **bool** | If the account&#39;s Plex Pass subscription is active | [optional] 
**Features** | Pointer to **[]string** | List of features allowed on your Plex Pass subscription | [optional] 
**PaymentService** | Pointer to **NullableString** | Payment service used for your Plex Pass subscription | [optional] 
**Plan** | Pointer to **NullableString** | Name of Plex Pass subscription plan | [optional] 
**Status** | Pointer to [**AccountListSubscriptionStatus**](AccountListSubscriptionStatus.md) |  | [optional] 
**SubscribedAt** | Pointer to **NullableString** | Date the account subscribed to Plex Pass | [optional] 

## Methods

### NewUserPlexAccountSubscriptionListItem

`func NewUserPlexAccountSubscriptionListItem() *UserPlexAccountSubscriptionListItem`

NewUserPlexAccountSubscriptionListItem instantiates a new UserPlexAccountSubscriptionListItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserPlexAccountSubscriptionListItemWithDefaults

`func NewUserPlexAccountSubscriptionListItemWithDefaults() *UserPlexAccountSubscriptionListItem`

NewUserPlexAccountSubscriptionListItemWithDefaults instantiates a new UserPlexAccountSubscriptionListItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *UserPlexAccountSubscriptionListItem) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *UserPlexAccountSubscriptionListItem) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *UserPlexAccountSubscriptionListItem) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *UserPlexAccountSubscriptionListItem) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetFeatures

`func (o *UserPlexAccountSubscriptionListItem) GetFeatures() []string`

GetFeatures returns the Features field if non-nil, zero value otherwise.

### GetFeaturesOk

`func (o *UserPlexAccountSubscriptionListItem) GetFeaturesOk() (*[]string, bool)`

GetFeaturesOk returns a tuple with the Features field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatures

`func (o *UserPlexAccountSubscriptionListItem) SetFeatures(v []string)`

SetFeatures sets Features field to given value.

### HasFeatures

`func (o *UserPlexAccountSubscriptionListItem) HasFeatures() bool`

HasFeatures returns a boolean if a field has been set.

### GetPaymentService

`func (o *UserPlexAccountSubscriptionListItem) GetPaymentService() string`

GetPaymentService returns the PaymentService field if non-nil, zero value otherwise.

### GetPaymentServiceOk

`func (o *UserPlexAccountSubscriptionListItem) GetPaymentServiceOk() (*string, bool)`

GetPaymentServiceOk returns a tuple with the PaymentService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentService

`func (o *UserPlexAccountSubscriptionListItem) SetPaymentService(v string)`

SetPaymentService sets PaymentService field to given value.

### HasPaymentService

`func (o *UserPlexAccountSubscriptionListItem) HasPaymentService() bool`

HasPaymentService returns a boolean if a field has been set.

### SetPaymentServiceNil

`func (o *UserPlexAccountSubscriptionListItem) SetPaymentServiceNil(b bool)`

 SetPaymentServiceNil sets the value for PaymentService to be an explicit nil

### UnsetPaymentService
`func (o *UserPlexAccountSubscriptionListItem) UnsetPaymentService()`

UnsetPaymentService ensures that no value is present for PaymentService, not even an explicit nil
### GetPlan

`func (o *UserPlexAccountSubscriptionListItem) GetPlan() string`

GetPlan returns the Plan field if non-nil, zero value otherwise.

### GetPlanOk

`func (o *UserPlexAccountSubscriptionListItem) GetPlanOk() (*string, bool)`

GetPlanOk returns a tuple with the Plan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlan

`func (o *UserPlexAccountSubscriptionListItem) SetPlan(v string)`

SetPlan sets Plan field to given value.

### HasPlan

`func (o *UserPlexAccountSubscriptionListItem) HasPlan() bool`

HasPlan returns a boolean if a field has been set.

### SetPlanNil

`func (o *UserPlexAccountSubscriptionListItem) SetPlanNil(b bool)`

 SetPlanNil sets the value for Plan to be an explicit nil

### UnsetPlan
`func (o *UserPlexAccountSubscriptionListItem) UnsetPlan()`

UnsetPlan ensures that no value is present for Plan, not even an explicit nil
### GetStatus

`func (o *UserPlexAccountSubscriptionListItem) GetStatus() AccountListSubscriptionStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UserPlexAccountSubscriptionListItem) GetStatusOk() (*AccountListSubscriptionStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UserPlexAccountSubscriptionListItem) SetStatus(v AccountListSubscriptionStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *UserPlexAccountSubscriptionListItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSubscribedAt

`func (o *UserPlexAccountSubscriptionListItem) GetSubscribedAt() string`

GetSubscribedAt returns the SubscribedAt field if non-nil, zero value otherwise.

### GetSubscribedAtOk

`func (o *UserPlexAccountSubscriptionListItem) GetSubscribedAtOk() (*string, bool)`

GetSubscribedAtOk returns a tuple with the SubscribedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscribedAt

`func (o *UserPlexAccountSubscriptionListItem) SetSubscribedAt(v string)`

SetSubscribedAt sets SubscribedAt field to given value.

### HasSubscribedAt

`func (o *UserPlexAccountSubscriptionListItem) HasSubscribedAt() bool`

HasSubscribedAt returns a boolean if a field has been set.

### SetSubscribedAtNil

`func (o *UserPlexAccountSubscriptionListItem) SetSubscribedAtNil(b bool)`

 SetSubscribedAtNil sets the value for SubscribedAt to be an explicit nil

### UnsetSubscribedAt
`func (o *UserPlexAccountSubscriptionListItem) UnsetSubscribedAt()`

UnsetSubscribedAt ensures that no value is present for SubscribedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


