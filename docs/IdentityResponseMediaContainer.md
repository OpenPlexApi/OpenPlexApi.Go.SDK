# IdentityResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Claimed** | Pointer to **bool** | Indicates whether this server has been claimed by a user | [optional] 
**MachineIdentifier** | Pointer to **string** | A unique identifier of the computer | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**Version** | Pointer to **string** | The full version string of the PMS | [optional] 

## Methods

### NewIdentityResponseMediaContainer

`func NewIdentityResponseMediaContainer() *IdentityResponseMediaContainer`

NewIdentityResponseMediaContainer instantiates a new IdentityResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIdentityResponseMediaContainerWithDefaults

`func NewIdentityResponseMediaContainerWithDefaults() *IdentityResponseMediaContainer`

NewIdentityResponseMediaContainerWithDefaults instantiates a new IdentityResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClaimed

`func (o *IdentityResponseMediaContainer) GetClaimed() bool`

GetClaimed returns the Claimed field if non-nil, zero value otherwise.

### GetClaimedOk

`func (o *IdentityResponseMediaContainer) GetClaimedOk() (*bool, bool)`

GetClaimedOk returns a tuple with the Claimed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimed

`func (o *IdentityResponseMediaContainer) SetClaimed(v bool)`

SetClaimed sets Claimed field to given value.

### HasClaimed

`func (o *IdentityResponseMediaContainer) HasClaimed() bool`

HasClaimed returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *IdentityResponseMediaContainer) GetMachineIdentifier() string`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *IdentityResponseMediaContainer) GetMachineIdentifierOk() (*string, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *IdentityResponseMediaContainer) SetMachineIdentifier(v string)`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *IdentityResponseMediaContainer) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### GetSize

`func (o *IdentityResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *IdentityResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *IdentityResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *IdentityResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetVersion

`func (o *IdentityResponseMediaContainer) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *IdentityResponseMediaContainer) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *IdentityResponseMediaContainer) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *IdentityResponseMediaContainer) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


