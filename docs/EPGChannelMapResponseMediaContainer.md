# EPGChannelMapResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**ChannelMapping** | Pointer to [**[]EPGChannelMapResponseMediaContainerAllOfChannelMappingInner**](EPGChannelMapResponseMediaContainerAllOfChannelMappingInner.md) |  | [optional] 

## Methods

### NewEPGChannelMapResponseMediaContainer

`func NewEPGChannelMapResponseMediaContainer() *EPGChannelMapResponseMediaContainer`

NewEPGChannelMapResponseMediaContainer instantiates a new EPGChannelMapResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEPGChannelMapResponseMediaContainerWithDefaults

`func NewEPGChannelMapResponseMediaContainerWithDefaults() *EPGChannelMapResponseMediaContainer`

NewEPGChannelMapResponseMediaContainerWithDefaults instantiates a new EPGChannelMapResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *EPGChannelMapResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *EPGChannelMapResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *EPGChannelMapResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *EPGChannelMapResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *EPGChannelMapResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *EPGChannelMapResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *EPGChannelMapResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *EPGChannelMapResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *EPGChannelMapResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *EPGChannelMapResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *EPGChannelMapResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *EPGChannelMapResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *EPGChannelMapResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *EPGChannelMapResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *EPGChannelMapResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *EPGChannelMapResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetChannelMapping

`func (o *EPGChannelMapResponseMediaContainer) GetChannelMapping() []EPGChannelMapResponseMediaContainerAllOfChannelMappingInner`

GetChannelMapping returns the ChannelMapping field if non-nil, zero value otherwise.

### GetChannelMappingOk

`func (o *EPGChannelMapResponseMediaContainer) GetChannelMappingOk() (*[]EPGChannelMapResponseMediaContainerAllOfChannelMappingInner, bool)`

GetChannelMappingOk returns a tuple with the ChannelMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelMapping

`func (o *EPGChannelMapResponseMediaContainer) SetChannelMapping(v []EPGChannelMapResponseMediaContainerAllOfChannelMappingInner)`

SetChannelMapping sets ChannelMapping field to given value.

### HasChannelMapping

`func (o *EPGChannelMapResponseMediaContainer) HasChannelMapping() bool`

HasChannelMapping returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


