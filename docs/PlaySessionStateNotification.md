# PlaySessionStateNotification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Controllable** | Pointer to **string** |  | [optional] 
**GuidValue** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**PlayQueueID** | Pointer to **int32** |  | [optional] 
**PlayQueueItemID** | Pointer to **int32** |  | [optional] 
**RatingKey** | Pointer to **string** |  | [optional] 
**SessionKey** | Pointer to **string** |  | [optional] 
**State** | Pointer to [**PlaySessionState**](PlaySessionState.md) |  | [optional] 
**TranscodeSession** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**ViewOffset** | Pointer to **int32** |  | [optional] 

## Methods

### NewPlaySessionStateNotification

`func NewPlaySessionStateNotification() *PlaySessionStateNotification`

NewPlaySessionStateNotification instantiates a new PlaySessionStateNotification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaySessionStateNotificationWithDefaults

`func NewPlaySessionStateNotificationWithDefaults() *PlaySessionStateNotification`

NewPlaySessionStateNotificationWithDefaults instantiates a new PlaySessionStateNotification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetControllable

`func (o *PlaySessionStateNotification) GetControllable() string`

GetControllable returns the Controllable field if non-nil, zero value otherwise.

### GetControllableOk

`func (o *PlaySessionStateNotification) GetControllableOk() (*string, bool)`

GetControllableOk returns a tuple with the Controllable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControllable

`func (o *PlaySessionStateNotification) SetControllable(v string)`

SetControllable sets Controllable field to given value.

### HasControllable

`func (o *PlaySessionStateNotification) HasControllable() bool`

HasControllable returns a boolean if a field has been set.

### GetGuidValue

`func (o *PlaySessionStateNotification) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *PlaySessionStateNotification) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *PlaySessionStateNotification) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *PlaySessionStateNotification) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetKey

`func (o *PlaySessionStateNotification) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *PlaySessionStateNotification) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *PlaySessionStateNotification) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *PlaySessionStateNotification) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetPlayQueueID

`func (o *PlaySessionStateNotification) GetPlayQueueID() int32`

GetPlayQueueID returns the PlayQueueID field if non-nil, zero value otherwise.

### GetPlayQueueIDOk

`func (o *PlaySessionStateNotification) GetPlayQueueIDOk() (*int32, bool)`

GetPlayQueueIDOk returns a tuple with the PlayQueueID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueID

`func (o *PlaySessionStateNotification) SetPlayQueueID(v int32)`

SetPlayQueueID sets PlayQueueID field to given value.

### HasPlayQueueID

`func (o *PlaySessionStateNotification) HasPlayQueueID() bool`

HasPlayQueueID returns a boolean if a field has been set.

### GetPlayQueueItemID

`func (o *PlaySessionStateNotification) GetPlayQueueItemID() int32`

GetPlayQueueItemID returns the PlayQueueItemID field if non-nil, zero value otherwise.

### GetPlayQueueItemIDOk

`func (o *PlaySessionStateNotification) GetPlayQueueItemIDOk() (*int32, bool)`

GetPlayQueueItemIDOk returns a tuple with the PlayQueueItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueItemID

`func (o *PlaySessionStateNotification) SetPlayQueueItemID(v int32)`

SetPlayQueueItemID sets PlayQueueItemID field to given value.

### HasPlayQueueItemID

`func (o *PlaySessionStateNotification) HasPlayQueueItemID() bool`

HasPlayQueueItemID returns a boolean if a field has been set.

### GetRatingKey

`func (o *PlaySessionStateNotification) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *PlaySessionStateNotification) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *PlaySessionStateNotification) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *PlaySessionStateNotification) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetSessionKey

`func (o *PlaySessionStateNotification) GetSessionKey() string`

GetSessionKey returns the SessionKey field if non-nil, zero value otherwise.

### GetSessionKeyOk

`func (o *PlaySessionStateNotification) GetSessionKeyOk() (*string, bool)`

GetSessionKeyOk returns a tuple with the SessionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionKey

`func (o *PlaySessionStateNotification) SetSessionKey(v string)`

SetSessionKey sets SessionKey field to given value.

### HasSessionKey

`func (o *PlaySessionStateNotification) HasSessionKey() bool`

HasSessionKey returns a boolean if a field has been set.

### GetState

`func (o *PlaySessionStateNotification) GetState() PlaySessionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *PlaySessionStateNotification) GetStateOk() (*PlaySessionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *PlaySessionStateNotification) SetState(v PlaySessionState)`

SetState sets State field to given value.

### HasState

`func (o *PlaySessionStateNotification) HasState() bool`

HasState returns a boolean if a field has been set.

### GetTranscodeSession

`func (o *PlaySessionStateNotification) GetTranscodeSession() string`

GetTranscodeSession returns the TranscodeSession field if non-nil, zero value otherwise.

### GetTranscodeSessionOk

`func (o *PlaySessionStateNotification) GetTranscodeSessionOk() (*string, bool)`

GetTranscodeSessionOk returns a tuple with the TranscodeSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeSession

`func (o *PlaySessionStateNotification) SetTranscodeSession(v string)`

SetTranscodeSession sets TranscodeSession field to given value.

### HasTranscodeSession

`func (o *PlaySessionStateNotification) HasTranscodeSession() bool`

HasTranscodeSession returns a boolean if a field has been set.

### GetUrl

`func (o *PlaySessionStateNotification) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *PlaySessionStateNotification) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *PlaySessionStateNotification) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *PlaySessionStateNotification) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetViewOffset

`func (o *PlaySessionStateNotification) GetViewOffset() int32`

GetViewOffset returns the ViewOffset field if non-nil, zero value otherwise.

### GetViewOffsetOk

`func (o *PlaySessionStateNotification) GetViewOffsetOk() (*int32, bool)`

GetViewOffsetOk returns a tuple with the ViewOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewOffset

`func (o *PlaySessionStateNotification) SetViewOffset(v int32)`

SetViewOffset sets ViewOffset field to given value.

### HasViewOffset

`func (o *PlaySessionStateNotification) HasViewOffset() bool`

HasViewOffset returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


