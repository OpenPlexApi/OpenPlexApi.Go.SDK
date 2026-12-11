# UserProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoSelectAudio** | **bool** | If the account has automatically select audio and subtitle tracks enabled | [default to true]
**AutoSelectSubtitle** | [**UserProfileAutoSelectSubtitle**](UserProfileAutoSelectSubtitle.md) |  | [default to USERPROFILEAUTOSELECTSUBTITLE_ManuallySelected]
**DefaultAudioAccessibility** | Pointer to [**UserProfileDefaultAudioAccessibility**](UserProfileDefaultAudioAccessibility.md) |  | [optional] [default to USERPROFILEDEFAULTAUDIOACCESSIBILITY_PreferNonAccessibility]
**DefaultAudioLanguage** | **NullableString** | The preferred audio language for the account | 
**DefaultAudioLanguages** | Pointer to **[]string** | The preferred audio languages for the account | [optional] 
**DefaultSubtitleAccessibility** | [**UserProfileDefaultSubtitleAccessibility**](UserProfileDefaultSubtitleAccessibility.md) |  | [default to USERPROFILEDEFAULTSUBTITLEACCESSIBILITY_PreferNonSdh]
**DefaultSubtitleForced** | [**UserProfileDefaultSubtitleForced**](UserProfileDefaultSubtitleForced.md) |  | [default to USERPROFILEDEFAULTSUBTITLEFORCED_PreferNonForced]
**DefaultSubtitleLanguage** | **NullableString** | The preferred subtitle language for the account | 
**DefaultSubtitleLanguages** | Pointer to **[]string** | The preferred subtitle languages for the account | [optional] 
**MediaReviewsLanguages** | Pointer to **[]string** | The languages for media reviews visibility | [optional] 
**MediaReviewsVisibility** | [**UserProfileMediaReviewsVisibility**](UserProfileMediaReviewsVisibility.md) |  | [default to USERPROFILEMEDIAREVIEWSVISIBILITY_NoOne]
**WatchedIndicator** | [**UserProfileWatchedIndicator**](UserProfileWatchedIndicator.md) |  | [default to USERPROFILEWATCHEDINDICATOR_None]
**MediaPostsVisibility** | Pointer to **bool** | Account media-post visibility flag, observed in Plex.tv v2 GET /user JSON on 2026-12-05. | [optional] 
**ClearLogosVisibility** | Pointer to **bool** | Account clear-logo visibility flag, observed in Plex.tv v2 GET /user JSON on 2026-12-05. | [optional] 

## Methods

### NewUserProfile

`func NewUserProfile(autoSelectAudio bool, autoSelectSubtitle UserProfileAutoSelectSubtitle, defaultAudioLanguage NullableString, defaultSubtitleAccessibility UserProfileDefaultSubtitleAccessibility, defaultSubtitleForced UserProfileDefaultSubtitleForced, defaultSubtitleLanguage NullableString, mediaReviewsVisibility UserProfileMediaReviewsVisibility, watchedIndicator UserProfileWatchedIndicator, ) *UserProfile`

NewUserProfile instantiates a new UserProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserProfileWithDefaults

`func NewUserProfileWithDefaults() *UserProfile`

NewUserProfileWithDefaults instantiates a new UserProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoSelectAudio

`func (o *UserProfile) GetAutoSelectAudio() bool`

GetAutoSelectAudio returns the AutoSelectAudio field if non-nil, zero value otherwise.

### GetAutoSelectAudioOk

`func (o *UserProfile) GetAutoSelectAudioOk() (*bool, bool)`

GetAutoSelectAudioOk returns a tuple with the AutoSelectAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSelectAudio

`func (o *UserProfile) SetAutoSelectAudio(v bool)`

SetAutoSelectAudio sets AutoSelectAudio field to given value.


### GetAutoSelectSubtitle

`func (o *UserProfile) GetAutoSelectSubtitle() UserProfileAutoSelectSubtitle`

GetAutoSelectSubtitle returns the AutoSelectSubtitle field if non-nil, zero value otherwise.

