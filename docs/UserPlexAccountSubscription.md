# UserPlexAccountSubscription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to **bool** | If the account&#39;s Plex Pass subscription is active | [optional] 
**Features** | Pointer to **[]string** | List of features allowed on your Plex Pass subscription | [optional] 
**PaymentService** | Pointer to **NullableString** | Payment service used for your Plex Pass subscription | [optional] 
**Plan** | Pointer to **NullableString** | Name of Plex Pass subscription plan | [optional] 
**Status** | Pointer to [**UserPlexAccountSubscriptionStatus**](UserPlexAccountSubscriptionStatus.md) |  | [optional] 
**SubscribedAt** | Pointer to **NullableString** | Date the account subscribed to Plex Pass | [optional] 

## Methods

### NewUserPlexAccountSubscription

`func NewUserPlexAccountSubscription() *UserPlexAccountSubscription`

NewUserPlexAccountSubscription instantiates a new UserPlexAccountSubscription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserPlexAccountSubscriptionWithDefaults

`func NewUserPlexAccountSubscriptionWithDefaults() *UserPlexAccountSubscription`

NewUserPlexAccountSubscriptionWithDefaults instantiates a new UserPlexAccountSubscription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *UserPlexAccountSubscription) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *UserPlexAccountSubscription) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *UserPlexAccountSubscription) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *UserPlexAccountSubscription) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetFeatures

`func (o *UserPlexAccountSubscription) GetFeatures() []string`

GetFeatures returns the Features field if non-nil, zero value otherwise.

### GetFeaturesOk

`func (o *UserPlexAccountSubscription) GetFeaturesOk() (*[]string, bool)`

GetFeaturesOk returns a tuple with the Features field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatures

`func (o *UserPlexAccountSubscription) SetFeatures(v []string)`

SetFeatures sets Features field to given value.

### HasFeatures

`func (o *UserPlexAccountSubscription) HasFeatures() bool`

HasFeatures returns a boolean if a field has been set.

### GetPaymentService

`func (o *UserPlexAccountSubscription) GetPaymentService() string`

GetPaymentService returns the PaymentService field if non-nil, zero value otherwise.

### GetPaymentServiceOk

`func (o *UserPlexAccountSubscription) GetPaymentServiceOk() (*string, bool)`

GetPaymentServiceOk returns a tuple with the PaymentService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentService

`func (o *UserPlexAccountSubscription) SetPaymentService(v string)`

SetPaymentService sets PaymentService field to given value.

### HasPaymentService

`func (o *UserPlexAccountSubscription) HasPaymentService() bool`

HasPaymentService returns a boolean if a field has been set.

### SetPaymentServiceNil

`func (o *UserPlexAccountSubscription) SetPaymentServiceNil(b bool)`

 SetPaymentServiceNil sets the value for PaymentService to be an explicit nil

### UnsetPaymentService
`func (o *UserPlexAccountSubscription) UnsetPaymentService()`

UnsetPaymentService ensures that no value is present for PaymentService, not even an explicit nil
### GetPlan

`func (o *UserPlexAccountSubscription) GetPlan() string`

GetPlan returns the Plan field if non-nil, zero value otherwise.

### GetPlanOk

`func (o *UserPlexAccountSubscription) GetPlanOk() (*string, bool)`

GetPlanOk returns a tuple with the Plan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlan

`func (o *UserPlexAccountSubscription) SetPlan(v string)`

SetPlan sets Plan field to given value.

### HasPlan

`func (o *UserPlexAccountSubscription) HasPlan() bool`

HasPlan returns a boolean if a field has been set.

### SetPlanNil

`func (o *UserPlexAccountSubscription) SetPlanNil(b bool)`

 SetPlanNil sets the value for Plan to be an explicit nil

### UnsetPlan
`func (o *UserPlexAccountSubscription) UnsetPlan()`

UnsetPlan ensures that no value is present for Plan, not even an explicit nil
### GetStatus

`func (o *UserPlexAccountSubscription) GetStatus() UserPlexAccountSubscriptionStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UserPlexAccountSubscription) GetStatusOk() (*UserPlexAccountSubscriptionStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UserPlexAccountSubscription) SetStatus(v UserPlexAccountSubscriptionStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *UserPlexAccountSubscription) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSubscribedAt

`func (o *UserPlexAccountSubscription) GetSubscribedAt() string`

GetSubscribedAt returns the SubscribedAt field if non-nil, zero value otherwise.

### GetSubscribedAtOk

`func (o *UserPlexAccountSubscription) GetSubscribedAtOk() (*string, bool)`

GetSubscribedAtOk returns a tuple with the SubscribedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscribedAt

`func (o *UserPlexAccountSubscription) SetSubscribedAt(v string)`

SetSubscribedAt sets SubscribedAt field to given value.

### HasSubscribedAt

`func (o *UserPlexAccountSubscription) HasSubscribedAt() bool`

HasSubscribedAt returns a boolean if a field has been set.

### SetSubscribedAtNil

`func (o *UserPlexAccountSubscription) SetSubscribedAtNil(b bool)`

 SetSubscribedAtNil sets the value for SubscribedAt to be an explicit nil

### UnsetSubscribedAt
`func (o *UserPlexAccountSubscription) UnsetSubscribedAt()`

UnsetSubscribedAt ensures that no value is present for SubscribedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


