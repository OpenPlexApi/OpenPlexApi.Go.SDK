# UpdaterStatusResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoUpdateVersion** | Pointer to **int32** | The version of the updater (currently &#x60;1&#x60;). | [optional] 
**CanInstall** | Pointer to **bool** | Whether this installation supports updating through these endpoints. | [optional] 
**CheckedAt** | Pointer to **int32** | The last time an update check was performed. | [optional] 
**DownloadURL** | Pointer to **string** | Where the update is available. | [optional] 
**Release** | Pointer to [**[]Release**](Release.md) |  | [optional] 
**Status** | Pointer to **int32** | Current error code; zero means no error. | [optional] 

## Methods

### NewUpdaterStatusResponseMediaContainer

`func NewUpdaterStatusResponseMediaContainer() *UpdaterStatusResponseMediaContainer`

NewUpdaterStatusResponseMediaContainer instantiates a new UpdaterStatusResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdaterStatusResponseMediaContainerWithDefaults

`func NewUpdaterStatusResponseMediaContainerWithDefaults() *UpdaterStatusResponseMediaContainer`

NewUpdaterStatusResponseMediaContainerWithDefaults instantiates a new UpdaterStatusResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoUpdateVersion

`func (o *UpdaterStatusResponseMediaContainer) GetAutoUpdateVersion() int32`

GetAutoUpdateVersion returns the AutoUpdateVersion field if non-nil, zero value otherwise.

### GetAutoUpdateVersionOk

`func (o *UpdaterStatusResponseMediaContainer) GetAutoUpdateVersionOk() (*int32, bool)`

GetAutoUpdateVersionOk returns a tuple with the AutoUpdateVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoUpdateVersion

`func (o *UpdaterStatusResponseMediaContainer) SetAutoUpdateVersion(v int32)`

SetAutoUpdateVersion sets AutoUpdateVersion field to given value.

### HasAutoUpdateVersion

`func (o *UpdaterStatusResponseMediaContainer) HasAutoUpdateVersion() bool`

HasAutoUpdateVersion returns a boolean if a field has been set.

### GetCanInstall

`func (o *UpdaterStatusResponseMediaContainer) GetCanInstall() bool`

GetCanInstall returns the CanInstall field if non-nil, zero value otherwise.

### GetCanInstallOk

`func (o *UpdaterStatusResponseMediaContainer) GetCanInstallOk() (*bool, bool)`

GetCanInstallOk returns a tuple with the CanInstall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanInstall

`func (o *UpdaterStatusResponseMediaContainer) SetCanInstall(v bool)`

SetCanInstall sets CanInstall field to given value.

### HasCanInstall

`func (o *UpdaterStatusResponseMediaContainer) HasCanInstall() bool`

HasCanInstall returns a boolean if a field has been set.

### GetCheckedAt

`func (o *UpdaterStatusResponseMediaContainer) GetCheckedAt() int32`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *UpdaterStatusResponseMediaContainer) GetCheckedAtOk() (*int32, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *UpdaterStatusResponseMediaContainer) SetCheckedAt(v int32)`

SetCheckedAt sets CheckedAt field to given value.

### HasCheckedAt

`func (o *UpdaterStatusResponseMediaContainer) HasCheckedAt() bool`

HasCheckedAt returns a boolean if a field has been set.

### GetDownloadURL

`func (o *UpdaterStatusResponseMediaContainer) GetDownloadURL() string`

GetDownloadURL returns the DownloadURL field if non-nil, zero value otherwise.

### GetDownloadURLOk

`func (o *UpdaterStatusResponseMediaContainer) GetDownloadURLOk() (*string, bool)`

GetDownloadURLOk returns a tuple with the DownloadURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadURL

`func (o *UpdaterStatusResponseMediaContainer) SetDownloadURL(v string)`

SetDownloadURL sets DownloadURL field to given value.

### HasDownloadURL

`func (o *UpdaterStatusResponseMediaContainer) HasDownloadURL() bool`

HasDownloadURL returns a boolean if a field has been set.

### GetRelease

`func (o *UpdaterStatusResponseMediaContainer) GetRelease() []Release`

GetRelease returns the Release field if non-nil, zero value otherwise.

### GetReleaseOk

`func (o *UpdaterStatusResponseMediaContainer) GetReleaseOk() (*[]Release, bool)`

GetReleaseOk returns a tuple with the Release field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelease

`func (o *UpdaterStatusResponseMediaContainer) SetRelease(v []Release)`

SetRelease sets Release field to given value.

### HasRelease

`func (o *UpdaterStatusResponseMediaContainer) HasRelease() bool`

HasRelease returns a boolean if a field has been set.

### GetStatus

`func (o *UpdaterStatusResponseMediaContainer) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UpdaterStatusResponseMediaContainer) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UpdaterStatusResponseMediaContainer) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *UpdaterStatusResponseMediaContainer) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


