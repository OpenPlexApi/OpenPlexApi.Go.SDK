# MediaSubscription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **int32** | The metadata type of the root item of the subscription | [optional] 
**AiringsType** | Pointer to [**MediaSubscriptionAiringsType**](MediaSubscriptionAiringsType.md) |  | [optional] 
**CreatedAt** | Pointer to **int32** |  | [optional] 
**Directory** | Pointer to **map[string]interface{}** | Media Matching Hints | [optional] 
**DurationTotal** | Pointer to **int32** | Only included if &#x60;includeStorage&#x60; is specified | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**LibrarySectionTitle** | Pointer to **string** |  | [optional] 
**LocationPath** | Pointer to **string** |  | [optional] 
**MediaGrabOperation** | Pointer to [**[]MediaGrabOperation**](MediaGrabOperation.md) |  | [optional] 
**Playlist** | Pointer to **map[string]interface{}** | Media Matching Hints | [optional] 
**Setting** | Pointer to [**[]Setting**](Setting.md) |  | [optional] 
**StorageTotal** | Pointer to **int32** | Only included if &#x60;includeStorage&#x60; is specified | [optional] 
**TargetLibrarySectionID** | Pointer to **int32** | The library section id for where the item is to be recorded | [optional] 
**TargetSectionLocationID** | Pointer to **int32** | The library section location id for where the item is to be recorded | [optional] 
**Video** | Pointer to **map[string]interface{}** | Media Matching Hints | [optional] 

## Methods

### NewMediaSubscription

`func NewMediaSubscription() *MediaSubscription`

NewMediaSubscription instantiates a new MediaSubscription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaSubscriptionWithDefaults

`func NewMediaSubscriptionWithDefaults() *MediaSubscription`

NewMediaSubscriptionWithDefaults instantiates a new MediaSubscription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *MediaSubscription) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MediaSubscription) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MediaSubscription) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MediaSubscription) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *MediaSubscription) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MediaSubscription) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MediaSubscription) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *MediaSubscription) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAiringsType

`func (o *MediaSubscription) GetAiringsType() MediaSubscriptionAiringsType`

GetAiringsType returns the AiringsType field if non-nil, zero value otherwise.

### GetAiringsTypeOk

`func (o *MediaSubscription) GetAiringsTypeOk() (*MediaSubscriptionAiringsType, bool)`

GetAiringsTypeOk returns a tuple with the AiringsType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiringsType

`func (o *MediaSubscription) SetAiringsType(v MediaSubscriptionAiringsType)`

SetAiringsType sets AiringsType field to given value.

### HasAiringsType

`func (o *MediaSubscription) HasAiringsType() bool`

HasAiringsType returns a boolean if a field has been set.

### GetCreatedAt

`func (o *MediaSubscription) GetCreatedAt() int32`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *MediaSubscription) GetCreatedAtOk() (*int32, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *MediaSubscription) SetCreatedAt(v int32)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *MediaSubscription) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDirectory

`func (o *MediaSubscription) GetDirectory() map[string]interface{}`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *MediaSubscription) GetDirectoryOk() (*map[string]interface{}, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *MediaSubscription) SetDirectory(v map[string]interface{})`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *MediaSubscription) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetDurationTotal

`func (o *MediaSubscription) GetDurationTotal() int32`

GetDurationTotal returns the DurationTotal field if non-nil, zero value otherwise.

### GetDurationTotalOk

`func (o *MediaSubscription) GetDurationTotalOk() (*int32, bool)`

GetDurationTotalOk returns a tuple with the DurationTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationTotal

`func (o *MediaSubscription) SetDurationTotal(v int32)`

SetDurationTotal sets DurationTotal field to given value.

### HasDurationTotal

`func (o *MediaSubscription) HasDurationTotal() bool`

HasDurationTotal returns a boolean if a field has been set.

### GetKey

`func (o *MediaSubscription) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *MediaSubscription) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *MediaSubscription) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *MediaSubscription) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *MediaSubscription) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *MediaSubscription) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *MediaSubscription) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *MediaSubscription) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.

### GetLocationPath

`func (o *MediaSubscription) GetLocationPath() string`

GetLocationPath returns the LocationPath field if non-nil, zero value otherwise.

### GetLocationPathOk

`func (o *MediaSubscription) GetLocationPathOk() (*string, bool)`

GetLocationPathOk returns a tuple with the LocationPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationPath

`func (o *MediaSubscription) SetLocationPath(v string)`

SetLocationPath sets LocationPath field to given value.

### HasLocationPath

`func (o *MediaSubscription) HasLocationPath() bool`

HasLocationPath returns a boolean if a field has been set.

