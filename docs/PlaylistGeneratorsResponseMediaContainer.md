# PlaylistGeneratorsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**PlayQueueGenerator** | Pointer to [**[]PlaylistGeneratorsResponseMediaContainerAllOfPlayQueueGeneratorInner**](PlaylistGeneratorsResponseMediaContainerAllOfPlayQueueGeneratorInner.md) |  | [optional] 

## Methods

### NewPlaylistGeneratorsResponseMediaContainer

`func NewPlaylistGeneratorsResponseMediaContainer() *PlaylistGeneratorsResponseMediaContainer`

NewPlaylistGeneratorsResponseMediaContainer instantiates a new PlaylistGeneratorsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaylistGeneratorsResponseMediaContainerWithDefaults

`func NewPlaylistGeneratorsResponseMediaContainerWithDefaults() *PlaylistGeneratorsResponseMediaContainer`

NewPlaylistGeneratorsResponseMediaContainerWithDefaults instantiates a new PlaylistGeneratorsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *PlaylistGeneratorsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *PlaylistGeneratorsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *PlaylistGeneratorsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *PlaylistGeneratorsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *PlaylistGeneratorsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *PlaylistGeneratorsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *PlaylistGeneratorsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *PlaylistGeneratorsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *PlaylistGeneratorsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *PlaylistGeneratorsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *PlaylistGeneratorsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *PlaylistGeneratorsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *PlaylistGeneratorsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *PlaylistGeneratorsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *PlaylistGeneratorsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *PlaylistGeneratorsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetPlayQueueGenerator

`func (o *PlaylistGeneratorsResponseMediaContainer) GetPlayQueueGenerator() []PlaylistGeneratorsResponseMediaContainerAllOfPlayQueueGeneratorInner`

GetPlayQueueGenerator returns the PlayQueueGenerator field if non-nil, zero value otherwise.

### GetPlayQueueGeneratorOk

`func (o *PlaylistGeneratorsResponseMediaContainer) GetPlayQueueGeneratorOk() (*[]PlaylistGeneratorsResponseMediaContainerAllOfPlayQueueGeneratorInner, bool)`

GetPlayQueueGeneratorOk returns a tuple with the PlayQueueGenerator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueGenerator

`func (o *PlaylistGeneratorsResponseMediaContainer) SetPlayQueueGenerator(v []PlaylistGeneratorsResponseMediaContainerAllOfPlayQueueGeneratorInner)`

SetPlayQueueGenerator sets PlayQueueGenerator field to given value.

### HasPlayQueueGenerator

`func (o *PlaylistGeneratorsResponseMediaContainer) HasPlayQueueGenerator() bool`

HasPlayQueueGenerator returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


