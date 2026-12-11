# SettingItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The setting&#39;s identifier. | [optional] 
**Label** | Pointer to **string** | User-friendly name in the language requested. | [optional] 
**Summary** | Pointer to **string** | Description in the language requested; absent where there is nothing to add to the label. | [optional] 
**Value** | Pointer to [**SettingItemValue**](SettingItemValue.md) |  | [optional] 
**DefaultValue** | Pointer to [**SettingDefaultValue**](SettingDefaultValue.md) |  | [optional] 

## Methods

### NewSettingItem

`func NewSettingItem() *SettingItem`

NewSettingItem instantiates a new SettingItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingItemWithDefaults

`func NewSettingItemWithDefaults() *SettingItem`

NewSettingItemWithDefaults instantiates a new SettingItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SettingItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SettingItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SettingItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SettingItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLabel

`func (o *SettingItem) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *SettingItem) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *SettingItem) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *SettingItem) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetSummary

`func (o *SettingItem) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *SettingItem) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *SettingItem) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *SettingItem) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetValue

`func (o *SettingItem) GetValue() SettingItemValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *SettingItem) GetValueOk() (*SettingItemValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *SettingItem) SetValue(v SettingItemValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *SettingItem) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetDefaultValue

`func (o *SettingItem) GetDefaultValue() SettingDefaultValue`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *SettingItem) GetDefaultValueOk() (*SettingDefaultValue, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *SettingItem) SetDefaultValue(v SettingDefaultValue)`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *SettingItem) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


