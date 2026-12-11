# MediaContainerWithArtworkMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Metadata** | Pointer to [**[]ArtworkEntry**](ArtworkEntry.md) |  | [optional] 

## Methods

### NewMediaContainerWithArtworkMediaContainer

`func NewMediaContainerWithArtworkMediaContainer() *MediaContainerWithArtworkMediaContainer`

NewMediaContainerWithArtworkMediaContainer instantiates a new MediaContainerWithArtworkMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithArtworkMediaContainerWithDefaults

`func NewMediaContainerWithArtworkMediaContainerWithDefaults() *MediaContainerWithArtworkMediaContainer`

NewMediaContainerWithArtworkMediaContainerWithDefaults instantiates a new MediaContainerWithArtworkMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithArtworkMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithArtworkMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithArtworkMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithArtworkMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithArtworkMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithArtworkMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithArtworkMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithArtworkMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithArtworkMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithArtworkMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithArtworkMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithArtworkMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithArtworkMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithArtworkMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithArtworkMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithArtworkMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadata

`func (o *MediaContainerWithArtworkMediaContainer) GetMetadata() []ArtworkEntry`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MediaContainerWithArtworkMediaContainer) GetMetadataOk() (*[]ArtworkEntry, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MediaContainerWithArtworkMediaContainer) SetMetadata(v []ArtworkEntry)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MediaContainerWithArtworkMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


