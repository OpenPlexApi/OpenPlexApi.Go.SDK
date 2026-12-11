# PlaylistGeneratorSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdvancedSubtitles** | Pointer to [**GeneratorSettingAdvancedSubtitles**](GeneratorSettingAdvancedSubtitles.md) |  | [optional] 
**AudioBoost** | Pointer to **int32** |  | [optional] 
**AudioChannelCount** | Pointer to **int32** |  | [optional] 
**NormalizeLoudness** | Pointer to **bool** | Whether the optimizer generator normalizes audio loudness. JSON boolean in MediaSettings, unlike the integer query option (PMS API 1.2.5). | [optional] 
**BoostDialog** | Pointer to **bool** | Whether the optimizer generator boosts audio dialog. JSON boolean in MediaSettings, unlike the integer query option (PMS API 1.2.5). | [optional] 
**AutoAdjustQuality** | Pointer to **bool** |  | [optional] 
**AutoAdjustSubtitle** | Pointer to **bool** |  | [optional] 
**DirectPlay** | Pointer to **bool** |  | [optional] 
**DirectStream** | Pointer to **bool** |  | [optional] 
**DirectStreamAudio** | Pointer to **bool** |  | [optional] 
**DisableResolutionRotation** | Pointer to **bool** |  | [optional] 
**MaxVideoBitrate** | Pointer to **int32** |  | [optional] 
**MusicBitrate** | Pointer to **int32** |  | [optional] 
**PeakBitrate** | Pointer to **int32** |  | [optional] 
**PhotoQuality** | Pointer to **int32** |  | [optional] 
**PhotoResolution** | Pointer to **string** |  | [optional] 
**SecondsPerSegment** | Pointer to **int32** |  | [optional] 
**Subtitles** | Pointer to [**GeneratorSettingSubtitlesEnabled**](GeneratorSettingSubtitlesEnabled.md) |  | [optional] 
**SubtitleSize** | Pointer to **int32** |  | [optional] 
**VideoBitrate** | Pointer to **int32** |  | [optional] 
**VideoQuality** | Pointer to **int32** |  | [optional] 
**VideoResolution** | Pointer to **string** |  | [optional] 

## Methods

### NewPlaylistGeneratorSettings

`func NewPlaylistGeneratorSettings() *PlaylistGeneratorSettings`

NewPlaylistGeneratorSettings instantiates a new PlaylistGeneratorSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlaylistGeneratorSettingsWithDefaults

`func NewPlaylistGeneratorSettingsWithDefaults() *PlaylistGeneratorSettings`

NewPlaylistGeneratorSettingsWithDefaults instantiates a new PlaylistGeneratorSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvancedSubtitles

`func (o *PlaylistGeneratorSettings) GetAdvancedSubtitles() GeneratorSettingAdvancedSubtitles`

GetAdvancedSubtitles returns the AdvancedSubtitles field if non-nil, zero value otherwise.

### GetAdvancedSubtitlesOk

`func (o *PlaylistGeneratorSettings) GetAdvancedSubtitlesOk() (*GeneratorSettingAdvancedSubtitles, bool)`

GetAdvancedSubtitlesOk returns a tuple with the AdvancedSubtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvancedSubtitles

`func (o *PlaylistGeneratorSettings) SetAdvancedSubtitles(v GeneratorSettingAdvancedSubtitles)`

SetAdvancedSubtitles sets AdvancedSubtitles field to given value.

### HasAdvancedSubtitles

`func (o *PlaylistGeneratorSettings) HasAdvancedSubtitles() bool`

HasAdvancedSubtitles returns a boolean if a field has been set.

### GetAudioBoost

`func (o *PlaylistGeneratorSettings) GetAudioBoost() int32`

GetAudioBoost returns the AudioBoost field if non-nil, zero value otherwise.

### GetAudioBoostOk

`func (o *PlaylistGeneratorSettings) GetAudioBoostOk() (*int32, bool)`

