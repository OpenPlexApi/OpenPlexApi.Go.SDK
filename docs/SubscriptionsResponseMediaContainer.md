# SubscriptionsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MediaSubscription** | Pointer to [**[]MediaSubscription**](MediaSubscription.md) |  | [optional] 

## Methods

### NewSubscriptionsResponseMediaContainer

`func NewSubscriptionsResponseMediaContainer() *SubscriptionsResponseMediaContainer`

NewSubscriptionsResponseMediaContainer instantiates a new SubscriptionsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubscriptionsResponseMediaContainerWithDefaults

`func NewSubscriptionsResponseMediaContainerWithDefaults() *SubscriptionsResponseMediaContainer`

NewSubscriptionsResponseMediaContainerWithDefaults instantiates a new SubscriptionsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *SubscriptionsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *SubscriptionsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *SubscriptionsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *SubscriptionsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *SubscriptionsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *SubscriptionsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *SubscriptionsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *SubscriptionsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *SubscriptionsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *SubscriptionsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *SubscriptionsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *SubscriptionsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *SubscriptionsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *SubscriptionsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *SubscriptionsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *SubscriptionsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMediaSubscription

`func (o *SubscriptionsResponseMediaContainer) GetMediaSubscription() []MediaSubscription`

GetMediaSubscription returns the MediaSubscription field if non-nil, zero value otherwise.

### GetMediaSubscriptionOk

`func (o *SubscriptionsResponseMediaContainer) GetMediaSubscriptionOk() (*[]MediaSubscription, bool)`

GetMediaSubscriptionOk returns a tuple with the MediaSubscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaSubscription

`func (o *SubscriptionsResponseMediaContainer) SetMediaSubscription(v []MediaSubscription)`

SetMediaSubscription sets MediaSubscription field to given value.

### HasMediaSubscription

`func (o *SubscriptionsResponseMediaContainer) HasMediaSubscription() bool`

HasMediaSubscription returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


