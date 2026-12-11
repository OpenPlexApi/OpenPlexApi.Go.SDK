# SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of this subscription type. | [optional] 
**Type** | Pointer to **int32** | Metadata type number for the subscription template. | [optional] 
**AiringsType** | Pointer to **string** | Type of airings included by the subscription template. | [optional] 
**CreatedAt** | Pointer to **int32** |  | [optional] 
**Directory** | Pointer to **map[string]interface{}** | Media Matching Hints | [optional] 
**DurationTotal** | Pointer to **int32** | Only included if &#x60;includeStorage&#x60; is specified | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**LibrarySectionTitle** | Pointer to **string** | Title of the library section targeted by the template. | [optional] 
**LocationPath** | Pointer to **string** | Recording location path for the subscription template. | [optional] 
**MediaGrabOperation** | Pointer to [**[]MediaGrabOperation**](MediaGrabOperation.md) |  | [optional] 
**Playlist** | Pointer to **map[string]interface{}** | Media Matching Hints | [optional] 
**Setting** | Pointer to [**[]Setting**](Setting.md) |  | [optional] 
**StorageTotal** | Pointer to **int32** | Only included if &#x60;includeStorage&#x60; is specified | [optional] 
**TargetLibrarySectionID** | Pointer to **int32** | Library section where this subscription will record. | [optional] 
**TargetSectionLocationID** | Pointer to **int32** | The library section location id for where the item is to be recorded | [optional] 
**Video** | Pointer to **map[string]interface{}** | Media Matching Hints | [optional] 
**Parameters** | Pointer to **string** | Parameter string for creating this subscription. | [optional] 
**Selected** | Pointer to **bool** | Whether this subscription template is selected. | [optional] 

## Methods

### NewSubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner

`func NewSubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner() *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner`

NewSubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner instantiates a new SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInnerWithDefaults

`func NewSubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInnerWithDefaults() *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner`

NewSubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInnerWithDefaults instantiates a new SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAiringsType

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetAiringsType() string`

GetAiringsType returns the AiringsType field if non-nil, zero value otherwise.

### GetAiringsTypeOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetAiringsTypeOk() (*string, bool)`

GetAiringsTypeOk returns a tuple with the AiringsType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiringsType

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetAiringsType(v string)`

SetAiringsType sets AiringsType field to given value.

### HasAiringsType

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasAiringsType() bool`

HasAiringsType returns a boolean if a field has been set.

### GetCreatedAt

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetCreatedAt() int32`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetCreatedAtOk() (*int32, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetCreatedAt(v int32)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDirectory

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetDirectory() map[string]interface{}`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetDirectoryOk() (*map[string]interface{}, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetDirectory(v map[string]interface{})`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetDurationTotal

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetDurationTotal() int32`

GetDurationTotal returns the DurationTotal field if non-nil, zero value otherwise.

### GetDurationTotalOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetDurationTotalOk() (*int32, bool)`

GetDurationTotalOk returns a tuple with the DurationTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationTotal

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetDurationTotal(v int32)`

SetDurationTotal sets DurationTotal field to given value.

### HasDurationTotal

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasDurationTotal() bool`

HasDurationTotal returns a boolean if a field has been set.

### GetKey

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.

### GetLocationPath

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetLocationPath() string`

GetLocationPath returns the LocationPath field if non-nil, zero value otherwise.

### GetLocationPathOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetLocationPathOk() (*string, bool)`

GetLocationPathOk returns a tuple with the LocationPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationPath

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetLocationPath(v string)`

SetLocationPath sets LocationPath field to given value.

### HasLocationPath

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasLocationPath() bool`

HasLocationPath returns a boolean if a field has been set.

### GetMediaGrabOperation

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetMediaGrabOperation() []MediaGrabOperation`

GetMediaGrabOperation returns the MediaGrabOperation field if non-nil, zero value otherwise.

### GetMediaGrabOperationOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetMediaGrabOperationOk() (*[]MediaGrabOperation, bool)`

GetMediaGrabOperationOk returns a tuple with the MediaGrabOperation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaGrabOperation

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetMediaGrabOperation(v []MediaGrabOperation)`

SetMediaGrabOperation sets MediaGrabOperation field to given value.

### HasMediaGrabOperation

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasMediaGrabOperation() bool`

HasMediaGrabOperation returns a boolean if a field has been set.

### GetPlaylist

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetPlaylist() map[string]interface{}`

GetPlaylist returns the Playlist field if non-nil, zero value otherwise.

### GetPlaylistOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetPlaylistOk() (*map[string]interface{}, bool)`

GetPlaylistOk returns a tuple with the Playlist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylist

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetPlaylist(v map[string]interface{})`

SetPlaylist sets Playlist field to given value.

### HasPlaylist

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasPlaylist() bool`

HasPlaylist returns a boolean if a field has been set.

### GetSetting

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetSetting() []Setting`

GetSetting returns the Setting field if non-nil, zero value otherwise.

### GetSettingOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetSettingOk() (*[]Setting, bool)`

GetSettingOk returns a tuple with the Setting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetting

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetSetting(v []Setting)`

SetSetting sets Setting field to given value.

### HasSetting

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasSetting() bool`

HasSetting returns a boolean if a field has been set.

### GetStorageTotal

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetStorageTotal() int32`

GetStorageTotal returns the StorageTotal field if non-nil, zero value otherwise.

### GetStorageTotalOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetStorageTotalOk() (*int32, bool)`

GetStorageTotalOk returns a tuple with the StorageTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageTotal

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetStorageTotal(v int32)`

SetStorageTotal sets StorageTotal field to given value.

### HasStorageTotal

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasStorageTotal() bool`

HasStorageTotal returns a boolean if a field has been set.

### GetTargetLibrarySectionID

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTargetLibrarySectionID() int32`

GetTargetLibrarySectionID returns the TargetLibrarySectionID field if non-nil, zero value otherwise.

### GetTargetLibrarySectionIDOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTargetLibrarySectionIDOk() (*int32, bool)`

GetTargetLibrarySectionIDOk returns a tuple with the TargetLibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetLibrarySectionID

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetTargetLibrarySectionID(v int32)`

SetTargetLibrarySectionID sets TargetLibrarySectionID field to given value.

### HasTargetLibrarySectionID

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasTargetLibrarySectionID() bool`

HasTargetLibrarySectionID returns a boolean if a field has been set.

### GetTargetSectionLocationID

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTargetSectionLocationID() int32`

GetTargetSectionLocationID returns the TargetSectionLocationID field if non-nil, zero value otherwise.

### GetTargetSectionLocationIDOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetTargetSectionLocationIDOk() (*int32, bool)`

GetTargetSectionLocationIDOk returns a tuple with the TargetSectionLocationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetSectionLocationID

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetTargetSectionLocationID(v int32)`

SetTargetSectionLocationID sets TargetSectionLocationID field to given value.

### HasTargetSectionLocationID

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasTargetSectionLocationID() bool`

HasTargetSectionLocationID returns a boolean if a field has been set.

### GetVideo

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetVideo() map[string]interface{}`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetVideoOk() (*map[string]interface{}, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetVideo(v map[string]interface{})`

SetVideo sets Video field to given value.

### HasVideo

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetParameters

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetParameters() string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetParametersOk() (*string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetParameters(v string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### GetSelected

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *SubscriptionTemplateResponseMediaContainerAllOfSubscriptionTemplateInnerMediaSubscriptionInner) HasSelected() bool`

HasSelected returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


