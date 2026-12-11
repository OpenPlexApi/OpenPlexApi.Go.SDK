# PlayQueueResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**PlayQueueID** | Pointer to **int32** | The ID of the play queue, which is used in subsequent requests. | [optional] 
**PlayQueueLastAddedItemID** | Pointer to **string** | Defines where the \&quot;Up Next\&quot; region starts | [optional] 
**PlayQueueSelectedItemID** | Pointer to **int32** | The queue item ID of the currently selected  item. | [optional] 
**PlayQueueSelectedItemOffset** | Pointer to **int32** | The offset of the selected item in the play queue, from the beginning of the queue. | [optional] 
**PlayQueueSelectedMetadataItemID** | Pointer to **int32** | The metadata item ID of the currently selected item (matches &#x60;ratingKey&#x60; attribute in metadata item if the media provider is a library). | [optional] 
**PlayQueueShuffled** | Pointer to **bool** | Whether or not the queue is shuffled. | [optional] 
**PlayQueueSourceURI** | Pointer to **string** | The original URI used to create the play queue. | [optional] 
**PlayQueueTotalCount** | Pointer to **int32** | The total number of items in the play queue. | [optional] 
**PlayQueueVersion** | Pointer to **int32** | Queue revision used to detect structural changes. It is not a revision of every playback-state update; PMS 1.43.4.10903 timeline observations changed the selected occurrence and offset without advancing this value. | [optional] 
**Metadata** | Pointer to [**[]PlayQueueItem**](PlayQueueItem.md) |  | [optional] 

## Methods

### NewPlayQueueResponseMediaContainer

`func NewPlayQueueResponseMediaContainer() *PlayQueueResponseMediaContainer`

NewPlayQueueResponseMediaContainer instantiates a new PlayQueueResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlayQueueResponseMediaContainerWithDefaults

`func NewPlayQueueResponseMediaContainerWithDefaults() *PlayQueueResponseMediaContainer`

NewPlayQueueResponseMediaContainerWithDefaults instantiates a new PlayQueueResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *PlayQueueResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *PlayQueueResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *PlayQueueResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *PlayQueueResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *PlayQueueResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *PlayQueueResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *PlayQueueResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *PlayQueueResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *PlayQueueResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *PlayQueueResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *PlayQueueResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *PlayQueueResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *PlayQueueResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *PlayQueueResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *PlayQueueResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *PlayQueueResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetPlayQueueID

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueID() int32`

GetPlayQueueID returns the PlayQueueID field if non-nil, zero value otherwise.

### GetPlayQueueIDOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueIDOk() (*int32, bool)`

GetPlayQueueIDOk returns a tuple with the PlayQueueID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueID

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueID(v int32)`

SetPlayQueueID sets PlayQueueID field to given value.

### HasPlayQueueID

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueID() bool`

HasPlayQueueID returns a boolean if a field has been set.

### GetPlayQueueLastAddedItemID

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueLastAddedItemID() string`

GetPlayQueueLastAddedItemID returns the PlayQueueLastAddedItemID field if non-nil, zero value otherwise.

### GetPlayQueueLastAddedItemIDOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueLastAddedItemIDOk() (*string, bool)`

GetPlayQueueLastAddedItemIDOk returns a tuple with the PlayQueueLastAddedItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueLastAddedItemID

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueLastAddedItemID(v string)`

SetPlayQueueLastAddedItemID sets PlayQueueLastAddedItemID field to given value.

### HasPlayQueueLastAddedItemID

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueLastAddedItemID() bool`

HasPlayQueueLastAddedItemID returns a boolean if a field has been set.

### GetPlayQueueSelectedItemID

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSelectedItemID() int32`

GetPlayQueueSelectedItemID returns the PlayQueueSelectedItemID field if non-nil, zero value otherwise.

### GetPlayQueueSelectedItemIDOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSelectedItemIDOk() (*int32, bool)`

GetPlayQueueSelectedItemIDOk returns a tuple with the PlayQueueSelectedItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSelectedItemID

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueSelectedItemID(v int32)`

SetPlayQueueSelectedItemID sets PlayQueueSelectedItemID field to given value.

### HasPlayQueueSelectedItemID

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueSelectedItemID() bool`

HasPlayQueueSelectedItemID returns a boolean if a field has been set.

### GetPlayQueueSelectedItemOffset

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSelectedItemOffset() int32`

GetPlayQueueSelectedItemOffset returns the PlayQueueSelectedItemOffset field if non-nil, zero value otherwise.

### GetPlayQueueSelectedItemOffsetOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSelectedItemOffsetOk() (*int32, bool)`

GetPlayQueueSelectedItemOffsetOk returns a tuple with the PlayQueueSelectedItemOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSelectedItemOffset

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueSelectedItemOffset(v int32)`

SetPlayQueueSelectedItemOffset sets PlayQueueSelectedItemOffset field to given value.

### HasPlayQueueSelectedItemOffset

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueSelectedItemOffset() bool`

HasPlayQueueSelectedItemOffset returns a boolean if a field has been set.

### GetPlayQueueSelectedMetadataItemID

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSelectedMetadataItemID() int32`

GetPlayQueueSelectedMetadataItemID returns the PlayQueueSelectedMetadataItemID field if non-nil, zero value otherwise.

### GetPlayQueueSelectedMetadataItemIDOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSelectedMetadataItemIDOk() (*int32, bool)`

GetPlayQueueSelectedMetadataItemIDOk returns a tuple with the PlayQueueSelectedMetadataItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSelectedMetadataItemID

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueSelectedMetadataItemID(v int32)`

SetPlayQueueSelectedMetadataItemID sets PlayQueueSelectedMetadataItemID field to given value.

### HasPlayQueueSelectedMetadataItemID

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueSelectedMetadataItemID() bool`

HasPlayQueueSelectedMetadataItemID returns a boolean if a field has been set.

### GetPlayQueueShuffled

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueShuffled() bool`

GetPlayQueueShuffled returns the PlayQueueShuffled field if non-nil, zero value otherwise.

### GetPlayQueueShuffledOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueShuffledOk() (*bool, bool)`

GetPlayQueueShuffledOk returns a tuple with the PlayQueueShuffled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueShuffled

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueShuffled(v bool)`

SetPlayQueueShuffled sets PlayQueueShuffled field to given value.

### HasPlayQueueShuffled

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueShuffled() bool`

HasPlayQueueShuffled returns a boolean if a field has been set.

### GetPlayQueueSourceURI

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSourceURI() string`

GetPlayQueueSourceURI returns the PlayQueueSourceURI field if non-nil, zero value otherwise.

### GetPlayQueueSourceURIOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueSourceURIOk() (*string, bool)`

GetPlayQueueSourceURIOk returns a tuple with the PlayQueueSourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueSourceURI

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueSourceURI(v string)`

SetPlayQueueSourceURI sets PlayQueueSourceURI field to given value.

### HasPlayQueueSourceURI

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueSourceURI() bool`

HasPlayQueueSourceURI returns a boolean if a field has been set.

### GetPlayQueueTotalCount

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueTotalCount() int32`

GetPlayQueueTotalCount returns the PlayQueueTotalCount field if non-nil, zero value otherwise.

### GetPlayQueueTotalCountOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueTotalCountOk() (*int32, bool)`

GetPlayQueueTotalCountOk returns a tuple with the PlayQueueTotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueTotalCount

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueTotalCount(v int32)`

SetPlayQueueTotalCount sets PlayQueueTotalCount field to given value.

### HasPlayQueueTotalCount

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueTotalCount() bool`

HasPlayQueueTotalCount returns a boolean if a field has been set.

### GetPlayQueueVersion

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueVersion() int32`

GetPlayQueueVersion returns the PlayQueueVersion field if non-nil, zero value otherwise.

### GetPlayQueueVersionOk

`func (o *PlayQueueResponseMediaContainer) GetPlayQueueVersionOk() (*int32, bool)`

GetPlayQueueVersionOk returns a tuple with the PlayQueueVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueVersion

`func (o *PlayQueueResponseMediaContainer) SetPlayQueueVersion(v int32)`

SetPlayQueueVersion sets PlayQueueVersion field to given value.

### HasPlayQueueVersion

`func (o *PlayQueueResponseMediaContainer) HasPlayQueueVersion() bool`

HasPlayQueueVersion returns a boolean if a field has been set.

### GetMetadata

`func (o *PlayQueueResponseMediaContainer) GetMetadata() []PlayQueueItem`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *PlayQueueResponseMediaContainer) GetMetadataOk() (*[]PlayQueueItem, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *PlayQueueResponseMediaContainer) SetMetadata(v []PlayQueueItem)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *PlayQueueResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


