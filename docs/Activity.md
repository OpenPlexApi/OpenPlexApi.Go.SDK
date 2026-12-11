# Activity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | A user-friendly title for this activity | [optional] 
**Type** | Pointer to **string** | The type of activity | [optional] 
**Cancellable** | Pointer to **bool** | Indicates whether this activity can be cancelled | [optional] 
**Context** | Pointer to **map[string]interface{}** | An object with additional values | [optional] 
**Progress** | Pointer to **float32** | A progress percentage.  A value of -1 means the progress is indeterminate | [optional] 
**Response** | Pointer to **map[string]interface{}** | An object with the response to the async opperation | [optional] 
**Subtitle** | Pointer to **string** | A user-friendly sub-title for this activity | [optional] 
**UserID** | Pointer to **int32** | The user this activity belongs to | [optional] 
**Uuid** | Pointer to **string** | The ID of the activity | [optional] 

## Methods

### NewActivity

`func NewActivity() *Activity`

NewActivity instantiates a new Activity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivityWithDefaults

`func NewActivityWithDefaults() *Activity`

NewActivityWithDefaults instantiates a new Activity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Activity) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Activity) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Activity) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Activity) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Activity) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Activity) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Activity) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Activity) HasType() bool`

HasType returns a boolean if a field has been set.

### GetCancellable

`func (o *Activity) GetCancellable() bool`

GetCancellable returns the Cancellable field if non-nil, zero value otherwise.

### GetCancellableOk

`func (o *Activity) GetCancellableOk() (*bool, bool)`

GetCancellableOk returns a tuple with the Cancellable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancellable

`func (o *Activity) SetCancellable(v bool)`

SetCancellable sets Cancellable field to given value.

### HasCancellable

`func (o *Activity) HasCancellable() bool`

HasCancellable returns a boolean if a field has been set.

### GetContext

`func (o *Activity) GetContext() map[string]interface{}`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *Activity) GetContextOk() (*map[string]interface{}, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *Activity) SetContext(v map[string]interface{})`

SetContext sets Context field to given value.

### HasContext

`func (o *Activity) HasContext() bool`

HasContext returns a boolean if a field has been set.

### GetProgress

`func (o *Activity) GetProgress() float32`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *Activity) GetProgressOk() (*float32, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *Activity) SetProgress(v float32)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *Activity) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### GetResponse

`func (o *Activity) GetResponse() map[string]interface{}`

GetResponse returns the Response field if non-nil, zero value otherwise.

### GetResponseOk

`func (o *Activity) GetResponseOk() (*map[string]interface{}, bool)`

GetResponseOk returns a tuple with the Response field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponse

`func (o *Activity) SetResponse(v map[string]interface{})`

SetResponse sets Response field to given value.

### HasResponse

`func (o *Activity) HasResponse() bool`

HasResponse returns a boolean if a field has been set.

### GetSubtitle

`func (o *Activity) GetSubtitle() string`

GetSubtitle returns the Subtitle field if non-nil, zero value otherwise.

### GetSubtitleOk

`func (o *Activity) GetSubtitleOk() (*string, bool)`

GetSubtitleOk returns a tuple with the Subtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitle

`func (o *Activity) SetSubtitle(v string)`

SetSubtitle sets Subtitle field to given value.

### HasSubtitle

`func (o *Activity) HasSubtitle() bool`

HasSubtitle returns a boolean if a field has been set.

### GetUserID

`func (o *Activity) GetUserID() int32`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *Activity) GetUserIDOk() (*int32, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *Activity) SetUserID(v int32)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *Activity) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetUuid

`func (o *Activity) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *Activity) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *Activity) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *Activity) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


