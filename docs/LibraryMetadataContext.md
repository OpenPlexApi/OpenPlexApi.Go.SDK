# LibraryMetadataContext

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

## Methods

### NewLibraryMetadataContext

`func NewLibraryMetadataContext() *LibraryMetadataContext`

NewLibraryMetadataContext instantiates a new LibraryMetadataContext object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibraryMetadataContextWithDefaults

`func NewLibraryMetadataContextWithDefaults() *LibraryMetadataContext`

NewLibraryMetadataContextWithDefaults instantiates a new LibraryMetadataContext object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibraryMetadataContext) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibraryMetadataContext) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibraryMetadataContext) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibraryMetadataContext) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibraryMetadataContext) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibraryMetadataContext) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibraryMetadataContext) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibraryMetadataContext) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibraryMetadataContext) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibraryMetadataContext) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibraryMetadataContext) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibraryMetadataContext) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibraryMetadataContext) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibraryMetadataContext) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibraryMetadataContext) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibraryMetadataContext) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *LibraryMetadataContext) GetLibrarySectionID() int32`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *LibraryMetadataContext) GetLibrarySectionIDOk() (*int32, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *LibraryMetadataContext) SetLibrarySectionID(v int32)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *LibraryMetadataContext) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *LibraryMetadataContext) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *LibraryMetadataContext) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *LibraryMetadataContext) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *LibraryMetadataContext) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.

### GetLibrarySectionUUID

`func (o *LibraryMetadataContext) GetLibrarySectionUUID() string`

GetLibrarySectionUUID returns the LibrarySectionUUID field if non-nil, zero value otherwise.

### GetLibrarySectionUUIDOk

`func (o *LibraryMetadataContext) GetLibrarySectionUUIDOk() (*string, bool)`

GetLibrarySectionUUIDOk returns a tuple with the LibrarySectionUUID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionUUID

`func (o *LibraryMetadataContext) SetLibrarySectionUUID(v string)`

SetLibrarySectionUUID sets LibrarySectionUUID field to given value.

### HasLibrarySectionUUID

`func (o *LibraryMetadataContext) HasLibrarySectionUUID() bool`

HasLibrarySectionUUID returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


