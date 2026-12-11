# SubscriptionTemplateResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**SubscriptionTemplate** | Pointer to [**[]SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInner**](SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInner.md) |  | [optional] 

## Methods

### NewSubscriptionTemplateResponseMediaContainer

`func NewSubscriptionTemplateResponseMediaContainer() *SubscriptionTemplateResponseMediaContainer`

NewSubscriptionTemplateResponseMediaContainer instantiates a new SubscriptionTemplateResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubscriptionTemplateResponseMediaContainerWithDefaults

`func NewSubscriptionTemplateResponseMediaContainerWithDefaults() *SubscriptionTemplateResponseMediaContainer`

NewSubscriptionTemplateResponseMediaContainerWithDefaults instantiates a new SubscriptionTemplateResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *SubscriptionTemplateResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *SubscriptionTemplateResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *SubscriptionTemplateResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *SubscriptionTemplateResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *SubscriptionTemplateResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *SubscriptionTemplateResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *SubscriptionTemplateResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *SubscriptionTemplateResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *SubscriptionTemplateResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *SubscriptionTemplateResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *SubscriptionTemplateResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *SubscriptionTemplateResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *SubscriptionTemplateResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *SubscriptionTemplateResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *SubscriptionTemplateResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *SubscriptionTemplateResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetSubscriptionTemplate

`func (o *SubscriptionTemplateResponseMediaContainer) GetSubscriptionTemplate() []SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInner`

GetSubscriptionTemplate returns the SubscriptionTemplate field if non-nil, zero value otherwise.

### GetSubscriptionTemplateOk

`func (o *SubscriptionTemplateResponseMediaContainer) GetSubscriptionTemplateOk() (*[]SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInner, bool)`

GetSubscriptionTemplateOk returns a tuple with the SubscriptionTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionTemplate

`func (o *SubscriptionTemplateResponseMediaContainer) SetSubscriptionTemplate(v []SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInner)`

SetSubscriptionTemplate sets SubscriptionTemplate field to given value.

### HasSubscriptionTemplate

`func (o *SubscriptionTemplateResponseMediaContainer) HasSubscriptionTemplate() bool`

HasSubscriptionTemplate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


