# StreamLevelsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Level** | Pointer to [**[]Level**](Level.md) |  | [optional] 
**TotalSamples** | Pointer to **string** | The total number of samples (as a string) | [optional] 

## Methods

### NewStreamLevelsResponseMediaContainer

`func NewStreamLevelsResponseMediaContainer() *StreamLevelsResponseMediaContainer`

NewStreamLevelsResponseMediaContainer instantiates a new StreamLevelsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamLevelsResponseMediaContainerWithDefaults

`func NewStreamLevelsResponseMediaContainerWithDefaults() *StreamLevelsResponseMediaContainer`

NewStreamLevelsResponseMediaContainerWithDefaults instantiates a new StreamLevelsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *StreamLevelsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *StreamLevelsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *StreamLevelsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *StreamLevelsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *StreamLevelsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *StreamLevelsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *StreamLevelsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *StreamLevelsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *StreamLevelsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *StreamLevelsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *StreamLevelsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *StreamLevelsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *StreamLevelsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *StreamLevelsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *StreamLevelsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *StreamLevelsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetLevel

`func (o *StreamLevelsResponseMediaContainer) GetLevel() []Level`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *StreamLevelsResponseMediaContainer) GetLevelOk() (*[]Level, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *StreamLevelsResponseMediaContainer) SetLevel(v []Level)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *StreamLevelsResponseMediaContainer) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetTotalSamples

`func (o *StreamLevelsResponseMediaContainer) GetTotalSamples() string`

GetTotalSamples returns the TotalSamples field if non-nil, zero value otherwise.

### GetTotalSamplesOk

`func (o *StreamLevelsResponseMediaContainer) GetTotalSamplesOk() (*string, bool)`

GetTotalSamplesOk returns a tuple with the TotalSamples field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSamples

`func (o *StreamLevelsResponseMediaContainer) SetTotalSamples(v string)`

SetTotalSamples sets TotalSamples field to given value.

### HasTotalSamples

`func (o *StreamLevelsResponseMediaContainer) HasTotalSamples() bool`

HasTotalSamples returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