GetAudioBoostOk returns a tuple with the AudioBoost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioBoost

`func (o *PlaylistGeneratorSettings) SetAudioBoost(v int32)`

SetAudioBoost sets AudioBoost field to given value.

### HasAudioBoost

`func (o *PlaylistGeneratorSettings) HasAudioBoost() bool`

HasAudioBoost returns a boolean if a field has been set.

### GetAudioChannelCount

`func (o *PlaylistGeneratorSettings) GetAudioChannelCount() int32`

GetAudioChannelCount returns the AudioChannelCount field if non-nil, zero value otherwise.

### GetAudioChannelCountOk

`func (o *PlaylistGeneratorSettings) GetAudioChannelCountOk() (*int32, bool)`

GetAudioChannelCountOk returns a tuple with the AudioChannelCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannelCount

`func (o *PlaylistGeneratorSettings) SetAudioChannelCount(v int32)`

SetAudioChannelCount sets AudioChannelCount field to given value.

### HasAudioChannelCount

`func (o *PlaylistGeneratorSettings) HasAudioChannelCount() bool`

HasAudioChannelCount returns a boolean if a field has been set.

### GetNormalizeLoudness

`func (o *PlaylistGeneratorSettings) GetNormalizeLoudness() bool`

GetNormalizeLoudness returns the NormalizeLoudness field if non-nil, zero value otherwise.

### GetNormalizeLoudnessOk

`func (o *PlaylistGeneratorSettings) GetNormalizeLoudnessOk() (*bool, bool)`

GetNormalizeLoudnessOk returns a tuple with the NormalizeLoudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNormalizeLoudness

`func (o *PlaylistGeneratorSettings) SetNormalizeLoudness(v bool)`

SetNormalizeLoudness sets NormalizeLoudness field to given value.

### HasNormalizeLoudness

`func (o *PlaylistGeneratorSettings) HasNormalizeLoudness() bool`

HasNormalizeLoudness returns a boolean if a field has been set.

### GetBoostDialog

`func (o *PlaylistGeneratorSettings) GetBoostDialog() bool`

GetBoostDialog returns the BoostDialog field if non-nil, zero value otherwise.

### GetBoostDialogOk

`func (o *PlaylistGeneratorSettings) GetBoostDialogOk() (*bool, bool)`

GetBoostDialogOk returns a tuple with the BoostDialog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBoostDialog

`func (o *PlaylistGeneratorSettings) SetBoostDialog(v bool)`

SetBoostDialog sets BoostDialog field to given value.

### HasBoostDialog

`func (o *PlaylistGeneratorSettings) HasBoostDialog() bool`

HasBoostDialog returns a boolean if a field has been set.

### GetAutoAdjustQuality

`func (o *PlaylistGeneratorSettings) GetAutoAdjustQuality() bool`

GetAutoAdjustQuality returns the AutoAdjustQuality field if non-nil, zero value otherwise.

### GetAutoAdjustQualityOk

`func (o *PlaylistGeneratorSettings) GetAutoAdjustQualityOk() (*bool, bool)`

GetAutoAdjustQualityOk returns a tuple with the AutoAdjustQuality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoAdjustQuality

`func (o *PlaylistGeneratorSettings) SetAutoAdjustQuality(v bool)`

SetAutoAdjustQuality sets AutoAdjustQuality field to given value.

### HasAutoAdjustQuality

`func (o *PlaylistGeneratorSettings) HasAutoAdjustQuality() bool`

HasAutoAdjustQuality returns a boolean if a field has been set.

### GetAutoAdjustSubtitle

`func (o *PlaylistGeneratorSettings) GetAutoAdjustSubtitle() bool`

GetAutoAdjustSubtitle returns the AutoAdjustSubtitle field if non-nil, zero value otherwise.

### GetAutoAdjustSubtitleOk

`func (o *PlaylistGeneratorSettings) GetAutoAdjustSubtitleOk() (*bool, bool)`

