# PlaylistGeneratorResponseMediaContainerAllOfItemInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to [**GeneratorType**](GeneratorType.md) |  | [optional] 
**Composite** | Pointer to **string** | The composite thumbnail image path | [optional] 
**Device** | Pointer to [**PlaylistGeneratorResponseMediaContainerAllOfItemInnerDevice**](PlaylistGeneratorResponseMediaContainerAllOfItemInnerDevice.md) |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**Location** | Pointer to [**PlaylistGeneratorResponseMediaContainerAllOfItemInnerLocation**](PlaylistGeneratorResponseMediaContainerAllOfItemInnerLocation.md) |  | [optional] 
**MediaSettings** | Pointer to [**PlaylistGeneratorSettings**](PlaylistGeneratorSettings.md) |  | [optional] 
**Policy** | Pointer to [**PlaylistGeneratorPolicy**](PlaylistGeneratorPolicy.md) |  | [optional] 
**Status** | Pointer to [**PlaylistGeneratorStatus**](PlaylistGeneratorStatus.md) |  | [optional] 
**Target** | Pointer to **string** |  | [optional] 
**TargetTagID** | Pointer to **int32** | The tag of this generator&#39;s settings | [optional] 

## Methods

### NewPlaylistGeneratorResponseMediaContainerAllOfItemInner

`func NewPlaylistGeneratorResponseMediaContainerAllOfItemInner() *PlaylistGeneratorResponseMediaContainerAllOfItemInner`

NewPlaylistGeneratorResponseMediaContainerAllOfItemInner instantiates a new PlaylistGeneratorResponseMediaContainerAllOfItemInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaylistGeneratorResponseMediaContainerAllOfItemInnerWithDefaults

`func NewPlaylistGeneratorResponseMediaContainerAllOfItemInnerWithDefaults() *PlaylistGeneratorResponseMediaContainerAllOfItemInner`

NewPlaylistGeneratorResponseMediaContainerAllOfItemInnerWithDefaults instantiates a new PlaylistGeneratorResponseMediaContainerAllOfItemInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetType() GeneratorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTypeOk() (*GeneratorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetType(v GeneratorType)`

SetType sets Type field to given value.

### HasType

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasType() bool`

HasType returns a boolean if a field has been set.

### GetComposite

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetDevice

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetDevice() PlaylistGeneratorResponseMediaContainerAllOfItemInnerDevice`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetDeviceOk() (*PlaylistGeneratorResponseMediaContainerAllOfItemInnerDevice, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetDevice(v PlaylistGeneratorResponseMediaContainerAllOfItemInnerDevice)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetId

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLocation

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetLocation() PlaylistGeneratorResponseMediaContainerAllOfItemInnerLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetLocationOk() (*PlaylistGeneratorResponseMediaContainerAllOfItemInnerLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetLocation(v PlaylistGeneratorResponseMediaContainerAllOfItemInnerLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetMediaSettings

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetMediaSettings() PlaylistGeneratorSettings`

GetMediaSettings returns the MediaSettings field if non-nil, zero value otherwise.

### GetMediaSettingsOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetMediaSettingsOk() (*PlaylistGeneratorSettings, bool)`

GetMediaSettingsOk returns a tuple with the MediaSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaSettings

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetMediaSettings(v PlaylistGeneratorSettings)`

SetMediaSettings sets MediaSettings field to given value.

### HasMediaSettings

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasMediaSettings() bool`

HasMediaSettings returns a boolean if a field has been set.

### GetPolicy

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetPolicy() PlaylistGeneratorPolicy`

GetPolicy returns the Policy field if non-nil, zero value otherwise.

### GetPolicyOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetPolicyOk() (*PlaylistGeneratorPolicy, bool)`

GetPolicyOk returns a tuple with the Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicy

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetPolicy(v PlaylistGeneratorPolicy)`

SetPolicy sets Policy field to given value.

### HasPolicy

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasPolicy() bool`

HasPolicy returns a boolean if a field has been set.

### GetStatus

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetStatus() PlaylistGeneratorStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetStatusOk() (*PlaylistGeneratorStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetStatus(v PlaylistGeneratorStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTarget

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasTarget() bool`

HasTarget returns a boolean if a field has been set.

### GetTargetTagID

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTargetTagID() int32`

GetTargetTagID returns the TargetTagID field if non-nil, zero value otherwise.

### GetTargetTagIDOk

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) GetTargetTagIDOk() (*int32, bool)`

GetTargetTagIDOk returns a tuple with the TargetTagID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetTagID

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) SetTargetTagID(v int32)`

SetTargetTagID sets TargetTagID field to given value.

### HasTargetTagID

`func (o *PlaylistGeneratorResponseMediaContainerAllOfItemInner) HasTargetTagID() bool`

HasTargetTagID returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


