# ModifyPlaylistGeneratorItemParameterPolicy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Scope** | Pointer to **string** |  | [optional] 
**Unwatched** | Pointer to [**BoolInt**](BoolInt.md) |  | [optional] [default to BOOLINT_False]
**Value** | Pointer to **int32** |  | [optional] 

## Methods

### NewModifyPlaylistGeneratorItemParameterPolicy

`func NewModifyPlaylistGeneratorItemParameterPolicy() *ModifyPlaylistGeneratorItemParameterPolicy`

NewModifyPlaylistGeneratorItemParameterPolicy instantiates a new ModifyPlaylistGeneratorItemParameterPolicy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModifyPlaylistGeneratorItemParameterPolicyWithDefaults

`func NewModifyPlaylistGeneratorItemParameterPolicyWithDefaults() *ModifyPlaylistGeneratorItemParameterPolicy`

NewModifyPlaylistGeneratorItemParameterPolicyWithDefaults instantiates a new ModifyPlaylistGeneratorItemParameterPolicy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScope

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetUnwatched

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) GetUnwatched() BoolInt`

GetUnwatched returns the Unwatched field if non-nil, zero value otherwise.

### GetUnwatchedOk

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) GetUnwatchedOk() (*BoolInt, bool)`

GetUnwatchedOk returns a tuple with the Unwatched field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnwatched

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) SetUnwatched(v BoolInt)`

SetUnwatched sets Unwatched field to given value.

### HasUnwatched

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) HasUnwatched() bool`

HasUnwatched returns a boolean if a field has been set.

### GetValue

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) GetValue() int32`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) GetValueOk() (*int32, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) SetValue(v int32)`

SetValue sets Value field to given value.

### HasValue

`func (o *ModifyPlaylistGeneratorItemParameterPolicy) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


