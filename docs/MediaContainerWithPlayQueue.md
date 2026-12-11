# MediaContainerWithPlayQueue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**PlayQueueID** | Pointer to **int32** | The ID of the play queue, which is used in subsequent requests. | [optional] 
**PlayQueueLastAddedItemID** | Pointer to **int32** |  | [optional] 
**PlayQueueSelectedItemID** | Pointer to **int32** | The queue item ID of the currently selected  item. | [optional] 
**PlayQueueSelectedItemOffset** | Pointer to **int32** | The offset of the selected item in the play queue, from the beginning of the queue. | [optional] 
**PlayQueueSelectedMetadataItemID** | Pointer to **int32** | The metadata item ID of the currently selected item (matches &#x60;ratingKey&#x60; attribute in metadata item if the media provider is a library). | [optional] 
**PlayQueueShuffled** | Pointer to **bool** | Whether or not the queue is shuffled. | [optional] 
**PlayQueueSourceURI** | Pointer to **string** | The original URI used to create the play queue. | [optional] 
**PlayQueueTotalCount** | Pointer to **int32** | The total number of items in the play queue. | [optional] 
**PlayQueueVersion** | Pointer to **int32** | Queue revision used to detect structural changes. It is not a revision of every playback-state update; PMS 1.43.4.10903 timeline observations changed the selected occurrence and offset without advancing this value. | [optional] 

## Methods

### NewMediaContainerWithPlayQueue

`func NewMediaContainerWithPlayQueue() *MediaContainerWithPlayQueue`

NewMediaContainerWithPlayQueue instantiates a new MediaContainerWithPlayQueue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithPlayQueueWithDefaults

`func NewMediaContainerWithPlayQueueWithDefaults() *MediaContainerWithPlayQueue`

NewMediaContainerWithPlayQueueWithDefaults instantiates a new MediaContainerWithPlayQueue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithPlayQueue) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithPlayQueue) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithPlayQueue) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithPlayQueue) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithPlayQueue) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithPlayQueue) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithPlayQueue) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithPlayQueue) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithPlayQueue) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithPlayQueue) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithPlayQueue) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithPlayQueue) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithPlayQueue) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithPlayQueue) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithPlayQueue) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithPlayQueue) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetPlayQueueID

`func (o *MediaContainerWithPlayQueue) GetPlayQueueID() int32`

GetPlayQueueID returns the PlayQueueID field if non-nil, zero value otherwise.

### GetPlayQueueIDOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueIDOk() (*int32, bool)`

GetPlayQueueIDOk returns a tuple with the PlayQueueID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueID

`func (o *MediaContainerWithPlayQueue) SetPlayQueueID(v int32)`

SetPlayQueueID sets PlayQueueID field to given value.

### HasPlayQueueID

`func (o *MediaContainerWithPlayQueue) HasPlayQueueID() bool`

HasPlayQueueID returns a boolean if a field has been set.

### GetPlayQueueLastAddedItemID

`func (o *MediaContainerWithPlayQueue) GetPlayQueueLastAddedItemID() int32`

GetPlayQueueLastAddedItemID returns the PlayQueueLastAddedItemID field if non-nil, zero value otherwise.

### GetPlayQueueLastAddedItemIDOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueLastAddedItemIDOk() (*int32, bool)`

GetPlayQueueLastAddedItemIDOk returns a tuple with the PlayQueueLastAddedItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueLastAddedItemID

`func (o *MediaContainerWithPlayQueue) SetPlayQueueLastAddedItemID(v int32)`

SetPlayQueueLastAddedItemID sets PlayQueueLastAddedItemID field to given value.

### HasPlayQueueLastAddedItemID

`func (o *MediaContainerWithPlayQueue) HasPlayQueueLastAddedItemID() bool`

HasPlayQueueLastAddedItemID returns a boolean if a field has been set.

### GetPlayQueueSelectedItemID

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSelectedItemID() int32`

GetPlayQueueSelectedItemID returns the PlayQueueSelectedItemID field if non-nil, zero value otherwise.

### GetPlayQueueSelectedItemIDOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSelectedItemIDOk() (*int32, bool)`

GetPlayQueueSelectedItemIDOk returns a tuple with the PlayQueueSelectedItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSelectedItemID

`func (o *MediaContainerWithPlayQueue) SetPlayQueueSelectedItemID(v int32)`

SetPlayQueueSelectedItemID sets PlayQueueSelectedItemID field to given value.

### HasPlayQueueSelectedItemID

`func (o *MediaContainerWithPlayQueue) HasPlayQueueSelectedItemID() bool`

HasPlayQueueSelectedItemID returns a boolean if a field has been set.

