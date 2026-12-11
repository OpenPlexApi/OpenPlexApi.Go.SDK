# Session

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Title of the media being played. | [optional] 
**Bandwidth** | Pointer to **int32** | The bandwidth used by this client&#39;s playback in kbps | [optional] 
**Id** | Pointer to **string** | The id of the playback session | [optional] 
**Location** | Pointer to [**PlaybackSessionLocation**](PlaybackSessionLocation.md) |  | [optional] 
**SessionKey** | Pointer to **string** | Unique session key for this playback session. | [optional] 
**UserID** | Pointer to **int32** | ID of the user owning this session. | [optional] 
**Uuid** | Pointer to **string** | UUID of the playback session. | [optional] 

## Methods

### NewSession

`func NewSession() *Session`

NewSession instantiates a new Session object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSessionWithDefaults

`func NewSessionWithDefaults() *Session`

NewSessionWithDefaults instantiates a new Session object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Session) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Session) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Session) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Session) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetBandwidth

`func (o *Session) GetBandwidth() int32`

GetBandwidth returns the Bandwidth field if non-nil, zero value otherwise.

### GetBandwidthOk

`func (o *Session) GetBandwidthOk() (*int32, bool)`

GetBandwidthOk returns a tuple with the Bandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidth

`func (o *Session) SetBandwidth(v int32)`

SetBandwidth sets Bandwidth field to given value.

### HasBandwidth

`func (o *Session) HasBandwidth() bool`

HasBandwidth returns a boolean if a field has been set.

### GetId

`func (o *Session) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Session) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Session) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Session) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLocation

`func (o *Session) GetLocation() PlaybackSessionLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *Session) GetLocationOk() (*PlaybackSessionLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *Session) SetLocation(v PlaybackSessionLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *Session) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetSessionKey

`func (o *Session) GetSessionKey() string`

GetSessionKey returns the SessionKey field if non-nil, zero value otherwise.

### GetSessionKeyOk

`func (o *Session) GetSessionKeyOk() (*string, bool)`

GetSessionKeyOk returns a tuple with the SessionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionKey

`func (o *Session) SetSessionKey(v string)`

SetSessionKey sets SessionKey field to given value.

### HasSessionKey

`func (o *Session) HasSessionKey() bool`

HasSessionKey returns a boolean if a field has been set.

### GetUserID

`func (o *Session) GetUserID() int32`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *Session) GetUserIDOk() (*int32, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *Session) SetUserID(v int32)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *Session) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetUuid

`func (o *Session) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *Session) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *Session) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *Session) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


