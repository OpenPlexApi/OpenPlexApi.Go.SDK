# LegacyUsersResponseUserServerItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllLibraries** | [**LegacyUsersResponseUserServerItemAllLibraries**](LegacyUsersResponseUserServerItemAllLibraries.md) |  | [default to LEGACYUSERSRESPONSEUSERSERVERITEMALLLIBRARIES_Disable]
**Id** | **int32** | Unique ID of the server of the connected user | 
**LastSeenAt** | **int64** | Unix epoch datetime in seconds | 
**MachineIdentifier** | **string** | Machine identifier of the Plex server. | 
**Name** | **string** | Name of the Plex server of the connected user. | 
**NumLibraries** | **int32** | Number of libraries in the server this user has access to. | 
**Owned** | [**LegacyUsersResponseUserServerItemOwned**](LegacyUsersResponseUserServerItemOwned.md) |  | [default to LEGACYUSERSRESPONSEUSERSERVERITEMOWNED_Disable]
**Pending** | [**LegacyUsersResponseUserServerItemPending**](LegacyUsersResponseUserServerItemPending.md) |  | [default to LEGACYUSERSRESPONSEUSERSERVERITEMPENDING_Disable]
**ServerId** | **int32** | ID of the actual Plex server. | 

## Methods

### NewLegacyUsersResponseUserServerItem

`func NewLegacyUsersResponseUserServerItem(allLibraries LegacyUsersResponseUserServerItemAllLibraries, id int32, lastSeenAt int64, machineIdentifier string, name string, numLibraries int32, owned LegacyUsersResponseUserServerItemOwned, pending LegacyUsersResponseUserServerItemPending, serverId int32, ) *LegacyUsersResponseUserServerItem`

NewLegacyUsersResponseUserServerItem instantiates a new LegacyUsersResponseUserServerItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyUsersResponseUserServerItemWithDefaults

`func NewLegacyUsersResponseUserServerItemWithDefaults() *LegacyUsersResponseUserServerItem`

NewLegacyUsersResponseUserServerItemWithDefaults instantiates a new LegacyUsersResponseUserServerItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllLibraries

`func (o *LegacyUsersResponseUserServerItem) GetAllLibraries() LegacyUsersResponseUserServerItemAllLibraries`

GetAllLibraries returns the AllLibraries field if non-nil, zero value otherwise.

### GetAllLibrariesOk

`func (o *LegacyUsersResponseUserServerItem) GetAllLibrariesOk() (*LegacyUsersResponseUserServerItemAllLibraries, bool)`

GetAllLibrariesOk returns a tuple with the AllLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllLibraries

`func (o *LegacyUsersResponseUserServerItem) SetAllLibraries(v LegacyUsersResponseUserServerItemAllLibraries)`

SetAllLibraries sets AllLibraries field to given value.


### GetId

`func (o *LegacyUsersResponseUserServerItem) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LegacyUsersResponseUserServerItem) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LegacyUsersResponseUserServerItem) SetId(v int32)`

SetId sets Id field to given value.


### GetLastSeenAt

`func (o *LegacyUsersResponseUserServerItem) GetLastSeenAt() int64`

GetLastSeenAt returns the LastSeenAt field if non-nil, zero value otherwise.

### GetLastSeenAtOk

`func (o *LegacyUsersResponseUserServerItem) GetLastSeenAtOk() (*int64, bool)`

GetLastSeenAtOk returns a tuple with the LastSeenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeenAt

`func (o *LegacyUsersResponseUserServerItem) SetLastSeenAt(v int64)`

SetLastSeenAt sets LastSeenAt field to given value.


### GetMachineIdentifier

`func (o *LegacyUsersResponseUserServerItem) GetMachineIdentifier() string`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *LegacyUsersResponseUserServerItem) GetMachineIdentifierOk() (*string, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *LegacyUsersResponseUserServerItem) SetMachineIdentifier(v string)`

SetMachineIdentifier sets MachineIdentifier field to given value.


### GetName

`func (o *LegacyUsersResponseUserServerItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *LegacyUsersResponseUserServerItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *LegacyUsersResponseUserServerItem) SetName(v string)`

SetName sets Name field to given value.


### GetNumLibraries

`func (o *LegacyUsersResponseUserServerItem) GetNumLibraries() int32`

GetNumLibraries returns the NumLibraries field if non-nil, zero value otherwise.

### GetNumLibrariesOk

`func (o *LegacyUsersResponseUserServerItem) GetNumLibrariesOk() (*int32, bool)`

GetNumLibrariesOk returns a tuple with the NumLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumLibraries

`func (o *LegacyUsersResponseUserServerItem) SetNumLibraries(v int32)`

SetNumLibraries sets NumLibraries field to given value.


### GetOwned

`func (o *LegacyUsersResponseUserServerItem) GetOwned() LegacyUsersResponseUserServerItemOwned`

GetOwned returns the Owned field if non-nil, zero value otherwise.

### GetOwnedOk

`func (o *LegacyUsersResponseUserServerItem) GetOwnedOk() (*LegacyUsersResponseUserServerItemOwned, bool)`

GetOwnedOk returns a tuple with the Owned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwned

`func (o *LegacyUsersResponseUserServerItem) SetOwned(v LegacyUsersResponseUserServerItemOwned)`

SetOwned sets Owned field to given value.


### GetPending

`func (o *LegacyUsersResponseUserServerItem) GetPending() LegacyUsersResponseUserServerItemPending`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *LegacyUsersResponseUserServerItem) GetPendingOk() (*LegacyUsersResponseUserServerItemPending, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *LegacyUsersResponseUserServerItem) SetPending(v LegacyUsersResponseUserServerItemPending)`

SetPending sets Pending field to given value.


### GetServerId

`func (o *LegacyUsersResponseUserServerItem) GetServerId() int32`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *LegacyUsersResponseUserServerItem) GetServerIdOk() (*int32, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *LegacyUsersResponseUserServerItem) SetServerId(v int32)`

SetServerId sets ServerId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


