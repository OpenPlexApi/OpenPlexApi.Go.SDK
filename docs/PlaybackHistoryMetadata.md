# PlaybackHistoryMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of the item played | [optional] 
**Type** | Pointer to **string** | The metadata type of the item played | [optional] 
**AccountID** | Pointer to **int32** | The account id of this playback | [optional] 
**DeviceID** | Pointer to **int32** | The device id which played the item | [optional] 
**GrandparentRatingKey** | Pointer to **string** | The rating key of the grandparent item | [optional] 
**GrandparentTitle** | Pointer to **string** | The title of the grandparent item (e.g. show name for an episode) | [optional] 
**HistoryKey** | Pointer to **string** | The key for this individual history item | [optional] 
**Index** | Pointer to **int32** | The index of the item (e.g. episode number) | [optional] 
**Key** | Pointer to **string** | The metadata key for the item played | [optional] 
**LibrarySectionID** | Pointer to **string** | The library section id containing the item played | [optional] 
**OriginallyAvailableAt** | Pointer to **string** | The originally available at of the item played | [optional] 
**ParentIndex** | Pointer to **int32** | The index of the parent item (e.g. season number) | [optional] 
**ParentTitle** | Pointer to **string** | The title of the parent item (e.g. season name for an episode) | [optional] 
**RatingKey** | Pointer to **string** | The rating key for the item played | [optional] 
**Thumb** | Pointer to **string** | The thumb of the item played | [optional] 
**ViewedAt** | Pointer to **int32** | The time when the item was played | [optional] 
**ParentKey** | Pointer to **string** | The &#x60;key&#x60; of the parent | [optional] 
**GrandparentKey** | Pointer to **string** | The &#x60;key&#x60; of the grandparent | [optional] 
**ParentThumb** | Pointer to **string** | The &#x60;thumb&#x60; of the parent | [optional] 
**GrandparentThumb** | Pointer to **string** | The &#x60;thumb&#x60; of the grandparent | [optional] 
**GrandparentArt** | Pointer to **string** | The &#x60;art&#x60; of the grandparent | [optional] 

## Methods

### NewPlaybackHistoryMetadata

`func NewPlaybackHistoryMetadata() *PlaybackHistoryMetadata`

NewPlaybackHistoryMetadata instantiates a new PlaybackHistoryMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaybackHistoryMetadataWithDefaults

`func NewPlaybackHistoryMetadataWithDefaults() *PlaybackHistoryMetadata`

NewPlaybackHistoryMetadataWithDefaults instantiates a new PlaybackHistoryMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *PlaybackHistoryMetadata) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PlaybackHistoryMetadata) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PlaybackHistoryMetadata) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *PlaybackHistoryMetadata) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *PlaybackHistoryMetadata) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PlaybackHistoryMetadata) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PlaybackHistoryMetadata) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *PlaybackHistoryMetadata) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAccountID

`func (o *PlaybackHistoryMetadata) GetAccountID() int32`

GetAccountID returns the AccountID field if non-nil, zero value otherwise.

### GetAccountIDOk

`func (o *PlaybackHistoryMetadata) GetAccountIDOk() (*int32, bool)`

GetAccountIDOk returns a tuple with the AccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountID

`func (o *PlaybackHistoryMetadata) SetAccountID(v int32)`

SetAccountID sets AccountID field to given value.

### HasAccountID

`func (o *PlaybackHistoryMetadata) HasAccountID() bool`

HasAccountID returns a boolean if a field has been set.

### GetDeviceID

`func (o *PlaybackHistoryMetadata) GetDeviceID() int32`

GetDeviceID returns the DeviceID field if non-nil, zero value otherwise.

### GetDeviceIDOk

`func (o *PlaybackHistoryMetadata) GetDeviceIDOk() (*int32, bool)`

GetDeviceIDOk returns a tuple with the DeviceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceID

`func (o *PlaybackHistoryMetadata) SetDeviceID(v int32)`

SetDeviceID sets DeviceID field to given value.

### HasDeviceID

`func (o *PlaybackHistoryMetadata) HasDeviceID() bool`

HasDeviceID returns a boolean if a field has been set.

### GetGrandparentRatingKey

`func (o *PlaybackHistoryMetadata) GetGrandparentRatingKey() string`

GetGrandparentRatingKey returns the GrandparentRatingKey field if non-nil, zero value otherwise.

### GetGrandparentRatingKeyOk

`func (o *PlaybackHistoryMetadata) GetGrandparentRatingKeyOk() (*string, bool)`

GetGrandparentRatingKeyOk returns a tuple with the GrandparentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentRatingKey

`func (o *PlaybackHistoryMetadata) SetGrandparentRatingKey(v string)`

SetGrandparentRatingKey sets GrandparentRatingKey field to given value.

### HasGrandparentRatingKey

`func (o *PlaybackHistoryMetadata) HasGrandparentRatingKey() bool`

HasGrandparentRatingKey returns a boolean if a field has been set.

### GetGrandparentTitle

`func (o *PlaybackHistoryMetadata) GetGrandparentTitle() string`

GetGrandparentTitle returns the GrandparentTitle field if non-nil, zero value otherwise.

### GetGrandparentTitleOk

`func (o *PlaybackHistoryMetadata) GetGrandparentTitleOk() (*string, bool)`

GetGrandparentTitleOk returns a tuple with the GrandparentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTitle

`func (o *PlaybackHistoryMetadata) SetGrandparentTitle(v string)`

SetGrandparentTitle sets GrandparentTitle field to given value.

### HasGrandparentTitle

`func (o *PlaybackHistoryMetadata) HasGrandparentTitle() bool`

HasGrandparentTitle returns a boolean if a field has been set.

### GetHistoryKey

`func (o *PlaybackHistoryMetadata) GetHistoryKey() string`

GetHistoryKey returns the HistoryKey field if non-nil, zero value otherwise.

### GetHistoryKeyOk

`func (o *PlaybackHistoryMetadata) GetHistoryKeyOk() (*string, bool)`

GetHistoryKeyOk returns a tuple with the HistoryKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistoryKey

`func (o *PlaybackHistoryMetadata) SetHistoryKey(v string)`

SetHistoryKey sets HistoryKey field to given value.

### HasHistoryKey

`func (o *PlaybackHistoryMetadata) HasHistoryKey() bool`

HasHistoryKey returns a boolean if a field has been set.

### GetIndex

`func (o *PlaybackHistoryMetadata) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *PlaybackHistoryMetadata) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *PlaybackHistoryMetadata) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *PlaybackHistoryMetadata) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetKey

`func (o *PlaybackHistoryMetadata) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *PlaybackHistoryMetadata) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *PlaybackHistoryMetadata) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *PlaybackHistoryMetadata) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *PlaybackHistoryMetadata) GetLibrarySectionID() string`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *PlaybackHistoryMetadata) GetLibrarySectionIDOk() (*string, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *PlaybackHistoryMetadata) SetLibrarySectionID(v string)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *PlaybackHistoryMetadata) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetOriginallyAvailableAt

`func (o *PlaybackHistoryMetadata) GetOriginallyAvailableAt() string`

GetOriginallyAvailableAt returns the OriginallyAvailableAt field if non-nil, zero value otherwise.

### GetOriginallyAvailableAtOk

`func (o *PlaybackHistoryMetadata) GetOriginallyAvailableAtOk() (*string, bool)`

GetOriginallyAvailableAtOk returns a tuple with the OriginallyAvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginallyAvailableAt

`func (o *PlaybackHistoryMetadata) SetOriginallyAvailableAt(v string)`

SetOriginallyAvailableAt sets OriginallyAvailableAt field to given value.

### HasOriginallyAvailableAt

`func (o *PlaybackHistoryMetadata) HasOriginallyAvailableAt() bool`

HasOriginallyAvailableAt returns a boolean if a field has been set.

### GetParentIndex

`func (o *PlaybackHistoryMetadata) GetParentIndex() int32`

GetParentIndex returns the ParentIndex field if non-nil, zero value otherwise.

### GetParentIndexOk

`func (o *PlaybackHistoryMetadata) GetParentIndexOk() (*int32, bool)`

GetParentIndexOk returns a tuple with the ParentIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentIndex

`func (o *PlaybackHistoryMetadata) SetParentIndex(v int32)`

SetParentIndex sets ParentIndex field to given value.

### HasParentIndex

`func (o *PlaybackHistoryMetadata) HasParentIndex() bool`

HasParentIndex returns a boolean if a field has been set.

### GetParentTitle

`func (o *PlaybackHistoryMetadata) GetParentTitle() string`

GetParentTitle returns the ParentTitle field if non-nil, zero value otherwise.

### GetParentTitleOk

`func (o *PlaybackHistoryMetadata) GetParentTitleOk() (*string, bool)`

GetParentTitleOk returns a tuple with the ParentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentTitle

`func (o *PlaybackHistoryMetadata) SetParentTitle(v string)`

SetParentTitle sets ParentTitle field to given value.

### HasParentTitle

`func (o *PlaybackHistoryMetadata) HasParentTitle() bool`

HasParentTitle returns a boolean if a field has been set.

### GetRatingKey

`func (o *PlaybackHistoryMetadata) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *PlaybackHistoryMetadata) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *PlaybackHistoryMetadata) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *PlaybackHistoryMetadata) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetThumb

`func (o *PlaybackHistoryMetadata) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *PlaybackHistoryMetadata) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *PlaybackHistoryMetadata) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *PlaybackHistoryMetadata) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetViewedAt

`func (o *PlaybackHistoryMetadata) GetViewedAt() int32`

GetViewedAt returns the ViewedAt field if non-nil, zero value otherwise.

### GetViewedAtOk

`func (o *PlaybackHistoryMetadata) GetViewedAtOk() (*int32, bool)`

GetViewedAtOk returns a tuple with the ViewedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewedAt

`func (o *PlaybackHistoryMetadata) SetViewedAt(v int32)`

SetViewedAt sets ViewedAt field to given value.

### HasViewedAt

`func (o *PlaybackHistoryMetadata) HasViewedAt() bool`

HasViewedAt returns a boolean if a field has been set.

### GetParentKey

`func (o *PlaybackHistoryMetadata) GetParentKey() string`

GetParentKey returns the ParentKey field if non-nil, zero value otherwise.

### GetParentKeyOk

`func (o *PlaybackHistoryMetadata) GetParentKeyOk() (*string, bool)`

GetParentKeyOk returns a tuple with the ParentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentKey

`func (o *PlaybackHistoryMetadata) SetParentKey(v string)`

SetParentKey sets ParentKey field to given value.

### HasParentKey

`func (o *PlaybackHistoryMetadata) HasParentKey() bool`

HasParentKey returns a boolean if a field has been set.

### GetGrandparentKey

`func (o *PlaybackHistoryMetadata) GetGrandparentKey() string`

GetGrandparentKey returns the GrandparentKey field if non-nil, zero value otherwise.

### GetGrandparentKeyOk

`func (o *PlaybackHistoryMetadata) GetGrandparentKeyOk() (*string, bool)`

GetGrandparentKeyOk returns a tuple with the GrandparentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentKey

`func (o *PlaybackHistoryMetadata) SetGrandparentKey(v string)`

SetGrandparentKey sets GrandparentKey field to given value.

### HasGrandparentKey

`func (o *PlaybackHistoryMetadata) HasGrandparentKey() bool`

HasGrandparentKey returns a boolean if a field has been set.

### GetParentThumb

`func (o *PlaybackHistoryMetadata) GetParentThumb() string`

GetParentThumb returns the ParentThumb field if non-nil, zero value otherwise.

### GetParentThumbOk

`func (o *PlaybackHistoryMetadata) GetParentThumbOk() (*string, bool)`

GetParentThumbOk returns a tuple with the ParentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentThumb

`func (o *PlaybackHistoryMetadata) SetParentThumb(v string)`

SetParentThumb sets ParentThumb field to given value.

### HasParentThumb

`func (o *PlaybackHistoryMetadata) HasParentThumb() bool`

HasParentThumb returns a boolean if a field has been set.

### GetGrandparentThumb

`func (o *PlaybackHistoryMetadata) GetGrandparentThumb() string`

GetGrandparentThumb returns the GrandparentThumb field if non-nil, zero value otherwise.

### GetGrandparentThumbOk

`func (o *PlaybackHistoryMetadata) GetGrandparentThumbOk() (*string, bool)`

GetGrandparentThumbOk returns a tuple with the GrandparentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentThumb

`func (o *PlaybackHistoryMetadata) SetGrandparentThumb(v string)`

SetGrandparentThumb sets GrandparentThumb field to given value.

### HasGrandparentThumb

`func (o *PlaybackHistoryMetadata) HasGrandparentThumb() bool`

HasGrandparentThumb returns a boolean if a field has been set.

### GetGrandparentArt

`func (o *PlaybackHistoryMetadata) GetGrandparentArt() string`

GetGrandparentArt returns the GrandparentArt field if non-nil, zero value otherwise.

### GetGrandparentArtOk

`func (o *PlaybackHistoryMetadata) GetGrandparentArtOk() (*string, bool)`

GetGrandparentArtOk returns a tuple with the GrandparentArt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentArt

`func (o *PlaybackHistoryMetadata) SetGrandparentArt(v string)`

SetGrandparentArt sets GrandparentArt field to given value.

### HasGrandparentArt

`func (o *PlaybackHistoryMetadata) HasGrandparentArt() bool`

HasGrandparentArt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