GetAutoAdjustSubtitleOk returns a tuple with the AutoAdjustSubtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoAdjustSubtitle

`func (o *PlaylistGeneratorSettings) SetAutoAdjustSubtitle(v bool)`

SetAutoAdjustSubtitle sets AutoAdjustSubtitle field to given value.

### HasAutoAdjustSubtitle

`func (o *PlaylistGeneratorSettings) HasAutoAdjustSubtitle() bool`

HasAutoAdjustSubtitle returns a boolean if a field has been set.

### GetDirectPlay

`func (o *PlaylistGeneratorSettings) GetDirectPlay() bool`

GetDirectPlay returns the DirectPlay field if non-nil, zero value otherwise.

### GetDirectPlayOk

`func (o *PlaylistGeneratorSettings) GetDirectPlayOk() (*bool, bool)`

GetDirectPlayOk returns a tuple with the DirectPlay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectPlay

`func (o *PlaylistGeneratorSettings) SetDirectPlay(v bool)`

SetDirectPlay sets DirectPlay field to given value.

### HasDirectPlay

`func (o *PlaylistGeneratorSettings) HasDirectPlay() bool`

HasDirectPlay returns a boolean if a field has been set.

### GetDirectStream

`func (o *PlaylistGeneratorSettings) GetDirectStream() bool`

GetDirectStream returns the DirectStream field if non-nil, zero value otherwise.

### GetDirectStreamOk

`func (o *PlaylistGeneratorSettings) GetDirectStreamOk() (*bool, bool)`

GetDirectStreamOk returns a tuple with the DirectStream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectStream

`func (o *PlaylistGeneratorSettings) SetDirectStream(v bool)`

SetDirectStream sets DirectStream field to given value.

### HasDirectStream

`func (o *PlaylistGeneratorSettings) HasDirectStream() bool`

HasDirectStream returns a boolean if a field has been set.

### GetDirectStreamAudio

`func (o *PlaylistGeneratorSettings) GetDirectStreamAudio() bool`

GetDirectStreamAudio returns the DirectStreamAudio field if non-nil, zero value otherwise.

### GetDirectStreamAudioOk

`func (o *PlaylistGeneratorSettings) GetDirectStreamAudioOk() (*bool, bool)`

GetDirectStreamAudioOk returns a tuple with the DirectStreamAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectStreamAudio

`func (o *PlaylistGeneratorSettings) SetDirectStreamAudio(v bool)`

SetDirectStreamAudio sets DirectStreamAudio field to given value.

### HasDirectStreamAudio

`func (o *PlaylistGeneratorSettings) HasDirectStreamAudio() bool`

HasDirectStreamAudio returns a boolean if a field has been set.

### GetDisableResolutionRotation

`func (o *PlaylistGeneratorSettings) GetDisableResolutionRotation() bool`

GetDisableResolutionRotation returns the DisableResolutionRotation field if non-nil, zero value otherwise.

### GetDisableResolutionRotationOk

`func (o *PlaylistGeneratorSettings) GetDisableResolutionRotationOk() (*bool, bool)`

GetDisableResolutionRotationOk returns a tuple with the DisableResolutionRotation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableResolutionRotation

`func (o *PlaylistGeneratorSettings) SetDisableResolutionRotation(v bool)`

SetDisableResolutionRotation sets DisableResolutionRotation field to given value.

### HasDisableResolutionRotation

`func (o *PlaylistGeneratorSettings) HasDisableResolutionRotation() bool`

HasDisableResolutionRotation returns a boolean if a field has been set.

### GetMaxVideoBitrate

`func (o *PlaylistGeneratorSettings) GetMaxVideoBitrate() int32`

GetMaxVideoBitrate returns the MaxVideoBitrate field if non-nil, zero value otherwise.

### GetMaxVideoBitrateOk

`func (o *PlaylistGeneratorSettings) GetMaxVideoBitrateOk() (*int32, bool)`

