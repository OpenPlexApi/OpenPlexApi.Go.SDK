# LegacyUsersResponseUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** | User&#39;s display name. | 
**AllowCameraUpload** | [**LegacyUsersResponseUserAllowCameraUpload**](LegacyUsersResponseUserAllowCameraUpload.md) |  | [default to LEGACYUSERSRESPONSEUSERALLOWCAMERAUPLOAD_Disable]
**AllowChannels** | [**LegacyUsersResponseUserAllowChannels**](LegacyUsersResponseUserAllowChannels.md) |  | [default to LEGACYUSERSRESPONSEUSERALLOWCHANNELS_Disable]
**AllowSubtitleAdmin** | [**LegacyUsersResponseUserAllowSubtitleAdmin**](LegacyUsersResponseUserAllowSubtitleAdmin.md) |  | [default to LEGACYUSERSRESPONSEUSERALLOWSUBTITLEADMIN_Disable]
**AllowSync** | [**LegacyUsersResponseUserAllowSync**](LegacyUsersResponseUserAllowSync.md) |  | [default to LEGACYUSERSRESPONSEUSERALLOWSYNC_Disable]
**AllowTuners** | [**LegacyUsersResponseUserAllowTuners**](LegacyUsersResponseUserAllowTuners.md) |  | [default to LEGACYUSERSRESPONSEUSERALLOWTUNERS_Disable]
**Email** | **string** | User&#39;s email address. | 
**FilterAll** | Pointer to **NullableString** | Filters applied for all content. | [optional] 
**FilterMovies** | Pointer to **NullableString** | Filters applied for movies. | [optional] 
**FilterMusic** | Pointer to **NullableString** | Filters applied for music. | [optional] 
**FilterPhotos** | Pointer to **NullableString** | Filters applied for photos. | [optional] 
**FilterTelevision** | Pointer to **string** | Filters applied for television. | [optional] 
**Home** | [**LegacyUsersResponseUserHome**](LegacyUsersResponseUserHome.md) |  | [default to LEGACYUSERSRESPONSEUSERHOME_Disable]
**Id** | **int32** | User&#39;s unique ID. | 
**Protected** | [**LegacyUsersResponseUserProtected**](LegacyUsersResponseUserProtected.md) |  | [default to LEGACYUSERSRESPONSEUSERPROTECTED_Disable]
**RecommendationsPlaylistId** | Pointer to **NullableString** | ID of the user&#39;s recommendation playlist. | [optional] 
**Restricted** | [**LegacyUsersResponseUserRestricted**](LegacyUsersResponseUserRestricted.md) |  | [default to LEGACYUSERSRESPONSEUSERRESTRICTED_Disable]
**Server** | [**[]LegacyUsersResponseUserServerItem**](LegacyUsersResponseUserServerItem.md) | List of servers owned by the user. | 
**Thumb** | **string** | URL to the user&#39;s avatar image. | 
**Username** | **string** | User&#39;s username. | 

## Methods

### NewLegacyUsersResponseUser

`func NewLegacyUsersResponseUser(title string, allowCameraUpload LegacyUsersResponseUserAllowCameraUpload, allowChannels LegacyUsersResponseUserAllowChannels, allowSubtitleAdmin LegacyUsersResponseUserAllowSubtitleAdmin, allowSync LegacyUsersResponseUserAllowSync, allowTuners LegacyUsersResponseUserAllowTuners, email string, home LegacyUsersResponseUserHome, id int32, protected LegacyUsersResponseUserProtected, restricted LegacyUsersResponseUserRestricted, server []LegacyUsersResponseUserServerItem, thumb string, username string, ) *LegacyUsersResponseUser`

NewLegacyUsersResponseUser instantiates a new LegacyUsersResponseUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyUsersResponseUserWithDefaults

`func NewLegacyUsersResponseUserWithDefaults() *LegacyUsersResponseUser`

NewLegacyUsersResponseUserWithDefaults instantiates a new LegacyUsersResponseUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *LegacyUsersResponseUser) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *LegacyUsersResponseUser) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *LegacyUsersResponseUser) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetAllowCameraUpload

