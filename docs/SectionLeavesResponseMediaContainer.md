# SectionLeavesResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Directory** | Pointer to [**[]SectionLeafMetadata**](SectionLeafMetadata.md) |  | [optional] 
**Metadata** | Pointer to [**[]SectionLeafMetadata**](SectionLeafMetadata.md) |  | [optional] 
**Photo** | Pointer to [**[]SectionLeafMetadata**](SectionLeafMetadata.md) |  | [optional] 
**Video** | Pointer to [**[]SectionLeafMetadata**](SectionLeafMetadata.md) |  | [optional] 

## Methods

### NewSectionLeavesResponseMediaContainer

`func NewSectionLeavesResponseMediaContainer() *SectionLeavesResponseMediaContainer`

NewSectionLeavesResponseMediaContainer instantiates a new SectionLeavesResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSectionLeavesResponseMediaContainerWithDefaults

`func NewSectionLeavesResponseMediaContainerWithDefaults() *SectionLeavesResponseMediaContainer`

NewSectionLeavesResponseMediaContainerWithDefaults instantiates a new SectionLeavesResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *SectionLeavesResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *SectionLeavesResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *SectionLeavesResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *SectionLeavesResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *SectionLeavesResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *SectionLeavesResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *SectionLeavesResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *SectionLeavesResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *SectionLeavesResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *SectionLeavesResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *SectionLeavesResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *SectionLeavesResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *SectionLeavesResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *SectionLeavesResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *SectionLeavesResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *SectionLeavesResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectory

`func (o *SectionLeavesResponseMediaContainer) GetDirectory() []SectionLeafMetadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *SectionLeavesResponseMediaContainer) GetDirectoryOk() (*[]SectionLeafMetadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *SectionLeavesResponseMediaContainer) SetDirectory(v []SectionLeafMetadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *SectionLeavesResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetMetadata

`func (o *SectionLeavesResponseMediaContainer) GetMetadata() []SectionLeafMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *SectionLeavesResponseMediaContainer) GetMetadataOk() (*[]SectionLeafMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *SectionLeavesResponseMediaContainer) SetMetadata(v []SectionLeafMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *SectionLeavesResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetPhoto

`func (o *SectionLeavesResponseMediaContainer) GetPhoto() []SectionLeafMetadata`

GetPhoto returns the Photo field if non-nil, zero value otherwise.

### GetPhotoOk

`func (o *SectionLeavesResponseMediaContainer) GetPhotoOk() (*[]SectionLeafMetadata, bool)`

GetPhotoOk returns a tuple with the Photo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoto

`func (o *SectionLeavesResponseMediaContainer) SetPhoto(v []SectionLeafMetadata)`

SetPhoto sets Photo field to given value.

### HasPhoto

`func (o *SectionLeavesResponseMediaContainer) HasPhoto() bool`

HasPhoto returns a boolean if a field has been set.

### GetVideo

`func (o *SectionLeavesResponseMediaContainer) GetVideo() []SectionLeafMetadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *SectionLeavesResponseMediaContainer) GetVideoOk() (*[]SectionLeafMetadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *SectionLeavesResponseMediaContainer) SetVideo(v []SectionLeafMetadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *SectionLeavesResponseMediaContainer) HasVideo() bool`

HasVideo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


