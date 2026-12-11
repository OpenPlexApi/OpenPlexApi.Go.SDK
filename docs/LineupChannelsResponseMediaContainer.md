# LineupChannelsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Lineup** | Pointer to [**[]LineupChannelsResponseMediaContainerAllOfLineupInner**](LineupChannelsResponseMediaContainerAllOfLineupInner.md) |  | [optional] 

## Methods

### NewLineupChannelsResponseMediaContainer

`func NewLineupChannelsResponseMediaContainer() *LineupChannelsResponseMediaContainer`

NewLineupChannelsResponseMediaContainer instantiates a new LineupChannelsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLineupChannelsResponseMediaContainerWithDefaults

`func NewLineupChannelsResponseMediaContainerWithDefaults() *LineupChannelsResponseMediaContainer`

NewLineupChannelsResponseMediaContainerWithDefaults instantiates a new LineupChannelsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LineupChannelsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LineupChannelsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LineupChannelsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LineupChannelsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LineupChannelsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LineupChannelsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LineupChannelsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LineupChannelsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LineupChannelsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LineupChannelsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LineupChannelsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LineupChannelsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LineupChannelsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LineupChannelsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LineupChannelsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LineupChannelsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetLineup

`func (o *LineupChannelsResponseMediaContainer) GetLineup() []LineupChannelsResponseMediaContainerAllOfLineupInner`

GetLineup returns the Lineup field if non-nil, zero value otherwise.

### GetLineupOk

`func (o *LineupChannelsResponseMediaContainer) GetLineupOk() (*[]LineupChannelsResponseMediaContainerAllOfLineupInner, bool)`

GetLineupOk returns a tuple with the Lineup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineup

`func (o *LineupChannelsResponseMediaContainer) SetLineup(v []LineupChannelsResponseMediaContainerAllOfLineupInner)`

SetLineup sets Lineup field to given value.

### HasLineup

`func (o *LineupChannelsResponseMediaContainer) HasLineup() bool`

HasLineup returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


