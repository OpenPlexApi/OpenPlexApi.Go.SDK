# Setting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to [**SettingType**](SettingType.md) |  | [optional] 
**Default** | Pointer to [**SettingDefault**](SettingDefault.md) |  | [optional] 
**Advanced** | Pointer to **bool** | Whether the setting is considered advanced and normally hidden from the user | [optional] 
**EnumValues** | Pointer to **string** | The possible values for this setting if restricted. The list is &#x60;|&#x60; separated with &#x60;value:name&#x60; entries. | [optional] 
**Group** | Pointer to **string** | The group name of this setting to aid in display of a hierarchy | [optional] 
**Hidden** | Pointer to **bool** | Whether the setting is hidden or not | [optional] 
**Id** | Pointer to **string** | The query parameter name for this setting | [optional] 
**Label** | Pointer to **string** | A user-friendly name for the setting | [optional] 
**Summary** | Pointer to **string** | A description of the setting | [optional] 
**Value** | Pointer to [**SettingValue**](SettingValue.md) |  | [optional] 

## Methods

### NewSetting

`func NewSetting() *Setting`

NewSetting instantiates a new Setting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingWithDefaults

`func NewSettingWithDefaults() *Setting`

NewSettingWithDefaults instantiates a new Setting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *Setting) GetType() SettingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Setting) GetTypeOk() (*SettingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Setting) SetType(v SettingType)`

SetType sets Type field to given value.

### HasType

`func (o *Setting) HasType() bool`

HasType returns a boolean if a field has been set.

### GetDefault

`func (o *Setting) GetDefault() SettingDefault`

GetDefault returns the Default field if non-nil, zero value otherwise.

### GetDefaultOk

`func (o *Setting) GetDefaultOk() (*SettingDefault, bool)`

GetDefaultOk returns a tuple with the Default field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefault

`func (o *Setting) SetDefault(v SettingDefault)`

SetDefault sets Default field to given value.

### HasDefault

`func (o *Setting) HasDefault() bool`

HasDefault returns a boolean if a field has been set.

### GetAdvanced

`func (o *Setting) GetAdvanced() bool`

GetAdvanced returns the Advanced field if non-nil, zero value otherwise.

### GetAdvancedOk

`func (o *Setting) GetAdvancedOk() (*bool, bool)`

GetAdvancedOk returns a tuple with the Advanced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvanced

`func (o *Setting) SetAdvanced(v bool)`

SetAdvanced sets Advanced field to given value.

### HasAdvanced

`func (o *Setting) HasAdvanced() bool`

HasAdvanced returns a boolean if a field has been set.

### GetEnumValues

`func (o *Setting) GetEnumValues() string`

GetEnumValues returns the EnumValues field if non-nil, zero value otherwise.

### GetEnumValuesOk

`func (o *Setting) GetEnumValuesOk() (*string, bool)`

GetEnumValuesOk returns a tuple with the EnumValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnumValues

`func (o *Setting) SetEnumValues(v string)`

SetEnumValues sets EnumValues field to given value.

### HasEnumValues

`func (o *Setting) HasEnumValues() bool`

HasEnumValues returns a boolean if a field has been set.

### GetGroup

`func (o *Setting) GetGroup() string`

GetGroup returns the Group field if non-nil, zero value otherwise.

### GetGroupOk

`func (o *Setting) GetGroupOk() (*string, bool)`

GetGroupOk returns a tuple with the Group field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroup

`func (o *Setting) SetGroup(v string)`

SetGroup sets Group field to given value.

### HasGroup

`func (o *Setting) HasGroup() bool`

HasGroup returns a boolean if a field has been set.

### GetHidden

`func (o *Setting) GetHidden() bool`

GetHidden returns the Hidden field if non-nil, zero value otherwise.

### GetHiddenOk

`func (o *Setting) GetHiddenOk() (*bool, bool)`

GetHiddenOk returns a tuple with the Hidden field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidden

`func (o *Setting) SetHidden(v bool)`

SetHidden sets Hidden field to given value.

### HasHidden

`func (o *Setting) HasHidden() bool`

HasHidden returns a boolean if a field has been set.

### GetId

`func (o *Setting) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Setting) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Setting) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Setting) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLabel

`func (o *Setting) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *Setting) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *Setting) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *Setting) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetSummary

`func (o *Setting) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *Setting) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *Setting) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *Setting) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetValue

`func (o *Setting) GetValue() SettingValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *Setting) GetValueOk() (*SettingValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *Setting) SetValue(v SettingValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *Setting) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


