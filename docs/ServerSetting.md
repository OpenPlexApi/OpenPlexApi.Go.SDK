# ServerSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The setting&#39;s identifier. | 
**Type** | [**ServerSettingType**](ServerSettingType.md) |  | 
**ElementType** | Pointer to [**SettingElementType**](SettingElementType.md) |  | [optional] 
**RangeElementType** | Pointer to [**SettingRangeElementType**](SettingRangeElementType.md) |  | [optional] 
**Label** | Pointer to **string** | User-friendly name in the language requested. | [optional] 
**Summary** | Pointer to **string** | Description in the language requested; absent where there is nothing to add to the label. | [optional] 
**Value** | Pointer to [**ServerSettingValue**](ServerSettingValue.md) |  | [optional] 
**DefaultValue** | Pointer to [**SettingDefaultValue**](SettingDefaultValue.md) |  | [optional] 
**AcceptsUnlistedValues** | Pointer to **bool** | When true, Enum values are presets rather than the only values accepted. | [optional] 
**Group** | Pointer to [**ServerSettingGroup**](ServerSettingGroup.md) |  | [optional] 
**Category** | Pointer to **string** | What the setting concerns, used to gather related settings. | [optional] 
**Flags** | Pointer to [**SettingFlags**](SettingFlags.md) |  | [optional] 
**Limitation** | Pointer to [**[]SettingLimitation**](SettingLimitation.md) | Reasons the setting cannot be used on this server now. | [optional] 
**DependsOn** | Pointer to [**[]SettingDependency**](SettingDependency.md) | All rules must hold for this setting to apply. Evaluate the referenced setting&#39;s chosen value, or its defaultValue when value is absent. A rule cannot hold when the referenced setting has a Limitation or its own dependencies do not hold. PMS API 1.2.5 documents at most three rules per setting, dependency chains at most three links long, and no cycles. Referenced settings are visible to the caller but may belong to another group and need fetching by id. | [optional] 
**Enum** | Pointer to [**[]SettingEnum**](SettingEnum.md) | Accepted values, or presets when acceptsUnlistedValues is true. | [optional] 
**Item** | Pointer to [**[]SettingItem**](SettingItem.md) | Ordered entries for a list-valued setting. | [optional] 

## Methods

### NewServerSetting

`func NewServerSetting(id string, type_ ServerSettingType, ) *ServerSetting`

NewServerSetting instantiates a new ServerSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServerSettingWithDefaults

`func NewServerSettingWithDefaults() *ServerSetting`

NewServerSettingWithDefaults instantiates a new ServerSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ServerSetting) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ServerSetting) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ServerSetting) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ServerSetting) GetType() ServerSettingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServerSetting) GetTypeOk() (*ServerSettingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServerSetting) SetType(v ServerSettingType)`

SetType sets Type field to given value.


### GetElementType

`func (o *ServerSetting) GetElementType() SettingElementType`

GetElementType returns the ElementType field if non-nil, zero value otherwise.

### GetElementTypeOk

`func (o *ServerSetting) GetElementTypeOk() (*SettingElementType, bool)`

GetElementTypeOk returns a tuple with the ElementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElementType

`func (o *ServerSetting) SetElementType(v SettingElementType)`

SetElementType sets ElementType field to given value.

### HasElementType

`func (o *ServerSetting) HasElementType() bool`

HasElementType returns a boolean if a field has been set.

### GetRangeElementType

`func (o *ServerSetting) GetRangeElementType() SettingRangeElementType`

GetRangeElementType returns the RangeElementType field if non-nil, zero value otherwise.

### GetRangeElementTypeOk

`func (o *ServerSetting) GetRangeElementTypeOk() (*SettingRangeElementType, bool)`

GetRangeElementTypeOk returns a tuple with the RangeElementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRangeElementType

`func (o *ServerSetting) SetRangeElementType(v SettingRangeElementType)`

SetRangeElementType sets RangeElementType field to given value.

### HasRangeElementType

`func (o *ServerSetting) HasRangeElementType() bool`

HasRangeElementType returns a boolean if a field has been set.

### GetLabel

`func (o *ServerSetting) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *ServerSetting) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *ServerSetting) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *ServerSetting) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetSummary

`func (o *ServerSetting) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ServerSetting) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ServerSetting) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *ServerSetting) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetValue

`func (o *ServerSetting) GetValue() ServerSettingValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ServerSetting) GetValueOk() (*ServerSettingValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ServerSetting) SetValue(v ServerSettingValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *ServerSetting) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetDefaultValue

`func (o *ServerSetting) GetDefaultValue() SettingDefaultValue`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *ServerSetting) GetDefaultValueOk() (*SettingDefaultValue, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *ServerSetting) SetDefaultValue(v SettingDefaultValue)`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *ServerSetting) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.

### GetAcceptsUnlistedValues

`func (o *ServerSetting) GetAcceptsUnlistedValues() bool`

GetAcceptsUnlistedValues returns the AcceptsUnlistedValues field if non-nil, zero value otherwise.

### GetAcceptsUnlistedValuesOk

`func (o *ServerSetting) GetAcceptsUnlistedValuesOk() (*bool, bool)`

GetAcceptsUnlistedValuesOk returns a tuple with the AcceptsUnlistedValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptsUnlistedValues

`func (o *ServerSetting) SetAcceptsUnlistedValues(v bool)`

SetAcceptsUnlistedValues sets AcceptsUnlistedValues field to given value.

### HasAcceptsUnlistedValues

`func (o *ServerSetting) HasAcceptsUnlistedValues() bool`

HasAcceptsUnlistedValues returns a boolean if a field has been set.

### GetGroup

`func (o *ServerSetting) GetGroup() ServerSettingGroup`

GetGroup returns the Group field if non-nil, zero value otherwise.

### GetGroupOk

`func (o *ServerSetting) GetGroupOk() (*ServerSettingGroup, bool)`

GetGroupOk returns a tuple with the Group field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroup

`func (o *ServerSetting) SetGroup(v ServerSettingGroup)`

SetGroup sets Group field to given value.

### HasGroup

`func (o *ServerSetting) HasGroup() bool`

HasGroup returns a boolean if a field has been set.

### GetCategory

`func (o *ServerSetting) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *ServerSetting) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *ServerSetting) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *ServerSetting) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetFlags

`func (o *ServerSetting) GetFlags() SettingFlags`

GetFlags returns the Flags field if non-nil, zero value otherwise.

### GetFlagsOk

`func (o *ServerSetting) GetFlagsOk() (*SettingFlags, bool)`

GetFlagsOk returns a tuple with the Flags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlags

`func (o *ServerSetting) SetFlags(v SettingFlags)`

SetFlags sets Flags field to given value.

### HasFlags

`func (o *ServerSetting) HasFlags() bool`

HasFlags returns a boolean if a field has been set.

### GetLimitation

`func (o *ServerSetting) GetLimitation() []SettingLimitation`

GetLimitation returns the Limitation field if non-nil, zero value otherwise.

### GetLimitationOk

`func (o *ServerSetting) GetLimitationOk() (*[]SettingLimitation, bool)`

GetLimitationOk returns a tuple with the Limitation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitation

`func (o *ServerSetting) SetLimitation(v []SettingLimitation)`

SetLimitation sets Limitation field to given value.

### HasLimitation

`func (o *ServerSetting) HasLimitation() bool`

HasLimitation returns a boolean if a field has been set.

### GetDependsOn

`func (o *ServerSetting) GetDependsOn() []SettingDependency`

GetDependsOn returns the DependsOn field if non-nil, zero value otherwise.

### GetDependsOnOk

`func (o *ServerSetting) GetDependsOnOk() (*[]SettingDependency, bool)`

GetDependsOnOk returns a tuple with the DependsOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependsOn

`func (o *ServerSetting) SetDependsOn(v []SettingDependency)`

SetDependsOn sets DependsOn field to given value.

### HasDependsOn

`func (o *ServerSetting) HasDependsOn() bool`

HasDependsOn returns a boolean if a field has been set.

### GetEnum

`func (o *ServerSetting) GetEnum() []SettingEnum`

GetEnum returns the Enum field if non-nil, zero value otherwise.

### GetEnumOk

`func (o *ServerSetting) GetEnumOk() (*[]SettingEnum, bool)`

GetEnumOk returns a tuple with the Enum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnum

`func (o *ServerSetting) SetEnum(v []SettingEnum)`

SetEnum sets Enum field to given value.

### HasEnum

`func (o *ServerSetting) HasEnum() bool`

HasEnum returns a boolean if a field has been set.

### GetItem

`func (o *ServerSetting) GetItem() []SettingItem`

GetItem returns the Item field if non-nil, zero value otherwise.

### GetItemOk

`func (o *ServerSetting) GetItemOk() (*[]SettingItem, bool)`

GetItemOk returns a tuple with the Item field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItem

`func (o *ServerSetting) SetItem(v []SettingItem)`

SetItem sets Item field to given value.

### HasItem

`func (o *ServerSetting) HasItem() bool`

HasItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