GetMaxVideoBitrateOk returns a tuple with the MaxVideoBitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxVideoBitrate

`func (o *PlaylistGeneratorSettings) SetMaxVideoBitrate(v int32)`

SetMaxVideoBitrate sets MaxVideoBitrate field to given value.

### HasMaxVideoBitrate

`func (o *PlaylistGeneratorSettings) HasMaxVideoBitrate() bool`

HasMaxVideoBitrate returns a boolean if a field has been set.

### GetMusicBitrate

`func (o *PlaylistGeneratorSettings) GetMusicBitrate() int32`

GetMusicBitrate returns the MusicBitrate field if non-nil, zero value otherwise.

### GetMusicBitrateOk

`func (o *PlaylistGeneratorSettings) GetMusicBitrateOk() (*int32, bool)`

GetMusicBitrateOk returns a tuple with the MusicBitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicBitrate

`func (o *PlaylistGeneratorSettings) SetMusicBitrate(v int32)`

SetMusicBitrate sets MusicBitrate field to given value.

### HasMusicBitrate

`func (o *PlaylistGeneratorSettings) HasMusicBitrate() bool`

HasMusicBitrate returns a boolean if a field has been set.

### GetPeakBitrate

`func (o *PlaylistGeneratorSettings) GetPeakBitrate() int32`

GetPeakBitrate returns the PeakBitrate field if non-nil, zero value otherwise.

### GetPeakBitrateOk

`func (o *PlaylistGeneratorSettings) GetPeakBitrateOk() (*int32, bool)`

GetPeakBitrateOk returns a tuple with the PeakBitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeakBitrate

`func (o *PlaylistGeneratorSettings) SetPeakBitrate(v int32)`

SetPeakBitrate sets PeakBitrate field to given value.

### HasPeakBitrate

`func (o *PlaylistGeneratorSettings) HasPeakBitrate() bool`

HasPeakBitrate returns a boolean if a field has been set.

### GetPhotoQuality

`func (o *PlaylistGeneratorSettings) GetPhotoQuality() int32`

GetPhotoQuality returns the PhotoQuality field if non-nil, zero value otherwise.

### GetPhotoQualityOk

`func (o *PlaylistGeneratorSettings) GetPhotoQualityOk() (*int32, bool)`

GetPhotoQualityOk returns a tuple with the PhotoQuality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhotoQuality

`func (o *PlaylistGeneratorSettings) SetPhotoQuality(v int32)`

SetPhotoQuality sets PhotoQuality field to given value.

### HasPhotoQuality

`func (o *PlaylistGeneratorSettings) HasPhotoQuality() bool`

HasPhotoQuality returns a boolean if a field has been set.

### GetPhotoResolution

`func (o *PlaylistGeneratorSettings) GetPhotoResolution() string`

GetPhotoResolution returns the PhotoResolution field if non-nil, zero value otherwise.

### GetPhotoResolutionOk

`func (o *PlaylistGeneratorSettings) GetPhotoResolutionOk() (*string, bool)`

GetPhotoResolutionOk returns a tuple with the PhotoResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhotoResolution

`func (o *PlaylistGeneratorSettings) SetPhotoResolution(v string)`

SetPhotoResolution sets PhotoResolution field to given value.

### HasPhotoResolution

`func (o *PlaylistGeneratorSettings) HasPhotoResolution() bool`

HasPhotoResolution returns a boolean if a field has been set.

### GetSecondsPerSegment

`func (o *PlaylistGeneratorSettings) GetSecondsPerSegment() int32`

GetSecondsPerSegment returns the SecondsPerSegment field if non-nil, zero value otherwise.

### GetSecondsPerSegmentOk

`func (o *PlaylistGeneratorSettings) GetSecondsPerSegmentOk() (*int32, bool)`

GetSecondsPerSegmentOk returns a tuple with the SecondsPerSegment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondsPerSegment

