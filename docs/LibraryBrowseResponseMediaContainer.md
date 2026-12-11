# LibraryBrowseResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Directory** | Pointer to [**[]Metadata**](Metadata.md) | Navigation folders or metadata items returned under the Directory element. | [optional] 
**Metadata** | Pointer to [**[]Metadata**](Metadata.md) |  | [optional] 
**Photo** | Pointer to [**[]Metadata**](Metadata.md) | Photo items returned under the Photo element. | [optional] 
**Video** | Pointer to [**[]Metadata**](Metadata.md) | Video items, including photo-library clips, returned under the Video element. | [optional] 
**Meta** | Pointer to [**ResultMeta**](ResultMeta.md) |  | [optional] 

## Methods

### NewLibraryBrowseResponseMediaContainer

`func NewLibraryBrowseResponseMediaContainer() *LibraryBrowseResponseMediaContainer`

NewLibraryBrowseResponseMediaContainer instantiates a new LibraryBrowseResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibraryBrowseResponseMediaContainerWithDefaults

`func NewLibraryBrowseResponseMediaContainerWithDefaults() *LibraryBrowseResponseMediaContainer`

NewLibraryBrowseResponseMediaContainerWithDefaults instantiates a new LibraryBrowseResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibraryBrowseResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibraryBrowseResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibraryBrowseResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibraryBrowseResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibraryBrowseResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibraryBrowseResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibraryBrowseResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibraryBrowseResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibraryBrowseResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibraryBrowseResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibraryBrowseResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibraryBrowseResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibraryBrowseResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibraryBrowseResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibraryBrowseResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibraryBrowseResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectory

`func (o *LibraryBrowseResponseMediaContainer) GetDirectory() []Metadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibraryBrowseResponseMediaContainer) GetDirectoryOk() (*[]Metadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibraryBrowseResponseMediaContainer) SetDirectory(v []Metadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibraryBrowseResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetMetadata

`func (o *LibraryBrowseResponseMediaContainer) GetMetadata() []Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *LibraryBrowseResponseMediaContainer) GetMetadataOk() (*[]Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *LibraryBrowseResponseMediaContainer) SetMetadata(v []Metadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *LibraryBrowseResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetPhoto

`func (o *LibraryBrowseResponseMediaContainer) GetPhoto() []Metadata`

GetPhoto returns the Photo field if non-nil, zero value otherwise.

### GetPhotoOk

`func (o *LibraryBrowseResponseMediaContainer) GetPhotoOk() (*[]Metadata, bool)`

GetPhotoOk returns a tuple with the Photo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoto

`func (o *LibraryBrowseResponseMediaContainer) SetPhoto(v []Metadata)`

SetPhoto sets Photo field to given value.

### HasPhoto

`func (o *LibraryBrowseResponseMediaContainer) HasPhoto() bool`

HasPhoto returns a boolean if a field has been set.

### GetVideo

`func (o *LibraryBrowseResponseMediaContainer) GetVideo() []Metadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *LibraryBrowseResponseMediaContainer) GetVideoOk() (*[]Metadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *LibraryBrowseResponseMediaContainer) SetVideo(v []Metadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *LibraryBrowseResponseMediaContainer) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetMeta

`func (o *LibraryBrowseResponseMediaContainer) GetMeta() ResultMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *LibraryBrowseResponseMediaContainer) GetMetaOk() (*ResultMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *LibraryBrowseResponseMediaContainer) SetMeta(v ResultMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *LibraryBrowseResponseMediaContainer) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