### GetPlayQueueSelectedItemOffset

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSelectedItemOffset() int32`

GetPlayQueueSelectedItemOffset returns the PlayQueueSelectedItemOffset field if non-nil, zero value otherwise.

### GetPlayQueueSelectedItemOffsetOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSelectedItemOffsetOk() (*int32, bool)`

GetPlayQueueSelectedItemOffsetOk returns a tuple with the PlayQueueSelectedItemOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSelectedItemOffset

`func (o *MediaContainerWithPlayQueue) SetPlayQueueSelectedItemOffset(v int32)`

SetPlayQueueSelectedItemOffset sets PlayQueueSelectedItemOffset field to given value.

### HasPlayQueueSelectedItemOffset

`func (o *MediaContainerWithPlayQueue) HasPlayQueueSelectedItemOffset() bool`

HasPlayQueueSelectedItemOffset returns a boolean if a field has been set.

### GetPlayQueueSelectedMetadataItemID

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSelectedMetadataItemID() int32`

GetPlayQueueSelectedMetadataItemID returns the PlayQueueSelectedMetadataItemID field if non-nil, zero value otherwise.

### GetPlayQueueSelectedMetadataItemIDOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSelectedMetadataItemIDOk() (*int32, bool)`

GetPlayQueueSelectedMetadataItemIDOk returns a tuple with the PlayQueueSelectedMetadataItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSelectedMetadataItemID

`func (o *MediaContainerWithPlayQueue) SetPlayQueueSelectedMetadataItemID(v int32)`

SetPlayQueueSelectedMetadataItemID sets PlayQueueSelectedMetadataItemID field to given value.

### HasPlayQueueSelectedMetadataItemID

`func (o *MediaContainerWithPlayQueue) HasPlayQueueSelectedMetadataItemID() bool`

HasPlayQueueSelectedMetadataItemID returns a boolean if a field has been set.

### GetPlayQueueShuffled

`func (o *MediaContainerWithPlayQueue) GetPlayQueueShuffled() bool`

GetPlayQueueShuffled returns the PlayQueueShuffled field if non-nil, zero value otherwise.

### GetPlayQueueShuffledOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueShuffledOk() (*bool, bool)`

GetPlayQueueShuffledOk returns a tuple with the PlayQueueShuffled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueShuffled

`func (o *MediaContainerWithPlayQueue) SetPlayQueueShuffled(v bool)`

SetPlayQueueShuffled sets PlayQueueShuffled field to given value.

### HasPlayQueueShuffled

`func (o *MediaContainerWithPlayQueue) HasPlayQueueShuffled() bool`

HasPlayQueueShuffled returns a boolean if a field has been set.

### GetPlayQueueSourceURI

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSourceURI() string`

GetPlayQueueSourceURI returns the PlayQueueSourceURI field if non-nil, zero value otherwise.

### GetPlayQueueSourceURIOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueSourceURIOk() (*string, bool)`

GetPlayQueueSourceURIOk returns a tuple with the PlayQueueSourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSourceURI

`func (o *MediaContainerWithPlayQueue) SetPlayQueueSourceURI(v string)`

SetPlayQueueSourceURI sets PlayQueueSourceURI field to given value.

### HasPlayQueueSourceURI

`func (o *MediaContainerWithPlayQueue) HasPlayQueueSourceURI() bool`

HasPlayQueueSourceURI returns a boolean if a field has been set.

### GetPlayQueueTotalCount

`func (o *MediaContainerWithPlayQueue) GetPlayQueueTotalCount() int32`

GetPlayQueueTotalCount returns the PlayQueueTotalCount field if non-nil, zero value otherwise.

### GetPlayQueueTotalCountOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueTotalCountOk() (*int32, bool)`

GetPlayQueueTotalCountOk returns a tuple with the PlayQueueTotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueTotalCount

`func (o *MediaContainerWithPlayQueue) SetPlayQueueTotalCount(v int32)`

SetPlayQueueTotalCount sets PlayQueueTotalCount field to given value.

### HasPlayQueueTotalCount

`func (o *MediaContainerWithPlayQueue) HasPlayQueueTotalCount() bool`

HasPlayQueueTotalCount returns a boolean if a field has been set.

### GetPlayQueueVersion

`func (o *MediaContainerWithPlayQueue) GetPlayQueueVersion() int32`

GetPlayQueueVersion returns the PlayQueueVersion field if non-nil, zero value otherwise.

### GetPlayQueueVersionOk

`func (o *MediaContainerWithPlayQueue) GetPlayQueueVersionOk() (*int32, bool)`

GetPlayQueueVersionOk returns a tuple with the PlayQueueVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueVersion

`func (o *MediaContainerWithPlayQueue) SetPlayQueueVersion(v int32)`

SetPlayQueueVersion sets PlayQueueVersion field to given value.

### HasPlayQueueVersion

`func (o *MediaContainerWithPlayQueue) HasPlayQueueVersion() bool`

HasPlayQueueVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


