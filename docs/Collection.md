# Collection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArtBlurHash** | Pointer to **string** | Blur hash for collection art. | [optional] 
**CollectionFilterBasedOnUser** | Pointer to **bool** | Whether the smart collection filter is based on the current user. | [optional] 
**CollectionMode** | Pointer to [**CollectionMode**](CollectionMode.md) |  | [optional] 
**CollectionPublished** | Pointer to **bool** | Whether the collection is published to Plex Discover. | [optional] 
**CollectionSort** | Pointer to **string** | Sort order for items in the collection. | [optional] 
**LastRatedAt** | Pointer to **int32** | Timestamp of the last user rating. | [optional] 
**ThumbBlurHash** | Pointer to **string** | Blur hash for collection thumbnail. | [optional] 
**UserRating** | Pointer to **float32** | User star rating (0-10). | [optional] 

## Methods

### NewCollection

`func NewCollection() *Collection`

NewCollection instantiates a new Collection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCollectionWithDefaults

`func NewCollectionWithDefaults() *Collection`

NewCollectionWithDefaults instantiates a new Collection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArtBlurHash

`func (o *Collection) GetArtBlurHash() string`

GetArtBlurHash returns the ArtBlurHash field if non-nil, zero value otherwise.

### GetArtBlurHashOk

`func (o *Collection) GetArtBlurHashOk() (*string, bool)`

GetArtBlurHashOk returns a tuple with the ArtBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtBlurHash

`func (o *Collection) SetArtBlurHash(v string)`

SetArtBlurHash sets ArtBlurHash field to given value.

### HasArtBlurHash

`func (o *Collection) HasArtBlurHash() bool`

HasArtBlurHash returns a boolean if a field has been set.

### GetCollectionFilterBasedOnUser

`func (o *Collection) GetCollectionFilterBasedOnUser() bool`

GetCollectionFilterBasedOnUser returns the CollectionFilterBasedOnUser field if non-nil, zero value otherwise.

### GetCollectionFilterBasedOnUserOk

`func (o *Collection) GetCollectionFilterBasedOnUserOk() (*bool, bool)`

GetCollectionFilterBasedOnUserOk returns a tuple with the CollectionFilterBasedOnUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionFilterBasedOnUser

`func (o *Collection) SetCollectionFilterBasedOnUser(v bool)`

SetCollectionFilterBasedOnUser sets CollectionFilterBasedOnUser field to given value.

### HasCollectionFilterBasedOnUser

`func (o *Collection) HasCollectionFilterBasedOnUser() bool`

HasCollectionFilterBasedOnUser returns a boolean if a field has been set.

### GetCollectionMode

`func (o *Collection) GetCollectionMode() CollectionMode`

GetCollectionMode returns the CollectionMode field if non-nil, zero value otherwise.

### GetCollectionModeOk

`func (o *Collection) GetCollectionModeOk() (*CollectionMode, bool)`

GetCollectionModeOk returns a tuple with the CollectionMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionMode

`func (o *Collection) SetCollectionMode(v CollectionMode)`

SetCollectionMode sets CollectionMode field to given value.

### HasCollectionMode

`func (o *Collection) HasCollectionMode() bool`

HasCollectionMode returns a boolean if a field has been set.

### GetCollectionPublished

`func (o *Collection) GetCollectionPublished() bool`

GetCollectionPublished returns the CollectionPublished field if non-nil, zero value otherwise.

### GetCollectionPublishedOk

`func (o *Collection) GetCollectionPublishedOk() (*bool, bool)`

GetCollectionPublishedOk returns a tuple with the CollectionPublished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionPublished

`func (o *Collection) SetCollectionPublished(v bool)`

SetCollectionPublished sets CollectionPublished field to given value.

### HasCollectionPublished

`func (o *Collection) HasCollectionPublished() bool`

HasCollectionPublished returns a boolean if a field has been set.

### GetCollectionSort

`func (o *Collection) GetCollectionSort() string`

GetCollectionSort returns the CollectionSort field if non-nil, zero value otherwise.

### GetCollectionSortOk

`func (o *Collection) GetCollectionSortOk() (*string, bool)`

GetCollectionSortOk returns a tuple with the CollectionSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionSort

`func (o *Collection) SetCollectionSort(v string)`

SetCollectionSort sets CollectionSort field to given value.

### HasCollectionSort

`func (o *Collection) HasCollectionSort() bool`

HasCollectionSort returns a boolean if a field has been set.

### GetLastRatedAt

`func (o *Collection) GetLastRatedAt() int32`

GetLastRatedAt returns the LastRatedAt field if non-nil, zero value otherwise.

### GetLastRatedAtOk

`func (o *Collection) GetLastRatedAtOk() (*int32, bool)`

GetLastRatedAtOk returns a tuple with the LastRatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRatedAt

`func (o *Collection) SetLastRatedAt(v int32)`

SetLastRatedAt sets LastRatedAt field to given value.

### HasLastRatedAt

`func (o *Collection) HasLastRatedAt() bool`

HasLastRatedAt returns a boolean if a field has been set.

### GetThumbBlurHash

`func (o *Collection) GetThumbBlurHash() string`

GetThumbBlurHash returns the ThumbBlurHash field if non-nil, zero value otherwise.

### GetThumbBlurHashOk

`func (o *Collection) GetThumbBlurHashOk() (*string, bool)`

GetThumbBlurHashOk returns a tuple with the ThumbBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbBlurHash

`func (o *Collection) SetThumbBlurHash(v string)`

SetThumbBlurHash sets ThumbBlurHash field to given value.

### HasThumbBlurHash

`func (o *Collection) HasThumbBlurHash() bool`

HasThumbBlurHash returns a boolean if a field has been set.

### GetUserRating

`func (o *Collection) GetUserRating() float32`

GetUserRating returns the UserRating field if non-nil, zero value otherwise.

### GetUserRatingOk

`func (o *Collection) GetUserRatingOk() (*float32, bool)`

GetUserRatingOk returns a tuple with the UserRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRating

`func (o *Collection) SetUserRating(v float32)`

SetUserRating sets UserRating field to given value.

### HasUserRating

`func (o *Collection) HasUserRating() bool`

HasUserRating returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


