# MediaContainerWithLineupMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Lineup** | Pointer to [**[]Lineup**](Lineup.md) |  | [optional] 
**Uuid** | Pointer to **string** | The UUID of this set lineups | [optional] 

## Methods

### NewMediaContainerWithLineupMediaContainer

`func NewMediaContainerWithLineupMediaContainer() *MediaContainerWithLineupMediaContainer`

NewMediaContainerWithLineupMediaContainer instantiates a new MediaContainerWithLineupMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithLineupMediaContainerWithDefaults

`func NewMediaContainerWithLineupMediaContainerWithDefaults() *MediaContainerWithLineupMediaContainer`

NewMediaContainerWithLineupMediaContainerWithDefaults instantiates a new MediaContainerWithLineupMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithLineupMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithLineupMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithLineupMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithLineupMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithLineupMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithLineupMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithLineupMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithLineupMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithLineupMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithLineupMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithLineupMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithLineupMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithLineupMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithLineupMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithLineupMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithLineupMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetLineup

`func (o *MediaContainerWithLineupMediaContainer) GetLineup() []Lineup`

GetLineup returns the Lineup field if non-nil, zero value otherwise.

### GetLineupOk

`func (o *MediaContainerWithLineupMediaContainer) GetLineupOk() (*[]Lineup, bool)`

GetLineupOk returns a tuple with the Lineup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineup

`func (o *MediaContainerWithLineupMediaContainer) SetLineup(v []Lineup)`

SetLineup sets Lineup field to given value.

### HasLineup

`func (o *MediaContainerWithLineupMediaContainer) HasLineup() bool`

HasLineup returns a boolean if a field has been set.

### GetUuid

`func (o *MediaContainerWithLineupMediaContainer) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *MediaContainerWithLineupMediaContainer) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *MediaContainerWithLineupMediaContainer) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *MediaContainerWithLineupMediaContainer) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


