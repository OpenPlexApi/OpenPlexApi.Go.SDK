# DVR

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Device** | Pointer to [**[]Device**](Device.md) |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**Language** | Pointer to **string** |  | [optional] 
**Lineup** | Pointer to **string** |  | [optional] 
**Uuid** | Pointer to **string** |  | [optional] 

## Methods

### NewDVR

`func NewDVR() *DVR`

NewDVR instantiates a new DVR object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDVRWithDefaults

`func NewDVRWithDefaults() *DVR`

NewDVRWithDefaults instantiates a new DVR object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDevice

`func (o *DVR) GetDevice() []Device`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *DVR) GetDeviceOk() (*[]Device, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *DVR) SetDevice(v []Device)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *DVR) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetKey

`func (o *DVR) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DVR) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DVR) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *DVR) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguage

`func (o *DVR) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *DVR) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *DVR) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *DVR) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetLineup

`func (o *DVR) GetLineup() string`

GetLineup returns the Lineup field if non-nil, zero value otherwise.

### GetLineupOk

`func (o *DVR) GetLineupOk() (*string, bool)`

GetLineupOk returns a tuple with the Lineup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineup

`func (o *DVR) SetLineup(v string)`

SetLineup sets Lineup field to given value.

### HasLineup

`func (o *DVR) HasLineup() bool`

HasLineup returns a boolean if a field has been set.

### GetUuid

`func (o *DVR) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *DVR) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *DVR) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *DVR) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


