# SettingFlags

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Advanced** | Pointer to **bool** | Setting is normally shown only when advanced preferences are requested. | [optional] 
**Hidden** | Pointer to **bool** | Setting is not meant to appear in a settings UI. | [optional] 
**PlexPass** | Pointer to **bool** | Setting is part of Plex Pass. | [optional] 

## Methods

### NewSettingFlags

`func NewSettingFlags() *SettingFlags`

NewSettingFlags instantiates a new SettingFlags object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingFlagsWithDefaults

`func NewSettingFlagsWithDefaults() *SettingFlags`

NewSettingFlagsWithDefaults instantiates a new SettingFlags object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvanced

`func (o *SettingFlags) GetAdvanced() bool`

GetAdvanced returns the Advanced field if non-nil, zero value otherwise.

### GetAdvancedOk

`func (o *SettingFlags) GetAdvancedOk() (*bool, bool)`

GetAdvancedOk returns a tuple with the Advanced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvanced

`func (o *SettingFlags) SetAdvanced(v bool)`

SetAdvanced sets Advanced field to given value.

### HasAdvanced

`func (o *SettingFlags) HasAdvanced() bool`

HasAdvanced returns a boolean if a field has been set.

### GetHidden

`func (o *SettingFlags) GetHidden() bool`

GetHidden returns the Hidden field if non-nil, zero value otherwise.

### GetHiddenOk

`func (o *SettingFlags) GetHiddenOk() (*bool, bool)`

GetHiddenOk returns a tuple with the Hidden field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidden

`func (o *SettingFlags) SetHidden(v bool)`

SetHidden sets Hidden field to given value.

### HasHidden

`func (o *SettingFlags) HasHidden() bool`

HasHidden returns a boolean if a field has been set.

### GetPlexPass

`func (o *SettingFlags) GetPlexPass() bool`

GetPlexPass returns the PlexPass field if non-nil, zero value otherwise.

### GetPlexPassOk

`func (o *SettingFlags) GetPlexPassOk() (*bool, bool)`

GetPlexPassOk returns a tuple with the PlexPass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlexPass

`func (o *SettingFlags) SetPlexPass(v bool)`

SetPlexPass sets PlexPass field to given value.

### HasPlexPass

`func (o *SettingFlags) HasPlexPass() bool`

HasPlexPass returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