`func (o *PlaylistGeneratorSettings) SetSecondsPerSegment(v int32)`

SetSecondsPerSegment sets SecondsPerSegment field to given value.

### HasSecondsPerSegment

`func (o *PlaylistGeneratorSettings) HasSecondsPerSegment() bool`

HasSecondsPerSegment returns a boolean if a field has been set.

### GetSubtitles

`func (o *PlaylistGeneratorSettings) GetSubtitles() GeneratorSettingSubtitlesEnabled`

GetSubtitles returns the Subtitles field if non-nil, zero value otherwise.

### GetSubtitlesOk

`func (o *PlaylistGeneratorSettings) GetSubtitlesOk() (*GeneratorSettingSubtitlesEnabled, bool)`

GetSubtitlesOk returns a tuple with the Subtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitles

`func (o *PlaylistGeneratorSettings) SetSubtitles(v GeneratorSettingSubtitlesEnabled)`

SetSubtitles sets Subtitles field to given value.

### HasSubtitles

`func (o *PlaylistGeneratorSettings) HasSubtitles() bool`

HasSubtitles returns a boolean if a field has been set.

### GetSubtitleSize

`func (o *PlaylistGeneratorSettings) GetSubtitleSize() int32`

GetSubtitleSize returns the SubtitleSize field if non-nil, zero value otherwise.

### GetSubtitleSizeOk

`func (o *PlaylistGeneratorSettings) GetSubtitleSizeOk() (*int32, bool)`

GetSubtitleSizeOk returns a tuple with the SubtitleSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitleSize

`func (o *PlaylistGeneratorSettings) SetSubtitleSize(v int32)`

SetSubtitleSize sets SubtitleSize field to given value.

### HasSubtitleSize

`func (o *PlaylistGeneratorSettings) HasSubtitleSize() bool`

HasSubtitleSize returns a boolean if a field has been set.

### GetVideoBitrate

`func (o *PlaylistGeneratorSettings) GetVideoBitrate() int32`

GetVideoBitrate returns the VideoBitrate field if non-nil, zero value otherwise.

### GetVideoBitrateOk

`func (o *PlaylistGeneratorSettings) GetVideoBitrateOk() (*int32, bool)`

GetVideoBitrateOk returns a tuple with the VideoBitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoBitrate

`func (o *PlaylistGeneratorSettings) SetVideoBitrate(v int32)`

SetVideoBitrate sets VideoBitrate field to given value.

### HasVideoBitrate

`func (o *PlaylistGeneratorSettings) HasVideoBitrate() bool`

HasVideoBitrate returns a boolean if a field has been set.

### GetVideoQuality

`func (o *PlaylistGeneratorSettings) GetVideoQuality() int32`

GetVideoQuality returns the VideoQuality field if non-nil, zero value otherwise.

### GetVideoQualityOk

`func (o *PlaylistGeneratorSettings) GetVideoQualityOk() (*int32, bool)`

GetVideoQualityOk returns a tuple with the VideoQuality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoQuality

`func (o *PlaylistGeneratorSettings) SetVideoQuality(v int32)`

SetVideoQuality sets VideoQuality field to given value.

### HasVideoQuality

`func (o *PlaylistGeneratorSettings) HasVideoQuality() bool`

HasVideoQuality returns a boolean if a field has been set.

### GetVideoResolution

`func (o *PlaylistGeneratorSettings) GetVideoResolution() string`

GetVideoResolution returns the VideoResolution field if non-nil, zero value otherwise.

### GetVideoResolutionOk

`func (o *PlaylistGeneratorSettings) GetVideoResolutionOk() (*string, bool)`

GetVideoResolutionOk returns a tuple with the VideoResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoResolution

`func (o *PlaylistGeneratorSettings) SetVideoResolution(v string)`

SetVideoResolution sets VideoResolution field to given value.

### HasVideoResolution

`func (o *PlaylistGeneratorSettings) HasVideoResolution() bool`

HasVideoResolution returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


