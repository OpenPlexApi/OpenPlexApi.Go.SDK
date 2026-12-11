# DeviceChannel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Drm** | Pointer to **bool** | Indicates the channel is DRMed and thus may not be playable | [optional] 
**Favorite** | Pointer to **bool** |  | [optional] 
**Hd** | Pointer to **bool** |  | [optional] 
**Identifier** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**SignalQuality** | Pointer to **int32** |  | [optional] 
**SignalStrength** | Pointer to **int32** |  | [optional] 

## Methods

### NewDeviceChannel

`func NewDeviceChannel() *DeviceChannel`

NewDeviceChannel instantiates a new DeviceChannel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceChannelWithDefaults

`func NewDeviceChannelWithDefaults() *DeviceChannel`

NewDeviceChannelWithDefaults instantiates a new DeviceChannel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDrm

`func (o *DeviceChannel) GetDrm() bool`

GetDrm returns the Drm field if non-nil, zero value otherwise.

### GetDrmOk

`func (o *DeviceChannel) GetDrmOk() (*bool, bool)`

GetDrmOk returns a tuple with the Drm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrm

`func (o *DeviceChannel) SetDrm(v bool)`

SetDrm sets Drm field to given value.

### HasDrm

`func (o *DeviceChannel) HasDrm() bool`

HasDrm returns a boolean if a field has been set.

### GetFavorite

`func (o *DeviceChannel) GetFavorite() bool`

GetFavorite returns the Favorite field if non-nil, zero value otherwise.

### GetFavoriteOk

`func (o *DeviceChannel) GetFavoriteOk() (*bool, bool)`

GetFavoriteOk returns a tuple with the Favorite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFavorite

`func (o *DeviceChannel) SetFavorite(v bool)`

SetFavorite sets Favorite field to given value.

### HasFavorite

`func (o *DeviceChannel) HasFavorite() bool`

HasFavorite returns a boolean if a field has been set.

### GetHd

`func (o *DeviceChannel) GetHd() bool`

GetHd returns the Hd field if non-nil, zero value otherwise.

### GetHdOk

`func (o *DeviceChannel) GetHdOk() (*bool, bool)`

GetHdOk returns a tuple with the Hd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHd

`func (o *DeviceChannel) SetHd(v bool)`

SetHd sets Hd field to given value.

### HasHd

`func (o *DeviceChannel) HasHd() bool`

HasHd returns a boolean if a field has been set.

### GetIdentifier

`func (o *DeviceChannel) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *DeviceChannel) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *DeviceChannel) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *DeviceChannel) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *DeviceChannel) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DeviceChannel) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DeviceChannel) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *DeviceChannel) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetName

`func (o *DeviceChannel) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DeviceChannel) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DeviceChannel) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DeviceChannel) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSignalQuality

`func (o *DeviceChannel) GetSignalQuality() int32`

GetSignalQuality returns the SignalQuality field if non-nil, zero value otherwise.

### GetSignalQualityOk

`func (o *DeviceChannel) GetSignalQualityOk() (*int32, bool)`

GetSignalQualityOk returns a tuple with the SignalQuality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalQuality

`func (o *DeviceChannel) SetSignalQuality(v int32)`

SetSignalQuality sets SignalQuality field to given value.

### HasSignalQuality

`func (o *DeviceChannel) HasSignalQuality() bool`

HasSignalQuality returns a boolean if a field has been set.

### GetSignalStrength

`func (o *DeviceChannel) GetSignalStrength() int32`

GetSignalStrength returns the SignalStrength field if non-nil, zero value otherwise.

### GetSignalStrengthOk

`func (o *DeviceChannel) GetSignalStrengthOk() (*int32, bool)`

GetSignalStrengthOk returns a tuple with the SignalStrength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalStrength

`func (o *DeviceChannel) SetSignalStrength(v int32)`

SetSignalStrength sets SignalStrength field to given value.

### HasSignalStrength

`func (o *DeviceChannel) HasSignalStrength() bool`

HasSignalStrength returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


