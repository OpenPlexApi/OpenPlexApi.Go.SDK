# PlaylistGeneratorPolicy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Scope** | Pointer to [**GeneratorPolicyScope**](GeneratorPolicyScope.md) |  | [optional] 
**Unwatched** | Pointer to **bool** | True if only unwatched items are optimized | [optional] 
**Value** | Pointer to **int32** | If the scope is count, the number of items to optimize | [optional] 

## Methods

### NewPlaylistGeneratorPolicy

`func NewPlaylistGeneratorPolicy() *PlaylistGeneratorPolicy`

NewPlaylistGeneratorPolicy instantiates a new PlaylistGeneratorPolicy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaylistGeneratorPolicyWithDefaults

`func NewPlaylistGeneratorPolicyWithDefaults() *PlaylistGeneratorPolicy`

NewPlaylistGeneratorPolicyWithDefaults instantiates a new PlaylistGeneratorPolicy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScope

`func (o *PlaylistGeneratorPolicy) GetScope() GeneratorPolicyScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *PlaylistGeneratorPolicy) GetScopeOk() (*GeneratorPolicyScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *PlaylistGeneratorPolicy) SetScope(v GeneratorPolicyScope)`

SetScope sets Scope field to given value.

### HasScope

`func (o *PlaylistGeneratorPolicy) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetUnwatched

`func (o *PlaylistGeneratorPolicy) GetUnwatched() bool`

GetUnwatched returns the Unwatched field if non-nil, zero value otherwise.

### GetUnwatchedOk

`func (o *PlaylistGeneratorPolicy) GetUnwatchedOk() (*bool, bool)`

GetUnwatchedOk returns a tuple with the Unwatched field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnwatched

`func (o *PlaylistGeneratorPolicy) SetUnwatched(v bool)`

SetUnwatched sets Unwatched field to given value.

### HasUnwatched

`func (o *PlaylistGeneratorPolicy) HasUnwatched() bool`

HasUnwatched returns a boolean if a field has been set.

### GetValue

`func (o *PlaylistGeneratorPolicy) GetValue() int32`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *PlaylistGeneratorPolicy) GetValueOk() (*int32, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *PlaylistGeneratorPolicy) SetValue(v int32)`

SetValue sets Value field to given value.

### HasValue

`func (o *PlaylistGeneratorPolicy) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


