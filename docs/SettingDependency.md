# SettingDependency

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier of the setting named by this rule. The referenced setting is never a list or range (PMS API 1.2.5). | 
**Value** | [**SettingDependencyValue**](SettingDependencyValue.md) |  | 
**Condition** | Pointer to [**SettingDependencyCondition**](SettingDependencyCondition.md) |  | [optional] 

## Methods

### NewSettingDependency

`func NewSettingDependency(id string, value SettingDependencyValue, ) *SettingDependency`

NewSettingDependency instantiates a new SettingDependency object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingDependencyWithDefaults

`func NewSettingDependencyWithDefaults() *SettingDependency`

NewSettingDependencyWithDefaults instantiates a new SettingDependency object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SettingDependency) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SettingDependency) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SettingDependency) SetId(v string)`

SetId sets Id field to given value.


### GetValue

`func (o *SettingDependency) GetValue() SettingDependencyValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *SettingDependency) GetValueOk() (*SettingDependencyValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *SettingDependency) SetValue(v SettingDependencyValue)`

SetValue sets Value field to given value.


### GetCondition

`func (o *SettingDependency) GetCondition() SettingDependencyCondition`

GetCondition returns the Condition field if non-nil, zero value otherwise.

### GetConditionOk

`func (o *SettingDependency) GetConditionOk() (*SettingDependencyCondition, bool)`

GetConditionOk returns a tuple with the Condition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCondition

`func (o *SettingDependency) SetCondition(v SettingDependencyCondition)`

SetCondition sets Condition field to given value.

### HasCondition

`func (o *SettingDependency) HasCondition() bool`

HasCondition returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


