# BackgroundTasksResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**TranscodeJob** | Pointer to [**[]TranscodeJob**](TranscodeJob.md) |  | [optional] 

## Methods

### NewBackgroundTasksResponseMediaContainer

`func NewBackgroundTasksResponseMediaContainer() *BackgroundTasksResponseMediaContainer`

NewBackgroundTasksResponseMediaContainer instantiates a new BackgroundTasksResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackgroundTasksResponseMediaContainerWithDefaults

`func NewBackgroundTasksResponseMediaContainerWithDefaults() *BackgroundTasksResponseMediaContainer`

NewBackgroundTasksResponseMediaContainerWithDefaults instantiates a new BackgroundTasksResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *BackgroundTasksResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *BackgroundTasksResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *BackgroundTasksResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *BackgroundTasksResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *BackgroundTasksResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *BackgroundTasksResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *BackgroundTasksResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *BackgroundTasksResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *BackgroundTasksResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *BackgroundTasksResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *BackgroundTasksResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *BackgroundTasksResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *BackgroundTasksResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *BackgroundTasksResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *BackgroundTasksResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *BackgroundTasksResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetTranscodeJob

`func (o *BackgroundTasksResponseMediaContainer) GetTranscodeJob() []TranscodeJob`

GetTranscodeJob returns the TranscodeJob field if non-nil, zero value otherwise.

### GetTranscodeJobOk

`func (o *BackgroundTasksResponseMediaContainer) GetTranscodeJobOk() (*[]TranscodeJob, bool)`

GetTranscodeJobOk returns a tuple with the TranscodeJob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeJob

`func (o *BackgroundTasksResponseMediaContainer) SetTranscodeJob(v []TranscodeJob)`

SetTranscodeJob sets TranscodeJob field to given value.

### HasTranscodeJob

`func (o *BackgroundTasksResponseMediaContainer) HasTranscodeJob() bool`

HasTranscodeJob returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


