# LegacySharingSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowSync** | Pointer to **string** | Sharing permission encoded as the strings &#39;0&#39; (disabled) or &#39;1&#39; (enabled) by the legacy sharing client. | [optional] 
**AllowCameraUpload** | Pointer to **string** | Sharing permission encoded as the strings &#39;0&#39; (disabled) or &#39;1&#39; (enabled) by the legacy sharing client. | [optional] 
**AllowChannels** | Pointer to **string** | Sharing permission encoded as the strings &#39;0&#39; (disabled) or &#39;1&#39; (enabled) by the legacy sharing client. | [optional] 
**FilterMovies** | Pointer to **string** | Serialized sharing filter produced by the Plex account client. An empty string clears the filter; this is not a JSON object. | [optional] 
**FilterTelevision** | Pointer to **string** | Serialized sharing filter produced by the Plex account client. An empty string clears the filter; this is not a JSON object. | [optional] 
**FilterMusic** | Pointer to **string** | Serialized sharing filter produced by the Plex account client. An empty string clears the filter; this is not a JSON object. | [optional] 

## Methods

### NewLegacySharingSettings

`func NewLegacySharingSettings() *LegacySharingSettings`

NewLegacySharingSettings instantiates a new LegacySharingSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacySharingSettingsWithDefaults

`func NewLegacySharingSettingsWithDefaults() *LegacySharingSettings`

NewLegacySharingSettingsWithDefaults instantiates a new LegacySharingSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowSync

`func (o *LegacySharingSettings) GetAllowSync() string`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *LegacySharingSettings) GetAllowSyncOk() (*string, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *LegacySharingSettings) SetAllowSync(v string)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *LegacySharingSettings) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetAllowCameraUpload

`func (o *LegacySharingSettings) GetAllowCameraUpload() string`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *LegacySharingSettings) GetAllowCameraUploadOk() (*string, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *LegacySharingSettings) SetAllowCameraUpload(v string)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.

### HasAllowCameraUpload

`func (o *LegacySharingSettings) HasAllowCameraUpload() bool`

HasAllowCameraUpload returns a boolean if a field has been set.

### GetAllowChannels

`func (o *LegacySharingSettings) GetAllowChannels() string`

GetAllowChannels returns the AllowChannels field if non-nil, zero value otherwise.

### GetAllowChannelsOk

`func (o *LegacySharingSettings) GetAllowChannelsOk() (*string, bool)`

GetAllowChannelsOk returns a tuple with the AllowChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannels

`func (o *LegacySharingSettings) SetAllowChannels(v string)`

SetAllowChannels sets AllowChannels field to given value.

### HasAllowChannels

`func (o *LegacySharingSettings) HasAllowChannels() bool`

HasAllowChannels returns a boolean if a field has been set.

### GetFilterMovies

`func (o *LegacySharingSettings) GetFilterMovies() string`

GetFilterMovies returns the FilterMovies field if non-nil, zero value otherwise.

### GetFilterMoviesOk

`func (o *LegacySharingSettings) GetFilterMoviesOk() (*string, bool)`

GetFilterMoviesOk returns a tuple with the FilterMovies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterMovies

`func (o *LegacySharingSettings) SetFilterMovies(v string)`

SetFilterMovies sets FilterMovies field to given value.

### HasFilterMovies

`func (o *LegacySharingSettings) HasFilterMovies() bool`

HasFilterMovies returns a boolean if a field has been set.

### GetFilterTelevision

`func (o *LegacySharingSettings) GetFilterTelevision() string`

GetFilterTelevision returns the FilterTelevision field if non-nil, zero value otherwise.

### GetFilterTelevisionOk

`func (o *LegacySharingSettings) GetFilterTelevisionOk() (*string, bool)`

GetFilterTelevisionOk returns a tuple with the FilterTelevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterTelevision

`func (o *LegacySharingSettings) SetFilterTelevision(v string)`

SetFilterTelevision sets FilterTelevision field to given value.

### HasFilterTelevision

`func (o *LegacySharingSettings) HasFilterTelevision() bool`

HasFilterTelevision returns a boolean if a field has been set.

### GetFilterMusic

`func (o *LegacySharingSettings) GetFilterMusic() string`

GetFilterMusic returns the FilterMusic field if non-nil, zero value otherwise.

### GetFilterMusicOk

`func (o *LegacySharingSettings) GetFilterMusicOk() (*string, bool)`

GetFilterMusicOk returns a tuple with the FilterMusic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterMusic

`func (o *LegacySharingSettings) SetFilterMusic(v string)`

SetFilterMusic sets FilterMusic field to given value.

### HasFilterMusic

`func (o *LegacySharingSettings) HasFilterMusic() bool`

HasFilterMusic returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


