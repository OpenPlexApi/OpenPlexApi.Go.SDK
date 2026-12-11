# DownloadQueue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** |  | [optional] 
**ItemCount** | Pointer to **int32** |  | [optional] 
**Status** | Pointer to [**QueueStatus**](QueueStatus.md) |  | [optional] 

## Methods

### NewDownloadQueue

`func NewDownloadQueue() *DownloadQueue`

NewDownloadQueue instantiates a new DownloadQueue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDownloadQueueWithDefaults

`func NewDownloadQueueWithDefaults() *DownloadQueue`

NewDownloadQueueWithDefaults instantiates a new DownloadQueue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DownloadQueue) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DownloadQueue) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DownloadQueue) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *DownloadQueue) HasId() bool`

HasId returns a boolean if a field has been set.

### GetItemCount

`func (o *DownloadQueue) GetItemCount() int32`

GetItemCount returns the ItemCount field if non-nil, zero value otherwise.

### GetItemCountOk

`func (o *DownloadQueue) GetItemCountOk() (*int32, bool)`

GetItemCountOk returns a tuple with the ItemCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemCount

`func (o *DownloadQueue) SetItemCount(v int32)`

SetItemCount sets ItemCount field to given value.

### HasItemCount

`func (o *DownloadQueue) HasItemCount() bool`

HasItemCount returns a boolean if a field has been set.

### GetStatus

`func (o *DownloadQueue) GetStatus() QueueStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DownloadQueue) GetStatusOk() (*QueueStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DownloadQueue) SetStatus(v QueueStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DownloadQueue) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


