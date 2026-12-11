# AddedQueueItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | The queue item id that was added or the existing one if an item already exists in this queue with the same parameters | [optional] 
**Key** | Pointer to **string** | The key added to the queue | [optional] 

## Methods

### NewAddedQueueItem

`func NewAddedQueueItem() *AddedQueueItem`

NewAddedQueueItem instantiates a new AddedQueueItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddedQueueItemWithDefaults

`func NewAddedQueueItemWithDefaults() *AddedQueueItem`

NewAddedQueueItemWithDefaults instantiates a new AddedQueueItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AddedQueueItem) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AddedQueueItem) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AddedQueueItem) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *AddedQueueItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKey

`func (o *AddedQueueItem) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *AddedQueueItem) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *AddedQueueItem) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *AddedQueueItem) HasKey() bool`

HasKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


