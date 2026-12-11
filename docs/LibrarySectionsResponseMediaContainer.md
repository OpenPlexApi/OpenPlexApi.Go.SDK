# LibrarySectionsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**AllowSync** | Pointer to [**AllowSync**](AllowSync.md) |  | [optional] 
**Directory** | Pointer to [**[]LibrarySection**](LibrarySection.md) |  | [optional] 
**Title1** | Pointer to **string** | Typically just \&quot;Plex Library\&quot; | [optional] 

## Methods

### NewLibrarySectionsResponseMediaContainer

`func NewLibrarySectionsResponseMediaContainer() *LibrarySectionsResponseMediaContainer`

NewLibrarySectionsResponseMediaContainer instantiates a new LibrarySectionsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibrarySectionsResponseMediaContainerWithDefaults

`func NewLibrarySectionsResponseMediaContainerWithDefaults() *LibrarySectionsResponseMediaContainer`

NewLibrarySectionsResponseMediaContainerWithDefaults instantiates a new LibrarySectionsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibrarySectionsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibrarySectionsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibrarySectionsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibrarySectionsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibrarySectionsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibrarySectionsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibrarySectionsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibrarySectionsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibrarySectionsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibrarySectionsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibrarySectionsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibrarySectionsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibrarySectionsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibrarySectionsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibrarySectionsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibrarySectionsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowSync

`func (o *LibrarySectionsResponseMediaContainer) GetAllowSync() AllowSync`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *LibrarySectionsResponseMediaContainer) GetAllowSyncOk() (*AllowSync, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *LibrarySectionsResponseMediaContainer) SetAllowSync(v AllowSync)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *LibrarySectionsResponseMediaContainer) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetDirectory

`func (o *LibrarySectionsResponseMediaContainer) GetDirectory() []LibrarySection`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibrarySectionsResponseMediaContainer) GetDirectoryOk() (*[]LibrarySection, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibrarySectionsResponseMediaContainer) SetDirectory(v []LibrarySection)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibrarySectionsResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetTitle1

`func (o *LibrarySectionsResponseMediaContainer) GetTitle1() string`

GetTitle1 returns the Title1 field if non-nil, zero value otherwise.

### GetTitle1Ok

`func (o *LibrarySectionsResponseMediaContainer) GetTitle1Ok() (*string, bool)`

GetTitle1Ok returns a tuple with the Title1 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle1

`func (o *LibrarySectionsResponseMediaContainer) SetTitle1(v string)`

SetTitle1 sets Title1 field to given value.

### HasTitle1

`func (o *LibrarySectionsResponseMediaContainer) HasTitle1() bool`

HasTitle1 returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


