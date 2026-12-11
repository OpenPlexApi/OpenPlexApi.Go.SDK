# ViewStateSyncResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Consent** | Pointer to **bool** | Whether the account consents to syncing watch state and ratings. | [optional] 
**UpdatedAt** | Pointer to **time.Time** | When the consent setting was last updated. | [optional] 
**DeletionRequestedAt** | Pointer to **NullableTime** | When deletion of synced view state was requested, or null when no request is recorded. | [optional] 

## Methods

### NewViewStateSyncResponse

`func NewViewStateSyncResponse() *ViewStateSyncResponse`

NewViewStateSyncResponse instantiates a new ViewStateSyncResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewViewStateSyncResponseWithDefaults

`func NewViewStateSyncResponseWithDefaults() *ViewStateSyncResponse`

NewViewStateSyncResponseWithDefaults instantiates a new ViewStateSyncResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConsent

`func (o *ViewStateSyncResponse) GetConsent() bool`

GetConsent returns the Consent field if non-nil, zero value otherwise.

### GetConsentOk

`func (o *ViewStateSyncResponse) GetConsentOk() (*bool, bool)`

GetConsentOk returns a tuple with the Consent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsent

`func (o *ViewStateSyncResponse) SetConsent(v bool)`

SetConsent sets Consent field to given value.

### HasConsent

`func (o *ViewStateSyncResponse) HasConsent() bool`

HasConsent returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ViewStateSyncResponse) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ViewStateSyncResponse) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ViewStateSyncResponse) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ViewStateSyncResponse) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetDeletionRequestedAt

`func (o *ViewStateSyncResponse) GetDeletionRequestedAt() time.Time`

GetDeletionRequestedAt returns the DeletionRequestedAt field if non-nil, zero value otherwise.

### GetDeletionRequestedAtOk

`func (o *ViewStateSyncResponse) GetDeletionRequestedAtOk() (*time.Time, bool)`

GetDeletionRequestedAtOk returns a tuple with the DeletionRequestedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletionRequestedAt

`func (o *ViewStateSyncResponse) SetDeletionRequestedAt(v time.Time)`

SetDeletionRequestedAt sets DeletionRequestedAt field to given value.

### HasDeletionRequestedAt

`func (o *ViewStateSyncResponse) HasDeletionRequestedAt() bool`

HasDeletionRequestedAt returns a boolean if a field has been set.

### SetDeletionRequestedAtNil

`func (o *ViewStateSyncResponse) SetDeletionRequestedAtNil(b bool)`

 SetDeletionRequestedAtNil sets the value for DeletionRequestedAt to be an explicit nil

### UnsetDeletionRequestedAt
`func (o *ViewStateSyncResponse) UnsetDeletionRequestedAt()`

UnsetDeletionRequestedAt ensures that no value is present for DeletionRequestedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


