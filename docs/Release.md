# Release

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Added** | Pointer to **string** | A list of what has been added in this version | [optional] 
**DownloadURL** | Pointer to **string** | The URL of where this update is available | [optional] 
**Fixed** | Pointer to **string** | A list of what has been fixed in this version | [optional] 
**Key** | Pointer to **string** | The URL key of the update | [optional] 
**State** | Pointer to [**ReleaseState**](ReleaseState.md) | The status of this update.  - available - This release is available - downloading - This release is downloading - downloaded - This release has been downloaded - installing - This release is installing - tonight - This release will be installed tonight - skipped - This release has been skipped - error - This release has an error - notify - This release is only notifying it is available (typically because it cannot be installed on this setup) - done - This release is complete | [optional] 
**Version** | Pointer to **string** | The version available | [optional] 

## Methods

### NewRelease

`func NewRelease() *Release`

NewRelease instantiates a new Release object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReleaseWithDefaults

`func NewReleaseWithDefaults() *Release`

NewReleaseWithDefaults instantiates a new Release object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdded

`func (o *Release) GetAdded() string`

GetAdded returns the Added field if non-nil, zero value otherwise.

### GetAddedOk

`func (o *Release) GetAddedOk() (*string, bool)`

GetAddedOk returns a tuple with the Added field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdded

`func (o *Release) SetAdded(v string)`

SetAdded sets Added field to given value.

### HasAdded

`func (o *Release) HasAdded() bool`

HasAdded returns a boolean if a field has been set.

### GetDownloadURL

`func (o *Release) GetDownloadURL() string`

GetDownloadURL returns the DownloadURL field if non-nil, zero value otherwise.

### GetDownloadURLOk

`func (o *Release) GetDownloadURLOk() (*string, bool)`

GetDownloadURLOk returns a tuple with the DownloadURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadURL

`func (o *Release) SetDownloadURL(v string)`

SetDownloadURL sets DownloadURL field to given value.

### HasDownloadURL

`func (o *Release) HasDownloadURL() bool`

HasDownloadURL returns a boolean if a field has been set.

### GetFixed

`func (o *Release) GetFixed() string`

GetFixed returns the Fixed field if non-nil, zero value otherwise.

### GetFixedOk

`func (o *Release) GetFixedOk() (*string, bool)`

GetFixedOk returns a tuple with the Fixed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixed

`func (o *Release) SetFixed(v string)`

SetFixed sets Fixed field to given value.

### HasFixed

`func (o *Release) HasFixed() bool`

HasFixed returns a boolean if a field has been set.

### GetKey

`func (o *Release) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Release) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Release) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Release) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetState

`func (o *Release) GetState() ReleaseState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *Release) GetStateOk() (*ReleaseState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *Release) SetState(v ReleaseState)`

SetState sets State field to given value.

### HasState

`func (o *Release) HasState() bool`

HasState returns a boolean if a field has been set.

### GetVersion

`func (o *Release) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *Release) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *Release) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *Release) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


