# NotificationContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **string** | The notification type | [optional] 
**PlaySessionStateNotification** | Pointer to [**[]PlaySessionStateNotification**](PlaySessionStateNotification.md) |  | [optional] 
**ReachabilityNotification** | Pointer to [**[]ReachabilityNotification**](ReachabilityNotification.md) |  | [optional] 
**Size** | Pointer to **int32** | Number of notifications | [optional] 
**StatusNotification** | Pointer to [**[]StatusNotification**](StatusNotification.md) |  | [optional] 
**TimelineEntry** | Pointer to [**[]TimelineEntry**](TimelineEntry.md) |  | [optional] 

## Methods

### NewNotificationContainer

`func NewNotificationContainer() *NotificationContainer`

NewNotificationContainer instantiates a new NotificationContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationContainerWithDefaults

`func NewNotificationContainerWithDefaults() *NotificationContainer`

NewNotificationContainerWithDefaults instantiates a new NotificationContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *NotificationContainer) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NotificationContainer) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NotificationContainer) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *NotificationContainer) HasType() bool`

HasType returns a boolean if a field has been set.

### GetPlaySessionStateNotification

`func (o *NotificationContainer) GetPlaySessionStateNotification() []PlaySessionStateNotification`

GetPlaySessionStateNotification returns the PlaySessionStateNotification field if non-nil, zero value otherwise.

### GetPlaySessionStateNotificationOk

`func (o *NotificationContainer) GetPlaySessionStateNotificationOk() (*[]PlaySessionStateNotification, bool)`

GetPlaySessionStateNotificationOk returns a tuple with the PlaySessionStateNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaySessionStateNotification

`func (o *NotificationContainer) SetPlaySessionStateNotification(v []PlaySessionStateNotification)`

SetPlaySessionStateNotification sets PlaySessionStateNotification field to given value.

### HasPlaySessionStateNotification

`func (o *NotificationContainer) HasPlaySessionStateNotification() bool`

HasPlaySessionStateNotification returns a boolean if a field has been set.

### GetReachabilityNotification

`func (o *NotificationContainer) GetReachabilityNotification() []ReachabilityNotification`

GetReachabilityNotification returns the ReachabilityNotification field if non-nil, zero value otherwise.

### GetReachabilityNotificationOk

`func (o *NotificationContainer) GetReachabilityNotificationOk() (*[]ReachabilityNotification, bool)`

GetReachabilityNotificationOk returns a tuple with the ReachabilityNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReachabilityNotification

`func (o *NotificationContainer) SetReachabilityNotification(v []ReachabilityNotification)`

SetReachabilityNotification sets ReachabilityNotification field to given value.

### HasReachabilityNotification

`func (o *NotificationContainer) HasReachabilityNotification() bool`

HasReachabilityNotification returns a boolean if a field has been set.

### GetSize

`func (o *NotificationContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *NotificationContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *NotificationContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *NotificationContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetStatusNotification

`func (o *NotificationContainer) GetStatusNotification() []StatusNotification`

GetStatusNotification returns the StatusNotification field if non-nil, zero value otherwise.

### GetStatusNotificationOk

`func (o *NotificationContainer) GetStatusNotificationOk() (*[]StatusNotification, bool)`

GetStatusNotificationOk returns a tuple with the StatusNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusNotification

`func (o *NotificationContainer) SetStatusNotification(v []StatusNotification)`

SetStatusNotification sets StatusNotification field to given value.

### HasStatusNotification

`func (o *NotificationContainer) HasStatusNotification() bool`

HasStatusNotification returns a boolean if a field has been set.

### GetTimelineEntry

`func (o *NotificationContainer) GetTimelineEntry() []TimelineEntry`

GetTimelineEntry returns the TimelineEntry field if non-nil, zero value otherwise.

### GetTimelineEntryOk

`func (o *NotificationContainer) GetTimelineEntryOk() (*[]TimelineEntry, bool)`

GetTimelineEntryOk returns a tuple with the TimelineEntry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimelineEntry

`func (o *NotificationContainer) SetTimelineEntry(v []TimelineEntry)`

SetTimelineEntry sets TimelineEntry field to given value.

### HasTimelineEntry

`func (o *NotificationContainer) HasTimelineEntry() bool`

HasTimelineEntry returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


