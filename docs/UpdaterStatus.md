# UpdaterStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckedAt** | Pointer to **int32** | Timestamp of the last update check. | [optional] 
**DownloadURL** | Pointer to **string** | The URL where the update is available. | [optional] 
**Release** | Pointer to [**[]Release**](Release.md) |  | [optional] 
**Status** | Pointer to **int32** | The current error code (0 means no error). | [optional] 

## Methods

### NewUpdaterStatus

`func NewUpdaterStatus() *UpdaterStatus`

NewUpdaterStatus instantiates a new UpdaterStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdaterStatusWithDefaults

`func NewUpdaterStatusWithDefaults() *UpdaterStatus`

NewUpdaterStatusWithDefaults instantiates a new UpdaterStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckedAt

`func (o *UpdaterStatus) GetCheckedAt() int32`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *UpdaterStatus) GetCheckedAtOk() (*int32, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *UpdaterStatus) SetCheckedAt(v int32)`

SetCheckedAt sets CheckedAt field to given value.

### HasCheckedAt

`func (o *UpdaterStatus) HasCheckedAt() bool`

HasCheckedAt returns a boolean if a field has been set.

### GetDownloadURL

`func (o *UpdaterStatus) GetDownloadURL() string`

GetDownloadURL returns the DownloadURL field if non-nil, zero value otherwise.

### GetDownloadURLOk

`func (o *UpdaterStatus) GetDownloadURLOk() (*string, bool)`

GetDownloadURLOk returns a tuple with the DownloadURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadURL

`func (o *UpdaterStatus) SetDownloadURL(v string)`

SetDownloadURL sets DownloadURL field to given value.

### HasDownloadURL

`func (o *UpdaterStatus) HasDownloadURL() bool`

HasDownloadURL returns a boolean if a field has been set.

### GetRelease

`func (o *UpdaterStatus) GetRelease() []Release`

GetRelease returns the Release field if non-nil, zero value otherwise.

### GetReleaseOk

`func (o *UpdaterStatus) GetReleaseOk() (*[]Release, bool)`

GetReleaseOk returns a tuple with the Release field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelease

`func (o *UpdaterStatus) SetRelease(v []Release)`

SetRelease sets Release field to given value.

### HasRelease

`func (o *UpdaterStatus) HasRelease() bool`

HasRelease returns a boolean if a field has been set.

### GetStatus

`func (o *UpdaterStatus) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UpdaterStatus) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UpdaterStatus) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *UpdaterStatus) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


