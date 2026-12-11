# MetadataAgentProviderGroupResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MetadataAgentProviderGroup** | Pointer to [**[]MetadataAgentProviderGroup**](MetadataAgentProviderGroup.md) |  | [optional] 

## Methods

### NewMetadataAgentProviderGroupResponseMediaContainer

`func NewMetadataAgentProviderGroupResponseMediaContainer() *MetadataAgentProviderGroupResponseMediaContainer`

NewMetadataAgentProviderGroupResponseMediaContainer instantiates a new MetadataAgentProviderGroupResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataAgentProviderGroupResponseMediaContainerWithDefaults

`func NewMetadataAgentProviderGroupResponseMediaContainerWithDefaults() *MetadataAgentProviderGroupResponseMediaContainer`

NewMetadataAgentProviderGroupResponseMediaContainerWithDefaults instantiates a new MetadataAgentProviderGroupResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MetadataAgentProviderGroupResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MetadataAgentProviderGroupResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MetadataAgentProviderGroupResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MetadataAgentProviderGroupResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MetadataAgentProviderGroupResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MetadataAgentProviderGroupResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MetadataAgentProviderGroupResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MetadataAgentProviderGroupResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadataAgentProviderGroup

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetMetadataAgentProviderGroup() []MetadataAgentProviderGroup`

GetMetadataAgentProviderGroup returns the MetadataAgentProviderGroup field if non-nil, zero value otherwise.

### GetMetadataAgentProviderGroupOk

`func (o *MetadataAgentProviderGroupResponseMediaContainer) GetMetadataAgentProviderGroupOk() (*[]MetadataAgentProviderGroup, bool)`

GetMetadataAgentProviderGroupOk returns a tuple with the MetadataAgentProviderGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataAgentProviderGroup

`func (o *MetadataAgentProviderGroupResponseMediaContainer) SetMetadataAgentProviderGroup(v []MetadataAgentProviderGroup)`

SetMetadataAgentProviderGroup sets MetadataAgentProviderGroup field to given value.

### HasMetadataAgentProviderGroup

`func (o *MetadataAgentProviderGroupResponseMediaContainer) HasMetadataAgentProviderGroup() bool`

HasMetadataAgentProviderGroup returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


