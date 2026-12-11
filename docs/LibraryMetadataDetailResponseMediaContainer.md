# LibraryMetadataDetailResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**LibrarySectionID** | Pointer to **int32** | Numeric identifier of the library section containing these items. | [optional] 
**LibrarySectionTitle** | Pointer to **string** | Display title of the library section. | [optional] 
**LibrarySectionUUID** | Pointer to **string** | UUID identifying the library section. | [optional] 
**Metadata** | Pointer to [**[]DetailMetadata**](DetailMetadata.md) |  | [optional] 
**Directory** | Pointer to [**[]DetailMetadata**](DetailMetadata.md) |  | [optional] 
**Photo** | Pointer to [**[]DetailMetadata**](DetailMetadata.md) |  | [optional] 
**Video** | Pointer to [**[]DetailMetadata**](DetailMetadata.md) |  | [optional] 

## Methods

### NewLibraryMetadataDetailResponseMediaContainer

`func NewLibraryMetadataDetailResponseMediaContainer() *LibraryMetadataDetailResponseMediaContainer`

NewLibraryMetadataDetailResponseMediaContainer instantiates a new LibraryMetadataDetailResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibraryMetadataDetailResponseMediaContainerWithDefaults

`func NewLibraryMetadataDetailResponseMediaContainerWithDefaults() *LibraryMetadataDetailResponseMediaContainer`

NewLibraryMetadataDetailResponseMediaContainerWithDefaults instantiates a new LibraryMetadataDetailResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibraryMetadataDetailResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibraryMetadataDetailResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibraryMetadataDetailResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibraryMetadataDetailResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibraryMetadataDetailResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibraryMetadataDetailResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibraryMetadataDetailResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibraryMetadataDetailResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibraryMetadataDetailResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibraryMetadataDetailResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibraryMetadataDetailResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibraryMetadataDetailResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *LibraryMetadataDetailResponseMediaContainer) GetLibrarySectionID() int32`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetLibrarySectionIDOk() (*int32, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *LibraryMetadataDetailResponseMediaContainer) SetLibrarySectionID(v int32)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *LibraryMetadataDetailResponseMediaContainer) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *LibraryMetadataDetailResponseMediaContainer) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *LibraryMetadataDetailResponseMediaContainer) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *LibraryMetadataDetailResponseMediaContainer) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.

### GetLibrarySectionUUID

`func (o *LibraryMetadataDetailResponseMediaContainer) GetLibrarySectionUUID() string`

GetLibrarySectionUUID returns the LibrarySectionUUID field if non-nil, zero value otherwise.

### GetLibrarySectionUUIDOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetLibrarySectionUUIDOk() (*string, bool)`

GetLibrarySectionUUIDOk returns a tuple with the LibrarySectionUUID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionUUID

`func (o *LibraryMetadataDetailResponseMediaContainer) SetLibrarySectionUUID(v string)`

SetLibrarySectionUUID sets LibrarySectionUUID field to given value.

### HasLibrarySectionUUID

`func (o *LibraryMetadataDetailResponseMediaContainer) HasLibrarySectionUUID() bool`

HasLibrarySectionUUID returns a boolean if a field has been set.

### GetMetadata

`func (o *LibraryMetadataDetailResponseMediaContainer) GetMetadata() []DetailMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetMetadataOk() (*[]DetailMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *LibraryMetadataDetailResponseMediaContainer) SetMetadata(v []DetailMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *LibraryMetadataDetailResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetDirectory

`func (o *LibraryMetadataDetailResponseMediaContainer) GetDirectory() []DetailMetadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetDirectoryOk() (*[]DetailMetadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibraryMetadataDetailResponseMediaContainer) SetDirectory(v []DetailMetadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibraryMetadataDetailResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetPhoto

`func (o *LibraryMetadataDetailResponseMediaContainer) GetPhoto() []DetailMetadata`

GetPhoto returns the Photo field if non-nil, zero value otherwise.

### GetPhotoOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetPhotoOk() (*[]DetailMetadata, bool)`

GetPhotoOk returns a tuple with the Photo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoto

`func (o *LibraryMetadataDetailResponseMediaContainer) SetPhoto(v []DetailMetadata)`

SetPhoto sets Photo field to given value.

### HasPhoto

`func (o *LibraryMetadataDetailResponseMediaContainer) HasPhoto() bool`

HasPhoto returns a boolean if a field has been set.

### GetVideo

`func (o *LibraryMetadataDetailResponseMediaContainer) GetVideo() []DetailMetadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *LibraryMetadataDetailResponseMediaContainer) GetVideoOk() (*[]DetailMetadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *LibraryMetadataDetailResponseMediaContainer) SetVideo(v []DetailMetadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *LibraryMetadataDetailResponseMediaContainer) HasVideo() bool`

HasVideo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