### GetMediaGrabOperation

`func (o *MediaSubscription) GetMediaGrabOperation() []MediaGrabOperation`

GetMediaGrabOperation returns the MediaGrabOperation field if non-nil, zero value otherwise.

### GetMediaGrabOperationOk

`func (o *MediaSubscription) GetMediaGrabOperationOk() (*[]MediaGrabOperation, bool)`

GetMediaGrabOperationOk returns a tuple with the MediaGrabOperation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaGrabOperation

`func (o *MediaSubscription) SetMediaGrabOperation(v []MediaGrabOperation)`

SetMediaGrabOperation sets MediaGrabOperation field to given value.

### HasMediaGrabOperation

`func (o *MediaSubscription) HasMediaGrabOperation() bool`

HasMediaGrabOperation returns a boolean if a field has been set.

### GetPlaylist

`func (o *MediaSubscription) GetPlaylist() map[string]interface{}`

GetPlaylist returns the Playlist field if non-nil, zero value otherwise.

### GetPlaylistOk

`func (o *MediaSubscription) GetPlaylistOk() (*map[string]interface{}, bool)`

GetPlaylistOk returns a tuple with the Playlist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylist

`func (o *MediaSubscription) SetPlaylist(v map[string]interface{})`

SetPlaylist sets Playlist field to given value.

### HasPlaylist

`func (o *MediaSubscription) HasPlaylist() bool`

HasPlaylist returns a boolean if a field has been set.

### GetSetting

`func (o *MediaSubscription) GetSetting() []Setting`

GetSetting returns the Setting field if non-nil, zero value otherwise.

### GetSettingOk

`func (o *MediaSubscription) GetSettingOk() (*[]Setting, bool)`

GetSettingOk returns a tuple with the Setting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetting

`func (o *MediaSubscription) SetSetting(v []Setting)`

SetSetting sets Setting field to given value.

### HasSetting

`func (o *MediaSubscription) HasSetting() bool`

HasSetting returns a boolean if a field has been set.

### GetStorageTotal

`func (o *MediaSubscription) GetStorageTotal() int32`

GetStorageTotal returns the StorageTotal field if non-nil, zero value otherwise.

### GetStorageTotalOk

`func (o *MediaSubscription) GetStorageTotalOk() (*int32, bool)`

GetStorageTotalOk returns a tuple with the StorageTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageTotal

`func (o *MediaSubscription) SetStorageTotal(v int32)`

SetStorageTotal sets StorageTotal field to given value.

### HasStorageTotal

`func (o *MediaSubscription) HasStorageTotal() bool`

HasStorageTotal returns a boolean if a field has been set.

### GetTargetLibrarySectionID

`func (o *MediaSubscription) GetTargetLibrarySectionID() int32`

GetTargetLibrarySectionID returns the TargetLibrarySectionID field if non-nil, zero value otherwise.

### GetTargetLibrarySectionIDOk

`func (o *MediaSubscription) GetTargetLibrarySectionIDOk() (*int32, bool)`

GetTargetLibrarySectionIDOk returns a tuple with the TargetLibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetLibrarySectionID

`func (o *MediaSubscription) SetTargetLibrarySectionID(v int32)`

SetTargetLibrarySectionID sets TargetLibrarySectionID field to given value.

### HasTargetLibrarySectionID

`func (o *MediaSubscription) HasTargetLibrarySectionID() bool`

HasTargetLibrarySectionID returns a boolean if a field has been set.

### GetTargetSectionLocationID

`func (o *MediaSubscription) GetTargetSectionLocationID() int32`

GetTargetSectionLocationID returns the TargetSectionLocationID field if non-nil, zero value otherwise.

### GetTargetSectionLocationIDOk

`func (o *MediaSubscription) GetTargetSectionLocationIDOk() (*int32, bool)`

GetTargetSectionLocationIDOk returns a tuple with the TargetSectionLocationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetSectionLocationID

`func (o *MediaSubscription) SetTargetSectionLocationID(v int32)`

SetTargetSectionLocationID sets TargetSectionLocationID field to given value.

### HasTargetSectionLocationID

`func (o *MediaSubscription) HasTargetSectionLocationID() bool`

HasTargetSectionLocationID returns a boolean if a field has been set.

### GetVideo

`func (o *MediaSubscription) GetVideo() map[string]interface{}`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *MediaSubscription) GetVideoOk() (*map[string]interface{}, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *MediaSubscription) SetVideo(v map[string]interface{})`

SetVideo sets Video field to given value.

### HasVideo

`func (o *MediaSubscription) HasVideo() bool`

HasVideo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


