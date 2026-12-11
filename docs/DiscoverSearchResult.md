# DiscoverSearchResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | Pointer to [**DiscoverSearchMetadata**](DiscoverSearchMetadata.md) |  | [optional] 
**Score** | Pointer to **float32** | Search result score; no range is inferred from the retained observation. | [optional] 

## Methods

### NewDiscoverSearchResult

`func NewDiscoverSearchResult() *DiscoverSearchResult`

NewDiscoverSearchResult instantiates a new DiscoverSearchResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscoverSearchResultWithDefaults

`func NewDiscoverSearchResultWithDefaults() *DiscoverSearchResult`

NewDiscoverSearchResultWithDefaults instantiates a new DiscoverSearchResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *DiscoverSearchResult) GetMetadata() DiscoverSearchMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *DiscoverSearchResult) GetMetadataOk() (*DiscoverSearchMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *DiscoverSearchResult) SetMetadata(v DiscoverSearchMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *DiscoverSearchResult) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetScore

`func (o *DiscoverSearchResult) GetScore() float32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *DiscoverSearchResult) GetScoreOk() (*float32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *DiscoverSearchResult) SetScore(v float32)`

SetScore sets Score field to given value.

### HasScore

`func (o *DiscoverSearchResult) HasScore() bool`

HasScore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


