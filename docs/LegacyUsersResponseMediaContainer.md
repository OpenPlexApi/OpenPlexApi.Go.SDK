# LegacyUsersResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FriendlyName** | **string** | The friendly name of the Plex instance. | 
**Identifier** | **string** |  | 
**MachineIdentifier** | **string** | Unique Machine identifier of the Plex server. | 
**Size** | **int32** | Number of users in the current response. | 
**TotalSize** | **int32** | Total number of users. | 
**User** | [**[]LegacyUsersResponseUser**](LegacyUsersResponseUser.md) | List of users with access to the Plex server. | 

## Methods

### NewLegacyUsersResponseMediaContainer

`func NewLegacyUsersResponseMediaContainer(friendlyName string, identifier string, machineIdentifier string, size int32, totalSize int32, user []LegacyUsersResponseUser, ) *LegacyUsersResponseMediaContainer`

NewLegacyUsersResponseMediaContainer instantiates a new LegacyUsersResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyUsersResponseMediaContainerWithDefaults

`func NewLegacyUsersResponseMediaContainerWithDefaults() *LegacyUsersResponseMediaContainer`

NewLegacyUsersResponseMediaContainerWithDefaults instantiates a new LegacyUsersResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFriendlyName

`func (o *LegacyUsersResponseMediaContainer) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *LegacyUsersResponseMediaContainer) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *LegacyUsersResponseMediaContainer) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.


### GetIdentifier

`func (o *LegacyUsersResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LegacyUsersResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LegacyUsersResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.


### GetMachineIdentifier

`func (o *LegacyUsersResponseMediaContainer) GetMachineIdentifier() string`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *LegacyUsersResponseMediaContainer) GetMachineIdentifierOk() (*string, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *LegacyUsersResponseMediaContainer) SetMachineIdentifier(v string)`

SetMachineIdentifier sets MachineIdentifier field to given value.


### GetSize

`func (o *LegacyUsersResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LegacyUsersResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LegacyUsersResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.


### GetTotalSize

`func (o *LegacyUsersResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LegacyUsersResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LegacyUsersResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.


### GetUser

`func (o *LegacyUsersResponseMediaContainer) GetUser() []LegacyUsersResponseUser`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *LegacyUsersResponseMediaContainer) GetUserOk() (*[]LegacyUsersResponseUser, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *LegacyUsersResponseMediaContainer) SetUser(v []LegacyUsersResponseUser)`

SetUser sets User field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


