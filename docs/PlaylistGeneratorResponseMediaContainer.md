# PlaylistGeneratorResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Item** | Pointer to [**[]PlaylistGeneratorResponseMediaContainerAllOfItemInner**](PlaylistGeneratorResponseMediaContainerAllOfItemInner.md) |  | [optional] 

## Methods

### NewPlaylistGeneratorResponseMediaContainer

`func NewPlaylistGeneratorResponseMediaContainer() *PlaylistGeneratorResponseMediaContainer`

NewPlaylistGeneratorResponseMediaContainer instantiates a new PlaylistGeneratorResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaylistGeneratorResponseMediaContainerWithDefaults

`func NewPlaylistGeneratorResponseMediaContainerWithDefaults() *PlaylistGeneratorResponseMediaContainer`

NewPlaylistGeneratorResponseMediaContainerWithDefaults instantiates a new PlaylistGeneratorResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *PlaylistGeneratorResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *PlaylistGeneratorResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *PlaylistGeneratorResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *PlaylistGeneratorResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *PlaylistGeneratorResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *PlaylistGeneratorResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *PlaylistGeneratorResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *PlaylistGeneratorResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *PlaylistGeneratorResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *PlaylistGeneratorResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *PlaylistGeneratorResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *PlaylistGeneratorResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *PlaylistGeneratorResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *PlaylistGeneratorResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *PlaylistGeneratorResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *PlaylistGeneratorResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetItem

`func (o *PlaylistGeneratorResponseMediaContainer) GetItem() []PlaylistGeneratorResponseMediaContainerAllOfItemInner`

GetItem returns the Item field if non-nil, zero value otherwise.

### GetItemOk

`func (o *PlaylistGeneratorResponseMediaContainer) GetItemOk() (*[]PlaylistGeneratorResponseMediaContainerAllOfItemInner, bool)`

GetItemOk returns a tuple with the Item field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItem

`func (o *PlaylistGeneratorResponseMediaContainer) SetItem(v []PlaylistGeneratorResponseMediaContainerAllOfItemInner)`

SetItem sets Item field to given value.

### HasItem

`func (o *PlaylistGeneratorResponseMediaContainer) HasItem() bool`

HasItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


