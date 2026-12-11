# SystemAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** |  | [optional] 
**Name** | Pointer to **string** | Name of the server-local system account. | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**DefaultAudioLanguage** | Pointer to **string** | Preferred audio language of the server-local account. | [optional] 
**AutoSelectAudio** | Pointer to **bool** | Whether automatic audio selection is enabled for the server-local account. | [optional] 
**DefaultSubtitleLanguage** | Pointer to **string** | Preferred subtitle language of the server-local account. | [optional] 
**SubtitleMode** | Pointer to **int32** | Subtitle selection mode of the server-local account. No exhaustive mode set is established by the pinned fixture. | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 

## Methods

### NewSystemAccount

`func NewSystemAccount() *SystemAccount`

NewSystemAccount instantiates a new SystemAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSystemAccountWithDefaults

`func NewSystemAccountWithDefaults() *SystemAccount`

NewSystemAccountWithDefaults instantiates a new SystemAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SystemAccount) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SystemAccount) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SystemAccount) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *SystemAccount) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SystemAccount) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SystemAccount) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SystemAccount) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SystemAccount) HasName() bool`

HasName returns a boolean if a field has been set.

### GetKey

`func (o *SystemAccount) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *SystemAccount) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *SystemAccount) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *SystemAccount) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetDefaultAudioLanguage

`func (o *SystemAccount) GetDefaultAudioLanguage() string`

GetDefaultAudioLanguage returns the DefaultAudioLanguage field if non-nil, zero value otherwise.

### GetDefaultAudioLanguageOk

`func (o *SystemAccount) GetDefaultAudioLanguageOk() (*string, bool)`

GetDefaultAudioLanguageOk returns a tuple with the DefaultAudioLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultAudioLanguage

`func (o *SystemAccount) SetDefaultAudioLanguage(v string)`

SetDefaultAudioLanguage sets DefaultAudioLanguage field to given value.

### HasDefaultAudioLanguage

`func (o *SystemAccount) HasDefaultAudioLanguage() bool`

HasDefaultAudioLanguage returns a boolean if a field has been set.

### GetAutoSelectAudio

`func (o *SystemAccount) GetAutoSelectAudio() bool`

GetAutoSelectAudio returns the AutoSelectAudio field if non-nil, zero value otherwise.

### GetAutoSelectAudioOk

`func (o *SystemAccount) GetAutoSelectAudioOk() (*bool, bool)`

GetAutoSelectAudioOk returns a tuple with the AutoSelectAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSelectAudio

`func (o *SystemAccount) SetAutoSelectAudio(v bool)`

SetAutoSelectAudio sets AutoSelectAudio field to given value.

### HasAutoSelectAudio

`func (o *SystemAccount) HasAutoSelectAudio() bool`

HasAutoSelectAudio returns a boolean if a field has been set.

### GetDefaultSubtitleLanguage

`func (o *SystemAccount) GetDefaultSubtitleLanguage() string`

GetDefaultSubtitleLanguage returns the DefaultSubtitleLanguage field if non-nil, zero value otherwise.

### GetDefaultSubtitleLanguageOk

`func (o *SystemAccount) GetDefaultSubtitleLanguageOk() (*string, bool)`

GetDefaultSubtitleLanguageOk returns a tuple with the DefaultSubtitleLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultSubtitleLanguage

`func (o *SystemAccount) SetDefaultSubtitleLanguage(v string)`

SetDefaultSubtitleLanguage sets DefaultSubtitleLanguage field to given value.

### HasDefaultSubtitleLanguage

`func (o *SystemAccount) HasDefaultSubtitleLanguage() bool`

HasDefaultSubtitleLanguage returns a boolean if a field has been set.

### GetSubtitleMode

`func (o *SystemAccount) GetSubtitleMode() int32`

GetSubtitleMode returns the SubtitleMode field if non-nil, zero value otherwise.

### GetSubtitleModeOk

`func (o *SystemAccount) GetSubtitleModeOk() (*int32, bool)`

GetSubtitleModeOk returns a tuple with the SubtitleMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitleMode

`func (o *SystemAccount) SetSubtitleMode(v int32)`

SetSubtitleMode sets SubtitleMode field to given value.

### HasSubtitleMode

`func (o *SystemAccount) HasSubtitleMode() bool`

HasSubtitleMode returns a boolean if a field has been set.

### GetThumb

`func (o *SystemAccount) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *SystemAccount) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *SystemAccount) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *SystemAccount) HasThumb() bool`

HasThumb returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


