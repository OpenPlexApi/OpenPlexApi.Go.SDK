# DiscoverSearchMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **string** | Metadata kind. The pinned consumer handles movie and show; these are not an exhaustive enum. | [optional] 
**Title** | Pointer to **string** | Display title in Discover search JSON. | [optional] 
**RatingKey** | Pointer to **string** | Discover metadata identifier, observed as a JSON string. | [optional] 
**GuidValue** | Pointer to **string** | Metadata GUID returned by Discover search. | [optional] 
**Genre** | Pointer to [**[]DiscoverSearchGenre**](DiscoverSearchGenre.md) |  | [optional] 

## Methods

### NewDiscoverSearchMetadata

`func NewDiscoverSearchMetadata() *DiscoverSearchMetadata`

NewDiscoverSearchMetadata instantiates a new DiscoverSearchMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscoverSearchMetadataWithDefaults

`func NewDiscoverSearchMetadataWithDefaults() *DiscoverSearchMetadata`

NewDiscoverSearchMetadataWithDefaults instantiates a new DiscoverSearchMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *DiscoverSearchMetadata) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DiscoverSearchMetadata) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DiscoverSearchMetadata) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DiscoverSearchMetadata) HasType() bool`

HasType returns a boolean if a field has been set.

### GetTitle

`func (o *DiscoverSearchMetadata) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *DiscoverSearchMetadata) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *DiscoverSearchMetadata) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *DiscoverSearchMetadata) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetRatingKey

`func (o *DiscoverSearchMetadata) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *DiscoverSearchMetadata) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *DiscoverSearchMetadata) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *DiscoverSearchMetadata) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetGuidValue

`func (o *DiscoverSearchMetadata) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *DiscoverSearchMetadata) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *DiscoverSearchMetadata) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *DiscoverSearchMetadata) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetGenre

`func (o *DiscoverSearchMetadata) GetGenre() []DiscoverSearchGenre`

GetGenre returns the Genre field if non-nil, zero value otherwise.

### GetGenreOk

`func (o *DiscoverSearchMetadata) GetGenreOk() (*[]DiscoverSearchGenre, bool)`

GetGenreOk returns a tuple with the Genre field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenre

`func (o *DiscoverSearchMetadata) SetGenre(v []DiscoverSearchGenre)`

SetGenre sets Genre field to given value.

### HasGenre

`func (o *DiscoverSearchMetadata) HasGenre() bool`

HasGenre returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


