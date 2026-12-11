# MediaContainerWithPlaylistMetadataMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Metadata** | Pointer to [**[]PlaylistMetadataItem**](PlaylistMetadataItem.md) |  | [optional] 

## Methods

### NewMediaContainerWithPlaylistMetadataMediaContainer

`func NewMediaContainerWithPlaylistMetadataMediaContainer() *MediaContainerWithPlaylistMetadataMediaContainer`

NewMediaContainerWithPlaylistMetadataMediaContainer instantiates a new MediaContainerWithPlaylistMetadataMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithPlaylistMetadataMediaContainerWithDefaults

`func NewMediaContainerWithPlaylistMetadataMediaContainerWithDefaults() *MediaContainerWithPlaylistMetadataMediaContainer`

NewMediaContainerWithPlaylistMetadataMediaContainerWithDefaults instantiates a new MediaContainerWithPlaylistMetadataMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadata

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetMetadata() []PlaylistMetadataItem`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) GetMetadataOk() (*[]PlaylistMetadataItem, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) SetMetadata(v []PlaylistMetadataItem)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MediaContainerWithPlaylistMetadataMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


