# DownloadQueueItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DecisionResult** | Pointer to [**DecisionResult**](DecisionResult.md) |  | [optional] 
**Error** | Pointer to **string** | The error encountered in transcoding or decision | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**QueueId** | Pointer to **int32** |  | [optional] 
**Status** | Pointer to [**ItemStatus**](ItemStatus.md) |  | [optional] 
**Transcode** | Pointer to **map[string]interface{}** | The transcode session object which is not yet documented otherwise it&#39;d be a $ref here. | [optional] 
**TranscodeSession** | Pointer to [**TranscodeSession**](TranscodeSession.md) |  | [optional] 

## Methods

### NewDownloadQueueItem

`func NewDownloadQueueItem() *DownloadQueueItem`

NewDownloadQueueItem instantiates a new DownloadQueueItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDownloadQueueItemWithDefaults

`func NewDownloadQueueItemWithDefaults() *DownloadQueueItem`

NewDownloadQueueItemWithDefaults instantiates a new DownloadQueueItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDecisionResult

`func (o *DownloadQueueItem) GetDecisionResult() DecisionResult`

GetDecisionResult returns the DecisionResult field if non-nil, zero value otherwise.

### GetDecisionResultOk

`func (o *DownloadQueueItem) GetDecisionResultOk() (*DecisionResult, bool)`

GetDecisionResultOk returns a tuple with the DecisionResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecisionResult

`func (o *DownloadQueueItem) SetDecisionResult(v DecisionResult)`

SetDecisionResult sets DecisionResult field to given value.

### HasDecisionResult

`func (o *DownloadQueueItem) HasDecisionResult() bool`

HasDecisionResult returns a boolean if a field has been set.

### GetError

`func (o *DownloadQueueItem) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *DownloadQueueItem) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *DownloadQueueItem) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *DownloadQueueItem) HasError() bool`

HasError returns a boolean if a field has been set.

### GetId

`func (o *DownloadQueueItem) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DownloadQueueItem) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DownloadQueueItem) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *DownloadQueueItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKey

`func (o *DownloadQueueItem) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DownloadQueueItem) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DownloadQueueItem) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *DownloadQueueItem) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetQueueId

`func (o *DownloadQueueItem) GetQueueId() int32`

GetQueueId returns the QueueId field if non-nil, zero value otherwise.

### GetQueueIdOk

`func (o *DownloadQueueItem) GetQueueIdOk() (*int32, bool)`

GetQueueIdOk returns a tuple with the QueueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueId

`func (o *DownloadQueueItem) SetQueueId(v int32)`

SetQueueId sets QueueId field to given value.

### HasQueueId

`func (o *DownloadQueueItem) HasQueueId() bool`

HasQueueId returns a boolean if a field has been set.

### GetStatus

`func (o *DownloadQueueItem) GetStatus() ItemStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DownloadQueueItem) GetStatusOk() (*ItemStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DownloadQueueItem) SetStatus(v ItemStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DownloadQueueItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTranscode

`func (o *DownloadQueueItem) GetTranscode() map[string]interface{}`

GetTranscode returns the Transcode field if non-nil, zero value otherwise.

### GetTranscodeOk

`func (o *DownloadQueueItem) GetTranscodeOk() (*map[string]interface{}, bool)`

GetTranscodeOk returns a tuple with the Transcode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscode

`func (o *DownloadQueueItem) SetTranscode(v map[string]interface{})`

SetTranscode sets Transcode field to given value.

### HasTranscode

`func (o *DownloadQueueItem) HasTranscode() bool`

HasTranscode returns a boolean if a field has been set.

### GetTranscodeSession

`func (o *DownloadQueueItem) GetTranscodeSession() TranscodeSession`

GetTranscodeSession returns the TranscodeSession field if non-nil, zero value otherwise.

### GetTranscodeSessionOk

`func (o *DownloadQueueItem) GetTranscodeSessionOk() (*TranscodeSession, bool)`

GetTranscodeSessionOk returns a tuple with the TranscodeSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeSession

`func (o *DownloadQueueItem) SetTranscodeSession(v TranscodeSession)`

SetTranscodeSession sets TranscodeSession field to given value.

### HasTranscodeSession

`func (o *DownloadQueueItem) HasTranscodeSession() bool`

HasTranscodeSession returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


