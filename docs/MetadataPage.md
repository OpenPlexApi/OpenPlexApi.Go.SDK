# MetadataPage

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

## Methods

### NewMetadataPage

`func NewMetadataPage() *MetadataPage`

NewMetadataPage instantiates a new MetadataPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataPageWithDefaults

`func NewMetadataPageWithDefaults() *MetadataPage`

NewMetadataPageWithDefaults instantiates a new MetadataPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MetadataPage) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MetadataPage) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MetadataPage) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MetadataPage) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MetadataPage) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MetadataPage) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MetadataPage) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MetadataPage) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MetadataPage) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MetadataPage) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MetadataPage) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MetadataPage) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MetadataPage) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MetadataPage) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MetadataPage) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MetadataPage) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectory

`func (o *MetadataPage) GetDirectory() []Metadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *MetadataPage) GetDirectoryOk() (*[]Metadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *MetadataPage) SetDirectory(v []Metadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *MetadataPage) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetMetadata

`func (o *MetadataPage) GetMetadata() []Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MetadataPage) GetMetadataOk() (*[]Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MetadataPage) SetMetadata(v []Metadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MetadataPage) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetPhoto

`func (o *MetadataPage) GetPhoto() []Metadata`

GetPhoto returns the Photo field if non-nil, zero value otherwise.

### GetPhotoOk

`func (o *MetadataPage) GetPhotoOk() (*[]Metadata, bool)`

GetPhotoOk returns a tuple with the Photo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoto

`func (o *MetadataPage) SetPhoto(v []Metadata)`

SetPhoto sets Photo field to given value.

### HasPhoto

`func (o *MetadataPage) HasPhoto() bool`

HasPhoto returns a boolean if a field has been set.

### GetVideo

`func (o *MetadataPage) GetVideo() []Metadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *MetadataPage) GetVideoOk() (*[]Metadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *MetadataPage) SetVideo(v []Metadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *MetadataPage) HasVideo() bool`

HasVideo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


