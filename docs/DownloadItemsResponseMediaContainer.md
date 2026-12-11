# DownloadItemsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**DownloadQueueItem** | Pointer to [**[]DownloadQueueItem**](DownloadQueueItem.md) |  | [optional] 

## Methods

### NewDownloadItemsResponseMediaContainer

`func NewDownloadItemsResponseMediaContainer() *DownloadItemsResponseMediaContainer`

NewDownloadItemsResponseMediaContainer instantiates a new DownloadItemsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDownloadItemsResponseMediaContainerWithDefaults

`func NewDownloadItemsResponseMediaContainerWithDefaults() *DownloadItemsResponseMediaContainer`

NewDownloadItemsResponseMediaContainerWithDefaults instantiates a new DownloadItemsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *DownloadItemsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *DownloadItemsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *DownloadItemsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *DownloadItemsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *DownloadItemsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *DownloadItemsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *DownloadItemsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *DownloadItemsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *DownloadItemsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DownloadItemsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DownloadItemsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *DownloadItemsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *DownloadItemsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *DownloadItemsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *DownloadItemsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *DownloadItemsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDownloadQueueItem

`func (o *DownloadItemsResponseMediaContainer) GetDownloadQueueItem() []DownloadQueueItem`

GetDownloadQueueItem returns the DownloadQueueItem field if non-nil, zero value otherwise.

### GetDownloadQueueItemOk

`func (o *DownloadItemsResponseMediaContainer) GetDownloadQueueItemOk() (*[]DownloadQueueItem, bool)`

GetDownloadQueueItemOk returns a tuple with the DownloadQueueItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadQueueItem

`func (o *DownloadItemsResponseMediaContainer) SetDownloadQueueItem(v []DownloadQueueItem)`

SetDownloadQueueItem sets DownloadQueueItem field to given value.

### HasDownloadQueueItem

`func (o *DownloadItemsResponseMediaContainer) HasDownloadQueueItem() bool`

HasDownloadQueueItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


