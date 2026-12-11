# MediaContainerWithNestedMetadataMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MetadataItem** | Pointer to [**[]Items**](Items.md) |  | [optional] 

## Methods

### NewMediaContainerWithNestedMetadataMediaContainer

`func NewMediaContainerWithNestedMetadataMediaContainer() *MediaContainerWithNestedMetadataMediaContainer`

NewMediaContainerWithNestedMetadataMediaContainer instantiates a new MediaContainerWithNestedMetadataMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithNestedMetadataMediaContainerWithDefaults

`func NewMediaContainerWithNestedMetadataMediaContainerWithDefaults() *MediaContainerWithNestedMetadataMediaContainer`

NewMediaContainerWithNestedMetadataMediaContainerWithDefaults instantiates a new MediaContainerWithNestedMetadataMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithNestedMetadataMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithNestedMetadataMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithNestedMetadataMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithNestedMetadataMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithNestedMetadataMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithNestedMetadataMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithNestedMetadataMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithNestedMetadataMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadataItem

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetMetadataItem() []Items`

GetMetadataItem returns the MetadataItem field if non-nil, zero value otherwise.

### GetMetadataItemOk

`func (o *MediaContainerWithNestedMetadataMediaContainer) GetMetadataItemOk() (*[]Items, bool)`

GetMetadataItemOk returns a tuple with the MetadataItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataItem

`func (o *MediaContainerWithNestedMetadataMediaContainer) SetMetadataItem(v []Items)`

SetMetadataItem sets MetadataItem field to given value.

### HasMetadataItem

`func (o *MediaContainerWithNestedMetadataMediaContainer) HasMetadataItem() bool`

HasMetadataItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


