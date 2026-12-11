# LibrarySectionsFallbackResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Directory** | Pointer to [**[]LibrarySection**](LibrarySection.md) |  | [optional] 

## Methods

### NewLibrarySectionsFallbackResponseMediaContainer

`func NewLibrarySectionsFallbackResponseMediaContainer() *LibrarySectionsFallbackResponseMediaContainer`

NewLibrarySectionsFallbackResponseMediaContainer instantiates a new LibrarySectionsFallbackResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibrarySectionsFallbackResponseMediaContainerWithDefaults

`func NewLibrarySectionsFallbackResponseMediaContainerWithDefaults() *LibrarySectionsFallbackResponseMediaContainer`

NewLibrarySectionsFallbackResponseMediaContainerWithDefaults instantiates a new LibrarySectionsFallbackResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibrarySectionsFallbackResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibrarySectionsFallbackResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibrarySectionsFallbackResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibrarySectionsFallbackResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibrarySectionsFallbackResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibrarySectionsFallbackResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibrarySectionsFallbackResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibrarySectionsFallbackResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectory

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetDirectory() []LibrarySection`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibrarySectionsFallbackResponseMediaContainer) GetDirectoryOk() (*[]LibrarySection, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibrarySectionsFallbackResponseMediaContainer) SetDirectory(v []LibrarySection)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibrarySectionsFallbackResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


