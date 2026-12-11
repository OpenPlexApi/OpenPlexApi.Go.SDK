# SettingsMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Group** | Pointer to [**[]SettingLabelValue**](SettingLabelValue.md) |  | [optional] 
**Category** | Pointer to [**[]SettingLabelValue**](SettingLabelValue.md) | Categories in order of first appearance among settings. | [optional] 
**ValueType** | Pointer to [**[]SettingValueType**](SettingValueType.md) |  | [optional] 
**Flag** | Pointer to [**[]SettingValue**](SettingValue.md) |  | [optional] 
**DependencyCondition** | Pointer to [**[]SettingValue**](SettingValue.md) |  | [optional] 
**LimitationType** | Pointer to [**[]SettingLabelValue**](SettingLabelValue.md) | Every limitation reason, including reasons not currently applicable. | [optional] 

## Methods

### NewSettingsMeta

`func NewSettingsMeta() *SettingsMeta`

NewSettingsMeta instantiates a new SettingsMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingsMetaWithDefaults

`func NewSettingsMetaWithDefaults() *SettingsMeta`

NewSettingsMetaWithDefaults instantiates a new SettingsMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroup

`func (o *SettingsMeta) GetGroup() []SettingLabelValue`

GetGroup returns the Group field if non-nil, zero value otherwise.

### GetGroupOk

`func (o *SettingsMeta) GetGroupOk() (*[]SettingLabelValue, bool)`

GetGroupOk returns a tuple with the Group field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroup

`func (o *SettingsMeta) SetGroup(v []SettingLabelValue)`

SetGroup sets Group field to given value.

### HasGroup

`func (o *SettingsMeta) HasGroup() bool`

HasGroup returns a boolean if a field has been set.

### GetCategory

`func (o *SettingsMeta) GetCategory() []SettingLabelValue`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *SettingsMeta) GetCategoryOk() (*[]SettingLabelValue, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *SettingsMeta) SetCategory(v []SettingLabelValue)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *SettingsMeta) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetValueType

`func (o *SettingsMeta) GetValueType() []SettingValueType`

GetValueType returns the ValueType field if non-nil, zero value otherwise.

### GetValueTypeOk

`func (o *SettingsMeta) GetValueTypeOk() (*[]SettingValueType, bool)`

GetValueTypeOk returns a tuple with the ValueType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValueType

`func (o *SettingsMeta) SetValueType(v []SettingValueType)`

SetValueType sets ValueType field to given value.

### HasValueType

`func (o *SettingsMeta) HasValueType() bool`

HasValueType returns a boolean if a field has been set.

### GetFlag

`func (o *SettingsMeta) GetFlag() []SettingValue`

GetFlag returns the Flag field if non-nil, zero value otherwise.

### GetFlagOk

`func (o *SettingsMeta) GetFlagOk() (*[]SettingValue, bool)`

GetFlagOk returns a tuple with the Flag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlag

`func (o *SettingsMeta) SetFlag(v []SettingValue)`

SetFlag sets Flag field to given value.

### HasFlag

`func (o *SettingsMeta) HasFlag() bool`

HasFlag returns a boolean if a field has been set.

### GetDependencyCondition

`func (o *SettingsMeta) GetDependencyCondition() []SettingValue`

GetDependencyCondition returns the DependencyCondition field if non-nil, zero value otherwise.

### GetDependencyConditionOk

`func (o *SettingsMeta) GetDependencyConditionOk() (*[]SettingValue, bool)`

GetDependencyConditionOk returns a tuple with the DependencyCondition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependencyCondition

`func (o *SettingsMeta) SetDependencyCondition(v []SettingValue)`

SetDependencyCondition sets DependencyCondition field to given value.

### HasDependencyCondition

`func (o *SettingsMeta) HasDependencyCondition() bool`

HasDependencyCondition returns a boolean if a field has been set.

### GetLimitationType

`func (o *SettingsMeta) GetLimitationType() []SettingLabelValue`

GetLimitationType returns the LimitationType field if non-nil, zero value otherwise.

### GetLimitationTypeOk

`func (o *SettingsMeta) GetLimitationTypeOk() (*[]SettingLabelValue, bool)`

GetLimitationTypeOk returns a tuple with the LimitationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitationType

`func (o *SettingsMeta) SetLimitationType(v []SettingLabelValue)`

SetLimitationType sets LimitationType field to given value.

### HasLimitationType

`func (o *SettingsMeta) HasLimitationType() bool`

HasLimitationType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


