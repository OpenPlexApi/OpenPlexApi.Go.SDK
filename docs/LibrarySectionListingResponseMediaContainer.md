# LibrarySectionListingResponseMediaContainer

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
**Metadata** | Pointer to [**[]ListedMetadata**](ListedMetadata.md) |  | [optional] 
**Directory** | Pointer to [**[]ListedMetadata**](ListedMetadata.md) |  | [optional] 
**Photo** | Pointer to [**[]ListedMetadata**](ListedMetadata.md) |  | [optional] 
**Video** | Pointer to [**[]ListedMetadata**](ListedMetadata.md) |  | [optional] 
**Meta** | Pointer to [**ResultMeta**](ResultMeta.md) |  | [optional] 
**ViewGroup** | Pointer to **string** | The view group for this listing. | [optional] 

## Methods

### NewLibrarySectionListingResponseMediaContainer

`func NewLibrarySectionListingResponseMediaContainer() *LibrarySectionListingResponseMediaContainer`

NewLibrarySectionListingResponseMediaContainer instantiates a new LibrarySectionListingResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibrarySectionListingResponseMediaContainerWithDefaults

`func NewLibrarySectionListingResponseMediaContainerWithDefaults() *LibrarySectionListingResponseMediaContainer`

NewLibrarySectionListingResponseMediaContainerWithDefaults instantiates a new LibrarySectionListingResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibrarySectionListingResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibrarySectionListingResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibrarySectionListingResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibrarySectionListingResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibrarySectionListingResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibrarySectionListingResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibrarySectionListingResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibrarySectionListingResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibrarySectionListingResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibrarySectionListingResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibrarySectionListingResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibrarySectionListingResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibrarySectionListingResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibrarySectionListingResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibrarySectionListingResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibrarySectionListingResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *LibrarySectionListingResponseMediaContainer) GetLibrarySectionID() int32`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *LibrarySectionListingResponseMediaContainer) GetLibrarySectionIDOk() (*int32, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *LibrarySectionListingResponseMediaContainer) SetLibrarySectionID(v int32)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *LibrarySectionListingResponseMediaContainer) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *LibrarySectionListingResponseMediaContainer) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *LibrarySectionListingResponseMediaContainer) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *LibrarySectionListingResponseMediaContainer) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *LibrarySectionListingResponseMediaContainer) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.

### GetLibrarySectionUUID

`func (o *LibrarySectionListingResponseMediaContainer) GetLibrarySectionUUID() string`

GetLibrarySectionUUID returns the LibrarySectionUUID field if non-nil, zero value otherwise.

### GetLibrarySectionUUIDOk

`func (o *LibrarySectionListingResponseMediaContainer) GetLibrarySectionUUIDOk() (*string, bool)`

GetLibrarySectionUUIDOk returns a tuple with the LibrarySectionUUID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionUUID

`func (o *LibrarySectionListingResponseMediaContainer) SetLibrarySectionUUID(v string)`

SetLibrarySectionUUID sets LibrarySectionUUID field to given value.

### HasLibrarySectionUUID

`func (o *LibrarySectionListingResponseMediaContainer) HasLibrarySectionUUID() bool`

HasLibrarySectionUUID returns a boolean if a field has been set.

### GetMetadata

`func (o *LibrarySectionListingResponseMediaContainer) GetMetadata() []ListedMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *LibrarySectionListingResponseMediaContainer) GetMetadataOk() (*[]ListedMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *LibrarySectionListingResponseMediaContainer) SetMetadata(v []ListedMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *LibrarySectionListingResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetDirectory

`func (o *LibrarySectionListingResponseMediaContainer) GetDirectory() []ListedMetadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibrarySectionListingResponseMediaContainer) GetDirectoryOk() (*[]ListedMetadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibrarySectionListingResponseMediaContainer) SetDirectory(v []ListedMetadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibrarySectionListingResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetPhoto

`func (o *LibrarySectionListingResponseMediaContainer) GetPhoto() []ListedMetadata`

GetPhoto returns the Photo field if non-nil, zero value otherwise.

### GetPhotoOk

`func (o *LibrarySectionListingResponseMediaContainer) GetPhotoOk() (*[]ListedMetadata, bool)`

GetPhotoOk returns a tuple with the Photo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoto

`func (o *LibrarySectionListingResponseMediaContainer) SetPhoto(v []ListedMetadata)`

SetPhoto sets Photo field to given value.

### HasPhoto

`func (o *LibrarySectionListingResponseMediaContainer) HasPhoto() bool`

HasPhoto returns a boolean if a field has been set.

### GetVideo

`func (o *LibrarySectionListingResponseMediaContainer) GetVideo() []ListedMetadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *LibrarySectionListingResponseMediaContainer) GetVideoOk() (*[]ListedMetadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *LibrarySectionListingResponseMediaContainer) SetVideo(v []ListedMetadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *LibrarySectionListingResponseMediaContainer) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetMeta

`func (o *LibrarySectionListingResponseMediaContainer) GetMeta() ResultMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *LibrarySectionListingResponseMediaContainer) GetMetaOk() (*ResultMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *LibrarySectionListingResponseMediaContainer) SetMeta(v ResultMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *LibrarySectionListingResponseMediaContainer) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetViewGroup

`func (o *LibrarySectionListingResponseMediaContainer) GetViewGroup() string`

GetViewGroup returns the ViewGroup field if non-nil, zero value otherwise.

### GetViewGroupOk

`func (o *LibrarySectionListingResponseMediaContainer) GetViewGroupOk() (*string, bool)`

GetViewGroupOk returns a tuple with the ViewGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewGroup

`func (o *LibrarySectionListingResponseMediaContainer) SetViewGroup(v string)`

SetViewGroup sets ViewGroup field to given value.

### HasViewGroup

`func (o *LibrarySectionListingResponseMediaContainer) HasViewGroup() bool`

HasViewGroup returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


