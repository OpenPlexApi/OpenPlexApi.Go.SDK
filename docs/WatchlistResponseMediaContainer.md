# WatchlistResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Directory** | Pointer to [**[]Metadata**](Metadata.md) | Navigation folders or metadata items returned under the Directory element. | [optional] 
**Metadata** | Pointer to [**[]WatchlistMetadata**](WatchlistMetadata.md) |  | [optional] 
**Photo** | Pointer to [**[]Metadata**](Metadata.md) | Photo items returned under the Photo element. | [optional] 
**Video** | Pointer to [**[]Metadata**](Metadata.md) | Video items, including photo-library clips, returned under the Video element. | [optional] 
**LibrarySectionID** | Pointer to **string** | Watchlist section identifier observed as a JSON string; distinct from numeric PMS library section IDs. | [optional] 
**LibrarySectionTitle** | Pointer to **string** | Watchlist section title returned by Discover. | [optional] 

## Methods

### NewWatchlistResponseMediaContainer

`func NewWatchlistResponseMediaContainer() *WatchlistResponseMediaContainer`

NewWatchlistResponseMediaContainer instantiates a new WatchlistResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWatchlistResponseMediaContainerWithDefaults

`func NewWatchlistResponseMediaContainerWithDefaults() *WatchlistResponseMediaContainer`

NewWatchlistResponseMediaContainerWithDefaults instantiates a new WatchlistResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *WatchlistResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *WatchlistResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *WatchlistResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *WatchlistResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *WatchlistResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *WatchlistResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *WatchlistResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *WatchlistResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *WatchlistResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *WatchlistResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *WatchlistResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *WatchlistResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *WatchlistResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *WatchlistResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *WatchlistResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *WatchlistResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectory

`func (o *WatchlistResponseMediaContainer) GetDirectory() []Metadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *WatchlistResponseMediaContainer) GetDirectoryOk() (*[]Metadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *WatchlistResponseMediaContainer) SetDirectory(v []Metadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *WatchlistResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetMetadata

`func (o *WatchlistResponseMediaContainer) GetMetadata() []WatchlistMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *WatchlistResponseMediaContainer) GetMetadataOk() (*[]WatchlistMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *WatchlistResponseMediaContainer) SetMetadata(v []WatchlistMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *WatchlistResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetPhoto

`func (o *WatchlistResponseMediaContainer) GetPhoto() []Metadata`

GetPhoto returns the Photo field if non-nil, zero value otherwise.

### GetPhotoOk

`func (o *WatchlistResponseMediaContainer) GetPhotoOk() (*[]Metadata, bool)`

GetPhotoOk returns a tuple with the Photo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoto

`func (o *WatchlistResponseMediaContainer) SetPhoto(v []Metadata)`

SetPhoto sets Photo field to given value.

### HasPhoto

`func (o *WatchlistResponseMediaContainer) HasPhoto() bool`

HasPhoto returns a boolean if a field has been set.

### GetVideo

`func (o *WatchlistResponseMediaContainer) GetVideo() []Metadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *WatchlistResponseMediaContainer) GetVideoOk() (*[]Metadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *WatchlistResponseMediaContainer) SetVideo(v []Metadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *WatchlistResponseMediaContainer) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *WatchlistResponseMediaContainer) GetLibrarySectionID() string`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *WatchlistResponseMediaContainer) GetLibrarySectionIDOk() (*string, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *WatchlistResponseMediaContainer) SetLibrarySectionID(v string)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *WatchlistResponseMediaContainer) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *WatchlistResponseMediaContainer) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *WatchlistResponseMediaContainer) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *WatchlistResponseMediaContainer) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *WatchlistResponseMediaContainer) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


