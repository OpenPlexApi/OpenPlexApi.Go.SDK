# LegacyShareSelection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LibrarySectionIds** | Pointer to **[]int32** | Identifiers of library sections selected for the share. | [optional] 
**InvitedEmail** | Pointer to **string** | Username or email identifying the account invited to Plex Home. | [optional] 
**InvitedId** | Pointer to [**SharingInvitedId**](SharingInvitedId.md) |  | [optional] 

## Methods

### NewLegacyShareSelection

`func NewLegacyShareSelection() *LegacyShareSelection`

NewLegacyShareSelection instantiates a new LegacyShareSelection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyShareSelectionWithDefaults

`func NewLegacyShareSelectionWithDefaults() *LegacyShareSelection`

NewLegacyShareSelectionWithDefaults instantiates a new LegacyShareSelection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLibrarySectionIds

`func (o *LegacyShareSelection) GetLibrarySectionIds() []int32`

GetLibrarySectionIds returns the LibrarySectionIds field if non-nil, zero value otherwise.

### GetLibrarySectionIdsOk

`func (o *LegacyShareSelection) GetLibrarySectionIdsOk() (*[]int32, bool)`

GetLibrarySectionIdsOk returns a tuple with the LibrarySectionIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionIds

`func (o *LegacyShareSelection) SetLibrarySectionIds(v []int32)`

SetLibrarySectionIds sets LibrarySectionIds field to given value.

### HasLibrarySectionIds

`func (o *LegacyShareSelection) HasLibrarySectionIds() bool`

HasLibrarySectionIds returns a boolean if a field has been set.

### GetInvitedEmail

`func (o *LegacyShareSelection) GetInvitedEmail() string`

GetInvitedEmail returns the InvitedEmail field if non-nil, zero value otherwise.

### GetInvitedEmailOk

`func (o *LegacyShareSelection) GetInvitedEmailOk() (*string, bool)`

GetInvitedEmailOk returns a tuple with the InvitedEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitedEmail

`func (o *LegacyShareSelection) SetInvitedEmail(v string)`

SetInvitedEmail sets InvitedEmail field to given value.

### HasInvitedEmail

`func (o *LegacyShareSelection) HasInvitedEmail() bool`

HasInvitedEmail returns a boolean if a field has been set.

### GetInvitedId

`func (o *LegacyShareSelection) GetInvitedId() SharingInvitedId`

GetInvitedId returns the InvitedId field if non-nil, zero value otherwise.

### GetInvitedIdOk

`func (o *LegacyShareSelection) GetInvitedIdOk() (*SharingInvitedId, bool)`

GetInvitedIdOk returns a tuple with the InvitedId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitedId

`func (o *LegacyShareSelection) SetInvitedId(v SharingInvitedId)`

SetInvitedId sets InvitedId field to given value.

### HasInvitedId

`func (o *LegacyShareSelection) HasInvitedId() bool`

HasInvitedId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


