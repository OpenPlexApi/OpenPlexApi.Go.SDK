# AddedItemsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**AddedQueueItems** | Pointer to [**[]AddedQueueItem**](AddedQueueItem.md) |  | [optional] 

## Methods

### NewAddedItemsResponseMediaContainer

`func NewAddedItemsResponseMediaContainer() *AddedItemsResponseMediaContainer`

NewAddedItemsResponseMediaContainer instantiates a new AddedItemsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddedItemsResponseMediaContainerWithDefaults

`func NewAddedItemsResponseMediaContainerWithDefaults() *AddedItemsResponseMediaContainer`

NewAddedItemsResponseMediaContainerWithDefaults instantiates a new AddedItemsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *AddedItemsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *AddedItemsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *AddedItemsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *AddedItemsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *AddedItemsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *AddedItemsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *AddedItemsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *AddedItemsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *AddedItemsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *AddedItemsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *AddedItemsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *AddedItemsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *AddedItemsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *AddedItemsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *AddedItemsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *AddedItemsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAddedQueueItems

`func (o *AddedItemsResponseMediaContainer) GetAddedQueueItems() []AddedQueueItem`

GetAddedQueueItems returns the AddedQueueItems field if non-nil, zero value otherwise.

### GetAddedQueueItemsOk

`func (o *AddedItemsResponseMediaContainer) GetAddedQueueItemsOk() (*[]AddedQueueItem, bool)`

GetAddedQueueItemsOk returns a tuple with the AddedQueueItems field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedQueueItems

`func (o *AddedItemsResponseMediaContainer) SetAddedQueueItems(v []AddedQueueItem)`

SetAddedQueueItems sets AddedQueueItems field to given value.

### HasAddedQueueItems

`func (o *AddedItemsResponseMediaContainer) HasAddedQueueItems() bool`

HasAddedQueueItems returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


