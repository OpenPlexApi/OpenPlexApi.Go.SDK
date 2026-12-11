# DiscoverSearchGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Search result group identifier. The pinned consumer selects external; other groups are not excluded. | [optional] 
**SearchResult** | Pointer to [**[]DiscoverSearchResult**](DiscoverSearchResult.md) |  | [optional] 
**Title** | Pointer to **string** | Display title in Discover search JSON. | [optional] 
**Size** | Pointer to **int32** | Size reported by the Discover search container or result group. | [optional] 

## Methods

### NewDiscoverSearchGroup

`func NewDiscoverSearchGroup() *DiscoverSearchGroup`

NewDiscoverSearchGroup instantiates a new DiscoverSearchGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscoverSearchGroupWithDefaults

`func NewDiscoverSearchGroupWithDefaults() *DiscoverSearchGroup`

NewDiscoverSearchGroupWithDefaults instantiates a new DiscoverSearchGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DiscoverSearchGroup) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DiscoverSearchGroup) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DiscoverSearchGroup) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DiscoverSearchGroup) HasId() bool`

HasId returns a boolean if a field has been set.

### GetSearchResult

`func (o *DiscoverSearchGroup) GetSearchResult() []DiscoverSearchResult`

GetSearchResult returns the SearchResult field if non-nil, zero value otherwise.

### GetSearchResultOk

`func (o *DiscoverSearchGroup) GetSearchResultOk() (*[]DiscoverSearchResult, bool)`

GetSearchResultOk returns a tuple with the SearchResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchResult

`func (o *DiscoverSearchGroup) SetSearchResult(v []DiscoverSearchResult)`

SetSearchResult sets SearchResult field to given value.

### HasSearchResult

`func (o *DiscoverSearchGroup) HasSearchResult() bool`

HasSearchResult returns a boolean if a field has been set.

### GetTitle

`func (o *DiscoverSearchGroup) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *DiscoverSearchGroup) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *DiscoverSearchGroup) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *DiscoverSearchGroup) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetSize

`func (o *DiscoverSearchGroup) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DiscoverSearchGroup) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DiscoverSearchGroup) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *DiscoverSearchGroup) HasSize() bool`

HasSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