`func (o *LegacyUsersResponseUser) GetAllowCameraUpload() LegacyUsersResponseUserAllowCameraUpload`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *LegacyUsersResponseUser) GetAllowCameraUploadOk() (*LegacyUsersResponseUserAllowCameraUpload, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *LegacyUsersResponseUser) SetAllowCameraUpload(v LegacyUsersResponseUserAllowCameraUpload)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.


### GetAllowChannels

`func (o *LegacyUsersResponseUser) GetAllowChannels() LegacyUsersResponseUserAllowChannels`

GetAllowChannels returns the AllowChannels field if non-nil, zero value otherwise.

### GetAllowChannelsOk

`func (o *LegacyUsersResponseUser) GetAllowChannelsOk() (*LegacyUsersResponseUserAllowChannels, bool)`

GetAllowChannelsOk returns a tuple with the AllowChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannels

`func (o *LegacyUsersResponseUser) SetAllowChannels(v LegacyUsersResponseUserAllowChannels)`

SetAllowChannels sets AllowChannels field to given value.


### GetAllowSubtitleAdmin

`func (o *LegacyUsersResponseUser) GetAllowSubtitleAdmin() LegacyUsersResponseUserAllowSubtitleAdmin`

GetAllowSubtitleAdmin returns the AllowSubtitleAdmin field if non-nil, zero value otherwise.

### GetAllowSubtitleAdminOk

`func (o *LegacyUsersResponseUser) GetAllowSubtitleAdminOk() (*LegacyUsersResponseUserAllowSubtitleAdmin, bool)`

GetAllowSubtitleAdminOk returns a tuple with the AllowSubtitleAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSubtitleAdmin

`func (o *LegacyUsersResponseUser) SetAllowSubtitleAdmin(v LegacyUsersResponseUserAllowSubtitleAdmin)`

SetAllowSubtitleAdmin sets AllowSubtitleAdmin field to given value.


### GetAllowSync

`func (o *LegacyUsersResponseUser) GetAllowSync() LegacyUsersResponseUserAllowSync`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *LegacyUsersResponseUser) GetAllowSyncOk() (*LegacyUsersResponseUserAllowSync, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *LegacyUsersResponseUser) SetAllowSync(v LegacyUsersResponseUserAllowSync)`

SetAllowSync sets AllowSync field to given value.


### GetAllowTuners

`func (o *LegacyUsersResponseUser) GetAllowTuners() LegacyUsersResponseUserAllowTuners`

GetAllowTuners returns the AllowTuners field if non-nil, zero value otherwise.

### GetAllowTunersOk

`func (o *LegacyUsersResponseUser) GetAllowTunersOk() (*LegacyUsersResponseUserAllowTuners, bool)`

GetAllowTunersOk returns a tuple with the AllowTuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowTuners

`func (o *LegacyUsersResponseUser) SetAllowTuners(v LegacyUsersResponseUserAllowTuners)`

SetAllowTuners sets AllowTuners field to given value.


### GetEmail

`func (o *LegacyUsersResponseUser) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *LegacyUsersResponseUser) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *LegacyUsersResponseUser) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetFilterAll

`func (o *LegacyUsersResponseUser) GetFilterAll() string`

GetFilterAll returns the FilterAll field if non-nil, zero value otherwise.

### GetFilterAllOk

`func (o *LegacyUsersResponseUser) GetFilterAllOk() (*string, bool)`

GetFilterAllOk returns a tuple with the FilterAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterAll

`func (o *LegacyUsersResponseUser) SetFilterAll(v string)`

SetFilterAll sets FilterAll field to given value.

### HasFilterAll

`func (o *LegacyUsersResponseUser) HasFilterAll() bool`

HasFilterAll returns a boolean if a field has been set.

### SetFilterAllNil

`func (o *LegacyUsersResponseUser) SetFilterAllNil(b bool)`

 SetFilterAllNil sets the value for FilterAll to be an explicit nil

### UnsetFilterAll
`func (o *LegacyUsersResponseUser) UnsetFilterAll()`

