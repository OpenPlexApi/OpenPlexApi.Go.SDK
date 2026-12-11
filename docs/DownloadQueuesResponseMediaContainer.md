# DownloadQueuesResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**DownloadQueue** | Pointer to [**[]DownloadQueue**](DownloadQueue.md) |  | [optional] 

## Methods

### NewDownloadQueuesResponseMediaContainer

`func NewDownloadQueuesResponseMediaContainer() *DownloadQueuesResponseMediaContainer`

NewDownloadQueuesResponseMediaContainer instantiates a new DownloadQueuesResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDownloadQueuesResponseMediaContainerWithDefaults

`func NewDownloadQueuesResponseMediaContainerWithDefaults() *DownloadQueuesResponseMediaContainer`

NewDownloadQueuesResponseMediaContainerWithDefaults instantiates a new DownloadQueuesResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *DownloadQueuesResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *DownloadQueuesResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *DownloadQueuesResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *DownloadQueuesResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *DownloadQueuesResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *DownloadQueuesResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *DownloadQueuesResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *DownloadQueuesResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *DownloadQueuesResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DownloadQueuesResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DownloadQueuesResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *DownloadQueuesResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *DownloadQueuesResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *DownloadQueuesResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *DownloadQueuesResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *DownloadQueuesResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDownloadQueue

`func (o *DownloadQueuesResponseMediaContainer) GetDownloadQueue() []DownloadQueue`

GetDownloadQueue returns the DownloadQueue field if non-nil, zero value otherwise.

### GetDownloadQueueOk

`func (o *DownloadQueuesResponseMediaContainer) GetDownloadQueueOk() (*[]DownloadQueue, bool)`

GetDownloadQueueOk returns a tuple with the DownloadQueue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadQueue

`func (o *DownloadQueuesResponseMediaContainer) SetDownloadQueue(v []DownloadQueue)`

SetDownloadQueue sets DownloadQueue field to given value.

### HasDownloadQueue

`func (o *DownloadQueuesResponseMediaContainer) HasDownloadQueue() bool`

HasDownloadQueue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


