# DiscoverSearchGenre

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Genre identifier observed as a JSON string in Discover search; distinct from PMS numeric tag identifiers. | [optional] 
**Tag** | Pointer to **string** | Genre label returned by Discover search. | [optional] 

## Methods

### NewDiscoverSearchGenre

`func NewDiscoverSearchGenre() *DiscoverSearchGenre`

NewDiscoverSearchGenre instantiates a new DiscoverSearchGenre object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscoverSearchGenreWithDefaults

`func NewDiscoverSearchGenreWithDefaults() *DiscoverSearchGenre`

NewDiscoverSearchGenreWithDefaults instantiates a new DiscoverSearchGenre object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DiscoverSearchGenre) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DiscoverSearchGenre) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DiscoverSearchGenre) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DiscoverSearchGenre) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTag

`func (o *DiscoverSearchGenre) GetTag() string`

GetTag returns the Tag field if non-nil, zero value otherwise.

### GetTagOk

`func (o *DiscoverSearchGenre) GetTagOk() (*string, bool)`

GetTagOk returns a tuple with the Tag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTag

`func (o *DiscoverSearchGenre) SetTag(v string)`

SetTag sets Tag field to given value.

### HasTag

`func (o *DiscoverSearchGenre) HasTag() bool`

HasTag returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


