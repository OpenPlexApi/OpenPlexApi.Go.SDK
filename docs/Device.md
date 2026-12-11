# Device

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Display title for the device. | [optional] 
**ChannelMapping** | Pointer to [**[]ChannelMapping**](ChannelMapping.md) |  | [optional] 
**DeviceIdentifier** | Pointer to **string** | Distinct hardware identifier for the device. | [optional] 
**Enabled** | Pointer to **bool** | Whether the device is enabled. | [optional] 
**Id** | Pointer to **int32** | Unique device ID. | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**LastSeenAt** | Pointer to **int32** |  | [optional] 
**Lineup** | Pointer to **string** | EPG lineup association. | [optional] 
**LineupType** | Pointer to **string** | Type of EPG lineup. | [optional] 
**Make** | Pointer to **string** |  | [optional] 
**Model** | Pointer to **string** |  | [optional] 
**ModelNumber** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | Human-readable device name. | [optional] 
**Protocol** | Pointer to **string** |  | [optional] 
**Sources** | Pointer to **string** |  | [optional] 
**State** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**Thumb** | Pointer to **string** | URL to the device thumbnail image. | [optional] 
**ThumbVersion** | Pointer to **int32** | Version of the device thumbnail. | [optional] 
**Tuners** | Pointer to **string** |  | [optional] 
**Uri** | Pointer to **string** |  | [optional] 
**Uuid** | Pointer to **string** |  | [optional] 

## Methods

### NewDevice

`func NewDevice() *Device`

NewDevice instantiates a new Device object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceWithDefaults

`func NewDeviceWithDefaults() *Device`

NewDeviceWithDefaults instantiates a new Device object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Device) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Device) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Device) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Device) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetChannelMapping

`func (o *Device) GetChannelMapping() []ChannelMapping`

GetChannelMapping returns the ChannelMapping field if non-nil, zero value otherwise.

### GetChannelMappingOk

`func (o *Device) GetChannelMappingOk() (*[]ChannelMapping, bool)`

GetChannelMappingOk returns a tuple with the ChannelMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelMapping

`func (o *Device) SetChannelMapping(v []ChannelMapping)`

SetChannelMapping sets ChannelMapping field to given value.

### HasChannelMapping

`func (o *Device) HasChannelMapping() bool`

HasChannelMapping returns a boolean if a field has been set.

### GetDeviceIdentifier

`func (o *Device) GetDeviceIdentifier() string`

GetDeviceIdentifier returns the DeviceIdentifier field if non-nil, zero value otherwise.

### GetDeviceIdentifierOk

`func (o *Device) GetDeviceIdentifierOk() (*string, bool)`

GetDeviceIdentifierOk returns a tuple with the DeviceIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceIdentifier

`func (o *Device) SetDeviceIdentifier(v string)`

SetDeviceIdentifier sets DeviceIdentifier field to given value.

### HasDeviceIdentifier

`func (o *Device) HasDeviceIdentifier() bool`

HasDeviceIdentifier returns a boolean if a field has been set.

### GetEnabled

`func (o *Device) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *Device) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *Device) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *Device) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetId

`func (o *Device) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Device) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Device) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *Device) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKey

`func (o *Device) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Device) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Device) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Device) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLastSeenAt

`func (o *Device) GetLastSeenAt() int32`

GetLastSeenAt returns the LastSeenAt field if non-nil, zero value otherwise.

### GetLastSeenAtOk

`func (o *Device) GetLastSeenAtOk() (*int32, bool)`

GetLastSeenAtOk returns a tuple with the LastSeenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeenAt

`func (o *Device) SetLastSeenAt(v int32)`

SetLastSeenAt sets LastSeenAt field to given value.

### HasLastSeenAt

`func (o *Device) HasLastSeenAt() bool`

HasLastSeenAt returns a boolean if a field has been set.

### GetLineup

`func (o *Device) GetLineup() string`

GetLineup returns the Lineup field if non-nil, zero value otherwise.

### GetLineupOk

`func (o *Device) GetLineupOk() (*string, bool)`

GetLineupOk returns a tuple with the Lineup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineup

`func (o *Device) SetLineup(v string)`

SetLineup sets Lineup field to given value.

### HasLineup

`func (o *Device) HasLineup() bool`

HasLineup returns a boolean if a field has been set.

### GetLineupType

`func (o *Device) GetLineupType() string`

GetLineupType returns the LineupType field if non-nil, zero value otherwise.

### GetLineupTypeOk

`func (o *Device) GetLineupTypeOk() (*string, bool)`

GetLineupTypeOk returns a tuple with the LineupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineupType

`func (o *Device) SetLineupType(v string)`

SetLineupType sets LineupType field to given value.

### HasLineupType

`func (o *Device) HasLineupType() bool`

HasLineupType returns a boolean if a field has been set.

### GetMake

`func (o *Device) GetMake() string`

GetMake returns the Make field if non-nil, zero value otherwise.

### GetMakeOk

`func (o *Device) GetMakeOk() (*string, bool)`

GetMakeOk returns a tuple with the Make field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMake

`func (o *Device) SetMake(v string)`

SetMake sets Make field to given value.

### HasMake

`func (o *Device) HasMake() bool`

HasMake returns a boolean if a field has been set.

### GetModel

`func (o *Device) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *Device) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *Device) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *Device) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelNumber

`func (o *Device) GetModelNumber() string`

GetModelNumber returns the ModelNumber field if non-nil, zero value otherwise.

### GetModelNumberOk

`func (o *Device) GetModelNumberOk() (*string, bool)`

GetModelNumberOk returns a tuple with the ModelNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelNumber

`func (o *Device) SetModelNumber(v string)`

SetModelNumber sets ModelNumber field to given value.

### HasModelNumber

`func (o *Device) HasModelNumber() bool`

HasModelNumber returns a boolean if a field has been set.

### GetName

`func (o *Device) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Device) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Device) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Device) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProtocol

`func (o *Device) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *Device) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *Device) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *Device) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetSources

`func (o *Device) GetSources() string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *Device) GetSourcesOk() (*string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *Device) SetSources(v string)`

SetSources sets Sources field to given value.

### HasSources

`func (o *Device) HasSources() bool`

HasSources returns a boolean if a field has been set.

### GetState

`func (o *Device) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *Device) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *Device) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *Device) HasState() bool`

HasState returns a boolean if a field has been set.

### GetStatus

`func (o *Device) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Device) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Device) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *Device) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetThumb

`func (o *Device) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *Device) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *Device) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *Device) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetThumbVersion

`func (o *Device) GetThumbVersion() int32`

GetThumbVersion returns the ThumbVersion field if non-nil, zero value otherwise.

### GetThumbVersionOk

`func (o *Device) GetThumbVersionOk() (*int32, bool)`

GetThumbVersionOk returns a tuple with the ThumbVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbVersion

`func (o *Device) SetThumbVersion(v int32)`

SetThumbVersion sets ThumbVersion field to given value.

### HasThumbVersion

`func (o *Device) HasThumbVersion() bool`

HasThumbVersion returns a boolean if a field has been set.

### GetTuners

`func (o *Device) GetTuners() string`

GetTuners returns the Tuners field if non-nil, zero value otherwise.

### GetTunersOk

`func (o *Device) GetTunersOk() (*string, bool)`

GetTunersOk returns a tuple with the Tuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTuners

`func (o *Device) SetTuners(v string)`

SetTuners sets Tuners field to given value.

### HasTuners

`func (o *Device) HasTuners() bool`

HasTuners returns a boolean if a field has been set.

### GetUri

`func (o *Device) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *Device) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *Device) SetUri(v string)`

SetUri sets Uri field to given value.

### HasUri

`func (o *Device) HasUri() bool`

HasUri returns a boolean if a field has been set.

### GetUuid

`func (o *Device) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *Device) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *Device) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *Device) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


