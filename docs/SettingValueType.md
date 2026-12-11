# SettingValueType

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Value** | Pointer to **string** | A value within the corresponding metadata enumeration. | [optional] 
**ElementType** | Pointer to [**[]SettingValue**](SettingValue.md) |  | [optional] 
**RangeElementType** | Pointer to [**[]SettingValue**](SettingValue.md) |  | [optional] 

## Methods

### NewSettingValueType

`func NewSettingValueType() *SettingValueType`

NewSettingValueType instantiates a new SettingValueType object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingValueTypeWithDefaults

`func NewSettingValueTypeWithDefaults() *SettingValueType`

NewSettingValueTypeWithDefaults instantiates a new SettingValueType object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValue

`func (o *SettingValueType) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *SettingValueType) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *SettingValueType) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *SettingValueType) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetElementType

`func (o *SettingValueType) GetElementType() []SettingValue`

GetElementType returns the ElementType field if non-nil, zero value otherwise.

### GetElementTypeOk

`func (o *SettingValueType) GetElementTypeOk() (*[]SettingValue, bool)`

GetElementTypeOk returns a tuple with the ElementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElementType

`func (o *SettingValueType) SetElementType(v []SettingValue)`

SetElementType sets ElementType field to given value.

### HasElementType

`func (o *SettingValueType) HasElementType() bool`

HasElementType returns a boolean if a field has been set.

### GetRangeElementType

`func (o *SettingValueType) GetRangeElementType() []SettingValue`

GetRangeElementType returns the RangeElementType field if non-nil, zero value otherwise.

### GetRangeElementTypeOk

`func (o *SettingValueType) GetRangeElementTypeOk() (*[]SettingValue, bool)`

GetRangeElementTypeOk returns a tuple with the RangeElementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRangeElementType

`func (o *SettingValueType) SetRangeElementType(v []SettingValue)`

SetRangeElementType sets RangeElementType field to given value.

### HasRangeElementType

`func (o *SettingValueType) HasRangeElementType() bool`

HasRangeElementType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


