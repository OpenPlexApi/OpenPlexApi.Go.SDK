# MediaQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to [**MediaType**](MediaType.md) | The type of media to retrieve or filter by. | [optional] 
**Group** | Pointer to **string** | Field to group results by (similar to SQL GROUP BY) | [optional] 
**Limit** | Pointer to **int32** | Maximum number of results to return | [optional] 
**Sort** | Pointer to **string** | Field(s) to sort by, with optional modifiers. Use comma to separate multiple fields, and :desc or :nullsLast for modifiers (e.g., \&quot;duration:desc,index\&quot;) | [optional] 
**SourceType** | Pointer to **int32** | Change the default level to which fields refer (used with type for hierarchical queries) | [optional] 

## Methods

### NewMediaQuery

`func NewMediaQuery() *MediaQuery`

NewMediaQuery instantiates a new MediaQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaQueryWithDefaults

`func NewMediaQueryWithDefaults() *MediaQuery`

NewMediaQueryWithDefaults instantiates a new MediaQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *MediaQuery) GetType() MediaType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MediaQuery) GetTypeOk() (*MediaType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MediaQuery) SetType(v MediaType)`

SetType sets Type field to given value.

### HasType

`func (o *MediaQuery) HasType() bool`

HasType returns a boolean if a field has been set.

### GetGroup

`func (o *MediaQuery) GetGroup() string`

GetGroup returns the Group field if non-nil, zero value otherwise.

### GetGroupOk

`func (o *MediaQuery) GetGroupOk() (*string, bool)`

GetGroupOk returns a tuple with the Group field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroup

`func (o *MediaQuery) SetGroup(v string)`

SetGroup sets Group field to given value.

### HasGroup

`func (o *MediaQuery) HasGroup() bool`

HasGroup returns a boolean if a field has been set.

### GetLimit

`func (o *MediaQuery) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *MediaQuery) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *MediaQuery) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *MediaQuery) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetSort

`func (o *MediaQuery) GetSort() string`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *MediaQuery) GetSortOk() (*string, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *MediaQuery) SetSort(v string)`

SetSort sets Sort field to given value.

### HasSort

`func (o *MediaQuery) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetSourceType

`func (o *MediaQuery) GetSourceType() int32`

GetSourceType returns the SourceType field if non-nil, zero value otherwise.

### GetSourceTypeOk

`func (o *MediaQuery) GetSourceTypeOk() (*int32, bool)`

GetSourceTypeOk returns a tuple with the SourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceType

`func (o *MediaQuery) SetSourceType(v int32)`

SetSourceType sets SourceType field to given value.

### HasSourceType

`func (o *MediaQuery) HasSourceType() bool`

HasSourceType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