### GetAutoSelectSubtitleOk

`func (o *UserProfile) GetAutoSelectSubtitleOk() (*UserProfileAutoSelectSubtitle, bool)`

GetAutoSelectSubtitleOk returns a tuple with the AutoSelectSubtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSelectSubtitle

`func (o *UserProfile) SetAutoSelectSubtitle(v UserProfileAutoSelectSubtitle)`

SetAutoSelectSubtitle sets AutoSelectSubtitle field to given value.


### GetDefaultAudioAccessibility

`func (o *UserProfile) GetDefaultAudioAccessibility() UserProfileDefaultAudioAccessibility`

GetDefaultAudioAccessibility returns the DefaultAudioAccessibility field if non-nil, zero value otherwise.

### GetDefaultAudioAccessibilityOk

`func (o *UserProfile) GetDefaultAudioAccessibilityOk() (*UserProfileDefaultAudioAccessibility, bool)`

GetDefaultAudioAccessibilityOk returns a tuple with the DefaultAudioAccessibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultAudioAccessibility

`func (o *UserProfile) SetDefaultAudioAccessibility(v UserProfileDefaultAudioAccessibility)`

SetDefaultAudioAccessibility sets DefaultAudioAccessibility field to given value.

### HasDefaultAudioAccessibility

`func (o *UserProfile) HasDefaultAudioAccessibility() bool`

HasDefaultAudioAccessibility returns a boolean if a field has been set.

### GetDefaultAudioLanguage

`func (o *UserProfile) GetDefaultAudioLanguage() string`

GetDefaultAudioLanguage returns the DefaultAudioLanguage field if non-nil, zero value otherwise.

### GetDefaultAudioLanguageOk

`func (o *UserProfile) GetDefaultAudioLanguageOk() (*string, bool)`

GetDefaultAudioLanguageOk returns a tuple with the DefaultAudioLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultAudioLanguage

`func (o *UserProfile) SetDefaultAudioLanguage(v string)`

SetDefaultAudioLanguage sets DefaultAudioLanguage field to given value.


### SetDefaultAudioLanguageNil

`func (o *UserProfile) SetDefaultAudioLanguageNil(b bool)`

 SetDefaultAudioLanguageNil sets the value for DefaultAudioLanguage to be an explicit nil

### UnsetDefaultAudioLanguage
`func (o *UserProfile) UnsetDefaultAudioLanguage()`

UnsetDefaultAudioLanguage ensures that no value is present for DefaultAudioLanguage, not even an explicit nil
### GetDefaultAudioLanguages

`func (o *UserProfile) GetDefaultAudioLanguages() []string`

GetDefaultAudioLanguages returns the DefaultAudioLanguages field if non-nil, zero value otherwise.

### GetDefaultAudioLanguagesOk

`func (o *UserProfile) GetDefaultAudioLanguagesOk() (*[]string, bool)`

GetDefaultAudioLanguagesOk returns a tuple with the DefaultAudioLanguages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultAudioLanguages

`func (o *UserProfile) SetDefaultAudioLanguages(v []string)`

SetDefaultAudioLanguages sets DefaultAudioLanguages field to given value.

### HasDefaultAudioLanguages

`func (o *UserProfile) HasDefaultAudioLanguages() bool`

HasDefaultAudioLanguages returns a boolean if a field has been set.

### SetDefaultAudioLanguagesNil

`func (o *UserProfile) SetDefaultAudioLanguagesNil(b bool)`

 SetDefaultAudioLanguagesNil sets the value for DefaultAudioLanguages to be an explicit nil

### UnsetDefaultAudioLanguages
`func (o *UserProfile) UnsetDefaultAudioLanguages()`

UnsetDefaultAudioLanguages ensures that no value is present for DefaultAudioLanguages, not even an explicit nil
### GetDefaultSubtitleAccessibility

`func (o *UserProfile) GetDefaultSubtitleAccessibility() UserProfileDefaultSubtitleAccessibility`

GetDefaultSubtitleAccessibility returns the DefaultSubtitleAccessibility field if non-nil, zero value otherwise.