UnsetFilterAll ensures that no value is present for FilterAll, not even an explicit nil
### GetFilterMovies

`func (o *LegacyUsersResponseUser) GetFilterMovies() string`

GetFilterMovies returns the FilterMovies field if non-nil, zero value otherwise.

### GetFilterMoviesOk

`func (o *LegacyUsersResponseUser) GetFilterMoviesOk() (*string, bool)`

GetFilterMoviesOk returns a tuple with the FilterMovies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterMovies

`func (o *LegacyUsersResponseUser) SetFilterMovies(v string)`

SetFilterMovies sets FilterMovies field to given value.

### HasFilterMovies

`func (o *LegacyUsersResponseUser) HasFilterMovies() bool`

HasFilterMovies returns a boolean if a field has been set.

### SetFilterMoviesNil

`func (o *LegacyUsersResponseUser) SetFilterMoviesNil(b bool)`

 SetFilterMoviesNil sets the value for FilterMovies to be an explicit nil

### UnsetFilterMovies
`func (o *LegacyUsersResponseUser) UnsetFilterMovies()`

UnsetFilterMovies ensures that no value is present for FilterMovies, not even an explicit nil
### GetFilterMusic

`func (o *LegacyUsersResponseUser) GetFilterMusic() string`

GetFilterMusic returns the FilterMusic field if non-nil, zero value otherwise.

### GetFilterMusicOk

`func (o *LegacyUsersResponseUser) GetFilterMusicOk() (*string, bool)`

GetFilterMusicOk returns a tuple with the FilterMusic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterMusic

`func (o *LegacyUsersResponseUser) SetFilterMusic(v string)`

SetFilterMusic sets FilterMusic field to given value.

### HasFilterMusic

`func (o *LegacyUsersResponseUser) HasFilterMusic() bool`

HasFilterMusic returns a boolean if a field has been set.

### SetFilterMusicNil

`func (o *LegacyUsersResponseUser) SetFilterMusicNil(b bool)`

 SetFilterMusicNil sets the value for FilterMusic to be an explicit nil

### UnsetFilterMusic
`func (o *LegacyUsersResponseUser) UnsetFilterMusic()`

UnsetFilterMusic ensures that no value is present for FilterMusic, not even an explicit nil
### GetFilterPhotos

`func (o *LegacyUsersResponseUser) GetFilterPhotos() string`

GetFilterPhotos returns the FilterPhotos field if non-nil, zero value otherwise.

### GetFilterPhotosOk

`func (o *LegacyUsersResponseUser) GetFilterPhotosOk() (*string, bool)`

GetFilterPhotosOk returns a tuple with the FilterPhotos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterPhotos

`func (o *LegacyUsersResponseUser) SetFilterPhotos(v string)`

SetFilterPhotos sets FilterPhotos field to given value.

### HasFilterPhotos

`func (o *LegacyUsersResponseUser) HasFilterPhotos() bool`

HasFilterPhotos returns a boolean if a field has been set.

### SetFilterPhotosNil

`func (o *LegacyUsersResponseUser) SetFilterPhotosNil(b bool)`

 SetFilterPhotosNil sets the value for FilterPhotos to be an explicit nil

### UnsetFilterPhotos
`func (o *LegacyUsersResponseUser) UnsetFilterPhotos()`

UnsetFilterPhotos ensures that no value is present for FilterPhotos, not even an explicit nil
### GetFilterTelevision

`func (o *LegacyUsersResponseUser) GetFilterTelevision() string`

GetFilterTelevision returns the FilterTelevision field if non-nil, zero value otherwise.

### GetFilterTelevisionOk

`func (o *LegacyUsersResponseUser) GetFilterTelevisionOk() (*string, bool)`

GetFilterTelevisionOk returns a tuple with the FilterTelevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterTelevision

`func (o *LegacyUsersResponseUser) SetFilterTelevision(v string)`

SetFilterTelevision sets FilterTelevision field to given value.

### HasFilterTelevision

`func (o *LegacyUsersResponseUser) HasFilterTelevision() bool`

HasFilterTelevision returns a boolean if a field has been set.

