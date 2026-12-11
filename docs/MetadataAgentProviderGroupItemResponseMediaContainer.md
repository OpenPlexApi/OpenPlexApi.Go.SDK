# MetadataAgentProviderGroupItemResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MetadataAgentProviderGroupItem** | Pointer to [**[]MetadataAgentProviderGroupItem**](MetadataAgentProviderGroupItem.md) |  | [optional] 

## Methods

### NewMetadataAgentProviderGroupItemResponseMediaContainer

`func NewMetadataAgentProviderGroupItemResponseMediaContainer() *MetadataAgentProviderGroupItemResponseMediaContainer`

NewMetadataAgentProviderGroupItemResponseMediaContainer instantiates a new MetadataAgentProviderGroupItemResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataAgentProviderGroupItemResponseMediaContainerWithDefaults

`func NewMetadataAgentProviderGroupItemResponseMediaContainerWithDefaults() *MetadataAgentProviderGroupItemResponseMediaContainer`

NewMetadataAgentProviderGroupItemResponseMediaContainerWithDefaults instantiates a new MetadataAgentProviderGroupItemResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadataAgentProviderGroupItem

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetMetadataAgentProviderGroupItem() []MetadataAgentProviderGroupItem`

GetMetadataAgentProviderGroupItem returns the MetadataAgentProviderGroupItem field if non-nil, zero value otherwise.

### GetMetadataAgentProviderGroupItemOk

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) GetMetadataAgentProviderGroupItemOk() (*[]MetadataAgentProviderGroupItem, bool)`

GetMetadataAgentProviderGroupItemOk returns a tuple with the MetadataAgentProviderGroupItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataAgentProviderGroupItem

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) SetMetadataAgentProviderGroupItem(v []MetadataAgentProviderGroupItem)`

SetMetadataAgentProviderGroupItem sets MetadataAgentProviderGroupItem field to given value.

### HasMetadataAgentProviderGroupItem

`func (o *MetadataAgentProviderGroupItemResponseMediaContainer) HasMetadataAgentProviderGroupItem() bool`

HasMetadataAgentProviderGroupItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