### GetDefaultSubtitleAccessibilityOk

`func (o *UserProfile) GetDefaultSubtitleAccessibilityOk() (*UserProfileDefaultSubtitleAccessibility, bool)`

GetDefaultSubtitleAccessibilityOk returns a tuple with the DefaultSubtitleAccessibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultSubtitleAccessibility

`func (o *UserProfile) SetDefaultSubtitleAccessibility(v UserProfileDefaultSubtitleAccessibility)`

SetDefaultSubtitleAccessibility sets DefaultSubtitleAccessibility field to given value.


### GetDefaultSubtitleForced

`func (o *UserProfile) GetDefaultSubtitleForced() UserProfileDefaultSubtitleForced`

GetDefaultSubtitleForced returns the DefaultSubtitleForced field if non-nil, zero value otherwise.

### GetDefaultSubtitleForcedOk

`func (o *UserProfile) GetDefaultSubtitleForcedOk() (*UserProfileDefaultSubtitleForced, bool)`

GetDefaultSubtitleForcedOk returns a tuple with the DefaultSubtitleForced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultSubtitleForced

`func (o *UserProfile) SetDefaultSubtitleForced(v UserProfileDefaultSubtitleForced)`

SetDefaultSubtitleForced sets DefaultSubtitleForced field to given value.


### GetDefaultSubtitleLanguage

`func (o *UserProfile) GetDefaultSubtitleLanguage() string`

GetDefaultSubtitleLanguage returns the DefaultSubtitleLanguage field if non-nil, zero value otherwise.

### GetDefaultSubtitleLanguageOk

`func (o *UserProfile) GetDefaultSubtitleLanguageOk() (*string, bool)`

GetDefaultSubtitleLanguageOk returns a tuple with the DefaultSubtitleLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultSubtitleLanguage

`func (o *UserProfile) SetDefaultSubtitleLanguage(v string)`

SetDefaultSubtitleLanguage sets DefaultSubtitleLanguage field to given value.


### SetDefaultSubtitleLanguageNil

`func (o *UserProfile) SetDefaultSubtitleLanguageNil(b bool)`

 SetDefaultSubtitleLanguageNil sets the value for DefaultSubtitleLanguage to be an explicit nil

### UnsetDefaultSubtitleLanguage
`func (o *UserProfile) UnsetDefaultSubtitleLanguage()`

UnsetDefaultSubtitleLanguage ensures that no value is present for DefaultSubtitleLanguage, not even an explicit nil
### GetDefaultSubtitleLanguages

`func (o *UserProfile) GetDefaultSubtitleLanguages() []string`

GetDefaultSubtitleLanguages returns the DefaultSubtitleLanguages field if non-nil, zero value otherwise.

### GetDefaultSubtitleLanguagesOk

`func (o *UserProfile) GetDefaultSubtitleLanguagesOk() (*[]string, bool)`

GetDefaultSubtitleLanguagesOk returns a tuple with the DefaultSubtitleLanguages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultSubtitleLanguages

`func (o *UserProfile) SetDefaultSubtitleLanguages(v []string)`

SetDefaultSubtitleLanguages sets DefaultSubtitleLanguages field to given value.

### HasDefaultSubtitleLanguages

`func (o *UserProfile) HasDefaultSubtitleLanguages() bool`

HasDefaultSubtitleLanguages returns a boolean if a field has been set.

### SetDefaultSubtitleLanguagesNil

`func (o *UserProfile) SetDefaultSubtitleLanguagesNil(b bool)`

 SetDefaultSubtitleLanguagesNil sets the value for DefaultSubtitleLanguages to be an explicit nil

### UnsetDefaultSubtitleLanguages
`func (o *UserProfile) UnsetDefaultSubtitleLanguages()`

UnsetDefaultSubtitleLanguages ensures that no value is present for DefaultSubtitleLanguages, not even an explicit nil
### GetMediaReviewsLanguages

`func (o *UserProfile) GetMediaReviewsLanguages() []string`

