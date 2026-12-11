# MediaContainerWithDirectoryMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Directory** | Pointer to [**[]Directory**](Directory.md) |  | [optional] 

## Methods

### NewMediaContainerWithDirectoryMediaContainer

`func NewMediaContainerWithDirectoryMediaContainer() *MediaContainerWithDirectoryMediaContainer`

NewMediaContainerWithDirectoryMediaContainer instantiates a new MediaContainerWithDirectoryMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithDirectoryMediaContainerWithDefaults

`func NewMediaContainerWithDirectoryMediaContainerWithDefaults() *MediaContainerWithDirectoryMediaContainer`

NewMediaContainerWithDirectoryMediaContainerWithDefaults instantiates a new MediaContainerWithDirectoryMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithDirectoryMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithDirectoryMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithDirectoryMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithDirectoryMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithDirectoryMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithDirectoryMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithDirectoryMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithDirectoryMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithDirectoryMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithDirectoryMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithDirectoryMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithDirectoryMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithDirectoryMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithDirectoryMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithDirectoryMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithDirectoryMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectory

`func (o *MediaContainerWithDirectoryMediaContainer) GetDirectory() []Directory`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *MediaContainerWithDirectoryMediaContainer) GetDirectoryOk() (*[]Directory, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *MediaContainerWithDirectoryMediaContainer) SetDirectory(v []Directory)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *MediaContainerWithDirectoryMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


