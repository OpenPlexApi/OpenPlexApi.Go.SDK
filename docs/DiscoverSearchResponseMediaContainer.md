# DiscoverSearchResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SearchResults** | Pointer to [**[]DiscoverSearchGroup**](DiscoverSearchGroup.md) |  | [optional] 
**Size** | Pointer to **int32** | Size reported by the Discover search container or result group. | [optional] 
**SuggestedTerms** | Pointer to **[]string** |  | [optional] 

## Methods

### NewDiscoverSearchResponseMediaContainer

`func NewDiscoverSearchResponseMediaContainer() *DiscoverSearchResponseMediaContainer`

NewDiscoverSearchResponseMediaContainer instantiates a new DiscoverSearchResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscoverSearchResponseMediaContainerWithDefaults

`func NewDiscoverSearchResponseMediaContainerWithDefaults() *DiscoverSearchResponseMediaContainer`

NewDiscoverSearchResponseMediaContainerWithDefaults instantiates a new DiscoverSearchResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSearchResults

`func (o *DiscoverSearchResponseMediaContainer) GetSearchResults() []DiscoverSearchGroup`

GetSearchResults returns the SearchResults field if non-nil, zero value otherwise.

### GetSearchResultsOk

`func (o *DiscoverSearchResponseMediaContainer) GetSearchResultsOk() (*[]DiscoverSearchGroup, bool)`

GetSearchResultsOk returns a tuple with the SearchResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchResults

`func (o *DiscoverSearchResponseMediaContainer) SetSearchResults(v []DiscoverSearchGroup)`

SetSearchResults sets SearchResults field to given value.

### HasSearchResults

`func (o *DiscoverSearchResponseMediaContainer) HasSearchResults() bool`

HasSearchResults returns a boolean if a field has been set.

### GetSize

`func (o *DiscoverSearchResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DiscoverSearchResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DiscoverSearchResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *DiscoverSearchResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetSuggestedTerms

`func (o *DiscoverSearchResponseMediaContainer) GetSuggestedTerms() []string`

GetSuggestedTerms returns the SuggestedTerms field if non-nil, zero value otherwise.

### GetSuggestedTermsOk

`func (o *DiscoverSearchResponseMediaContainer) GetSuggestedTermsOk() (*[]string, bool)`

GetSuggestedTermsOk returns a tuple with the SuggestedTerms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestedTerms

`func (o *DiscoverSearchResponseMediaContainer) SetSuggestedTerms(v []string)`

SetSuggestedTerms sets SuggestedTerms field to given value.

### HasSuggestedTerms

`func (o *DiscoverSearchResponseMediaContainer) HasSuggestedTerms() bool`

HasSuggestedTerms returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