GetMediaReviewsLanguages returns the MediaReviewsLanguages field if non-nil, zero value otherwise.

### GetMediaReviewsLanguagesOk

`func (o *UserProfile) GetMediaReviewsLanguagesOk() (*[]string, bool)`

GetMediaReviewsLanguagesOk returns a tuple with the MediaReviewsLanguages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaReviewsLanguages

`func (o *UserProfile) SetMediaReviewsLanguages(v []string)`

SetMediaReviewsLanguages sets MediaReviewsLanguages field to given value.

### HasMediaReviewsLanguages

`func (o *UserProfile) HasMediaReviewsLanguages() bool`

HasMediaReviewsLanguages returns a boolean if a field has been set.

### SetMediaReviewsLanguagesNil

`func (o *UserProfile) SetMediaReviewsLanguagesNil(b bool)`

 SetMediaReviewsLanguagesNil sets the value for MediaReviewsLanguages to be an explicit nil

### UnsetMediaReviewsLanguages
`func (o *UserProfile) UnsetMediaReviewsLanguages()`

UnsetMediaReviewsLanguages ensures that no value is present for MediaReviewsLanguages, not even an explicit nil
### GetMediaReviewsVisibility

`func (o *UserProfile) GetMediaReviewsVisibility() UserProfileMediaReviewsVisibility`

GetMediaReviewsVisibility returns the MediaReviewsVisibility field if non-nil, zero value otherwise.

### GetMediaReviewsVisibilityOk

`func (o *UserProfile) GetMediaReviewsVisibilityOk() (*UserProfileMediaReviewsVisibility, bool)`

GetMediaReviewsVisibilityOk returns a tuple with the MediaReviewsVisibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaReviewsVisibility

`func (o *UserProfile) SetMediaReviewsVisibility(v UserProfileMediaReviewsVisibility)`

SetMediaReviewsVisibility sets MediaReviewsVisibility field to given value.


### GetWatchedIndicator

`func (o *UserProfile) GetWatchedIndicator() UserProfileWatchedIndicator`

GetWatchedIndicator returns the WatchedIndicator field if non-nil, zero value otherwise.

### GetWatchedIndicatorOk

`func (o *UserProfile) GetWatchedIndicatorOk() (*UserProfileWatchedIndicator, bool)`

GetWatchedIndicatorOk returns a tuple with the WatchedIndicator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWatchedIndicator

`func (o *UserProfile) SetWatchedIndicator(v UserProfileWatchedIndicator)`

SetWatchedIndicator sets WatchedIndicator field to given value.


### GetMediaPostsVisibility

`func (o *UserProfile) GetMediaPostsVisibility() bool`

GetMediaPostsVisibility returns the MediaPostsVisibility field if non-nil, zero value otherwise.

### GetMediaPostsVisibilityOk

`func (o *UserProfile) GetMediaPostsVisibilityOk() (*bool, bool)`

GetMediaPostsVisibilityOk returns a tuple with the MediaPostsVisibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaPostsVisibility

`func (o *UserProfile) SetMediaPostsVisibility(v bool)`

SetMediaPostsVisibility sets MediaPostsVisibility field to given value.

### HasMediaPostsVisibility

`func (o *UserProfile) HasMediaPostsVisibility() bool`

HasMediaPostsVisibility returns a boolean if a field has been set.

### GetClearLogosVisibility

`func (o *UserProfile) GetClearLogosVisibility() bool`

GetClearLogosVisibility returns the ClearLogosVisibility field if non-nil, zero value otherwise.

### GetClearLogosVisibilityOk

`func (o *UserProfile) GetClearLogosVisibilityOk() (*bool, bool)`

GetClearLogosVisibilityOk returns a tuple with the ClearLogosVisibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClearLogosVisibility

`func (o *UserProfile) SetClearLogosVisibility(v bool)`

SetClearLogosVisibility sets ClearLogosVisibility field to given value.

### HasClearLogosVisibility

`func (o *UserProfile) HasClearLogosVisibility() bool`

HasClearLogosVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


