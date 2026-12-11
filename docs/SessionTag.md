# SessionTag

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Confidence** | Pointer to **float32** | Measure of the confidence of an automatic tag | [optional] 
**Context** | Pointer to **string** |  | [optional] 
**Filter** | Pointer to **string** | A filter parameter for querying other items with this tag. | [optional] 
**Id** | Pointer to [**SessionTagId**](SessionTagId.md) |  | [optional] 
**RatingKey** | Pointer to **string** | The rating key (Media ID) of this media item. Note: Although this is always an integer, it is represented as a string in the API. | [optional] 
**Role** | Pointer to **string** | The role this actor played | [optional] 
**Tag** | **string** | The name of the tag. | 
**TagKey** | Pointer to **string** | Plex identifier for this tag across servers and plex.tv. | [optional] 
**TagType** | Pointer to **int32** |  | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 

## Methods

### NewSessionTag

`func NewSessionTag(tag string, ) *SessionTag`

NewSessionTag instantiates a new SessionTag object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSessionTagWithDefaults

`func NewSessionTagWithDefaults() *SessionTag`

NewSessionTagWithDefaults instantiates a new SessionTag object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfidence

`func (o *SessionTag) GetConfidence() float32`

GetConfidence returns the Confidence field if non-nil, zero value otherwise.

### GetConfidenceOk

`func (o *SessionTag) GetConfidenceOk() (*float32, bool)`

GetConfidenceOk returns a tuple with the Confidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidence

`func (o *SessionTag) SetConfidence(v float32)`

SetConfidence sets Confidence field to given value.

### HasConfidence

`func (o *SessionTag) HasConfidence() bool`

HasConfidence returns a boolean if a field has been set.

### GetContext

`func (o *SessionTag) GetContext() string`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *SessionTag) GetContextOk() (*string, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *SessionTag) SetContext(v string)`

SetContext sets Context field to given value.

### HasContext

`func (o *SessionTag) HasContext() bool`

HasContext returns a boolean if a field has been set.

### GetFilter

`func (o *SessionTag) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SessionTag) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SessionTag) SetFilter(v string)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SessionTag) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetId

`func (o *SessionTag) GetId() SessionTagId`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SessionTag) GetIdOk() (*SessionTagId, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SessionTag) SetId(v SessionTagId)`

SetId sets Id field to given value.

### HasId

`func (o *SessionTag) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRatingKey

`func (o *SessionTag) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *SessionTag) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *SessionTag) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *SessionTag) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetRole

`func (o *SessionTag) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *SessionTag) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *SessionTag) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *SessionTag) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetTag

`func (o *SessionTag) GetTag() string`

GetTag returns the Tag field if non-nil, zero value otherwise.

### GetTagOk

`func (o *SessionTag) GetTagOk() (*string, bool)`

GetTagOk returns a tuple with the Tag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTag

`func (o *SessionTag) SetTag(v string)`

SetTag sets Tag field to given value.


### GetTagKey

`func (o *SessionTag) GetTagKey() string`

GetTagKey returns the TagKey field if non-nil, zero value otherwise.

### GetTagKeyOk

`func (o *SessionTag) GetTagKeyOk() (*string, bool)`

GetTagKeyOk returns a tuple with the TagKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagKey

`func (o *SessionTag) SetTagKey(v string)`

SetTagKey sets TagKey field to given value.

### HasTagKey

`func (o *SessionTag) HasTagKey() bool`

HasTagKey returns a boolean if a field has been set.

### GetTagType

`func (o *SessionTag) GetTagType() int32`

GetTagType returns the TagType field if non-nil, zero value otherwise.

### GetTagTypeOk

`func (o *SessionTag) GetTagTypeOk() (*int32, bool)`

GetTagTypeOk returns a tuple with the TagType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagType

`func (o *SessionTag) SetTagType(v int32)`

SetTagType sets TagType field to given value.

### HasTagType

`func (o *SessionTag) HasTagType() bool`

HasTagType returns a boolean if a field has been set.

### GetThumb

`func (o *SessionTag) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *SessionTag) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *SessionTag) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *SessionTag) HasThumb() bool`

HasThumb returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