### GetHome

`func (o *LegacyUsersResponseUser) GetHome() LegacyUsersResponseUserHome`

GetHome returns the Home field if non-nil, zero value otherwise.

### GetHomeOk

`func (o *LegacyUsersResponseUser) GetHomeOk() (*LegacyUsersResponseUserHome, bool)`

GetHomeOk returns a tuple with the Home field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHome

`func (o *LegacyUsersResponseUser) SetHome(v LegacyUsersResponseUserHome)`

SetHome sets Home field to given value.


### GetId

`func (o *LegacyUsersResponseUser) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LegacyUsersResponseUser) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LegacyUsersResponseUser) SetId(v int32)`

SetId sets Id field to given value.


### GetProtected

`func (o *LegacyUsersResponseUser) GetProtected() LegacyUsersResponseUserProtected`

GetProtected returns the Protected field if non-nil, zero value otherwise.

### GetProtectedOk

`func (o *LegacyUsersResponseUser) GetProtectedOk() (*LegacyUsersResponseUserProtected, bool)`

GetProtectedOk returns a tuple with the Protected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtected

`func (o *LegacyUsersResponseUser) SetProtected(v LegacyUsersResponseUserProtected)`

SetProtected sets Protected field to given value.


### GetRecommendationsPlaylistId

`func (o *LegacyUsersResponseUser) GetRecommendationsPlaylistId() string`

GetRecommendationsPlaylistId returns the RecommendationsPlaylistId field if non-nil, zero value otherwise.

### GetRecommendationsPlaylistIdOk

`func (o *LegacyUsersResponseUser) GetRecommendationsPlaylistIdOk() (*string, bool)`

GetRecommendationsPlaylistIdOk returns a tuple with the RecommendationsPlaylistId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecommendationsPlaylistId

`func (o *LegacyUsersResponseUser) SetRecommendationsPlaylistId(v string)`

SetRecommendationsPlaylistId sets RecommendationsPlaylistId field to given value.

### HasRecommendationsPlaylistId

`func (o *LegacyUsersResponseUser) HasRecommendationsPlaylistId() bool`

HasRecommendationsPlaylistId returns a boolean if a field has been set.

### SetRecommendationsPlaylistIdNil

`func (o *LegacyUsersResponseUser) SetRecommendationsPlaylistIdNil(b bool)`

 SetRecommendationsPlaylistIdNil sets the value for RecommendationsPlaylistId to be an explicit nil

### UnsetRecommendationsPlaylistId
`func (o *LegacyUsersResponseUser) UnsetRecommendationsPlaylistId()`

UnsetRecommendationsPlaylistId ensures that no value is present for RecommendationsPlaylistId, not even an explicit nil
### GetRestricted

`func (o *LegacyUsersResponseUser) GetRestricted() LegacyUsersResponseUserRestricted`

GetRestricted returns the Restricted field if non-nil, zero value otherwise.

### GetRestrictedOk

`func (o *LegacyUsersResponseUser) GetRestrictedOk() (*LegacyUsersResponseUserRestricted, bool)`

GetRestrictedOk returns a tuple with the Restricted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestricted

`func (o *LegacyUsersResponseUser) SetRestricted(v LegacyUsersResponseUserRestricted)`

SetRestricted sets Restricted field to given value.


### GetServer

`func (o *LegacyUsersResponseUser) GetServer() []LegacyUsersResponseUserServerItem`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *LegacyUsersResponseUser) GetServerOk() (*[]LegacyUsersResponseUserServerItem, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *LegacyUsersResponseUser) SetServer(v []LegacyUsersResponseUserServerItem)`

SetServer sets Server field to given value.


### GetThumb

`func (o *LegacyUsersResponseUser) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *LegacyUsersResponseUser) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *LegacyUsersResponseUser) SetThumb(v string)`

SetThumb sets Thumb field to given value.


### GetUsername

`func (o *LegacyUsersResponseUser) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *LegacyUsersResponseUser) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *LegacyUsersResponseUser) SetUsername(v string)`

SetUsername sets Username field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


