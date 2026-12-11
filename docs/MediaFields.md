# MediaFields

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AspectRatio** | Pointer to **float32** |  | [optional] 
**AudioChannels** | Pointer to **int32** |  | [optional] 
**AudioCodec** | Pointer to **string** |  | [optional] 
**AudioProfile** | Pointer to **string** |  | [optional] 
**Bitrate** | Pointer to **int32** |  | [optional] 
**Container** | Pointer to **string** |  | [optional] 
**Duration** | Pointer to **int32** |  | [optional] 
**Has64bitOffsets** | Pointer to **bool** |  | [optional] 
**HasVoiceActivity** | Pointer to [**MediaHasVoiceActivity**](MediaHasVoiceActivity.md) |  | [optional] 
**Height** | Pointer to **int32** |  | [optional] 
**OptimizedForStreaming** | Pointer to [**MediaOptimizedForStreaming**](MediaOptimizedForStreaming.md) |  | [optional] 
**Selected** | Pointer to **bool** | Whether this media version is selected for playback. | [optional] 
**Uuid** | Pointer to **string** | Unique identifier for this media instance. | [optional] 
**VideoCodec** | Pointer to **string** |  | [optional] 
**VideoFrameRate** | Pointer to **string** |  | [optional] 
**VideoProfile** | Pointer to **string** |  | [optional] 
**VideoResolution** | Pointer to **string** |  | [optional] 
**Width** | Pointer to **int32** |  | [optional] 

## Methods

### NewMediaFields

`func NewMediaFields() *MediaFields`

NewMediaFields instantiates a new MediaFields object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaFieldsWithDefaults

`func NewMediaFieldsWithDefaults() *MediaFields`

NewMediaFieldsWithDefaults instantiates a new MediaFields object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAspectRatio

`func (o *MediaFields) GetAspectRatio() float32`

GetAspectRatio returns the AspectRatio field if non-nil, zero value otherwise.

### GetAspectRatioOk

`func (o *MediaFields) GetAspectRatioOk() (*float32, bool)`

GetAspectRatioOk returns a tuple with the AspectRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAspectRatio

`func (o *MediaFields) SetAspectRatio(v float32)`

SetAspectRatio sets AspectRatio field to given value.

### HasAspectRatio

`func (o *MediaFields) HasAspectRatio() bool`

HasAspectRatio returns a boolean if a field has been set.

### GetAudioChannels

`func (o *MediaFields) GetAudioChannels() int32`

GetAudioChannels returns the AudioChannels field if non-nil, zero value otherwise.

### GetAudioChannelsOk

`func (o *MediaFields) GetAudioChannelsOk() (*int32, bool)`

GetAudioChannelsOk returns a tuple with the AudioChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannels

`func (o *MediaFields) SetAudioChannels(v int32)`

SetAudioChannels sets AudioChannels field to given value.

### HasAudioChannels

`func (o *MediaFields) HasAudioChannels() bool`

HasAudioChannels returns a boolean if a field has been set.

### GetAudioCodec

`func (o *MediaFields) GetAudioCodec() string`

GetAudioCodec returns the AudioCodec field if non-nil, zero value otherwise.

### GetAudioCodecOk

`func (o *MediaFields) GetAudioCodecOk() (*string, bool)`

GetAudioCodecOk returns a tuple with the AudioCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioCodec

`func (o *MediaFields) SetAudioCodec(v string)`

SetAudioCodec sets AudioCodec field to given value.

### HasAudioCodec

`func (o *MediaFields) HasAudioCodec() bool`

HasAudioCodec returns a boolean if a field has been set.

### GetAudioProfile

`func (o *MediaFields) GetAudioProfile() string`

GetAudioProfile returns the AudioProfile field if non-nil, zero value otherwise.

### GetAudioProfileOk

`func (o *MediaFields) GetAudioProfileOk() (*string, bool)`

GetAudioProfileOk returns a tuple with the AudioProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioProfile

`func (o *MediaFields) SetAudioProfile(v string)`

SetAudioProfile sets AudioProfile field to given value.

### HasAudioProfile

`func (o *MediaFields) HasAudioProfile() bool`

HasAudioProfile returns a boolean if a field has been set.

### GetBitrate

`func (o *MediaFields) GetBitrate() int32`

GetBitrate returns the Bitrate field if non-nil, zero value otherwise.

### GetBitrateOk

`func (o *MediaFields) GetBitrateOk() (*int32, bool)`

GetBitrateOk returns a tuple with the Bitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrate

`func (o *MediaFields) SetBitrate(v int32)`

SetBitrate sets Bitrate field to given value.

### HasBitrate

`func (o *MediaFields) HasBitrate() bool`

HasBitrate returns a boolean if a field has been set.

### GetContainer

`func (o *MediaFields) GetContainer() string`

GetContainer returns the Container field if non-nil, zero value otherwise.

### GetContainerOk

`func (o *MediaFields) GetContainerOk() (*string, bool)`

GetContainerOk returns a tuple with the Container field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainer

`func (o *MediaFields) SetContainer(v string)`

SetContainer sets Container field to given value.

### HasContainer

`func (o *MediaFields) HasContainer() bool`

HasContainer returns a boolean if a field has been set.

### GetDuration

`func (o *MediaFields) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *MediaFields) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *MediaFields) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *MediaFields) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetHas64bitOffsets

`func (o *MediaFields) GetHas64bitOffsets() bool`

GetHas64bitOffsets returns the Has64bitOffsets field if non-nil, zero value otherwise.

### GetHas64bitOffsetsOk

`func (o *MediaFields) GetHas64bitOffsetsOk() (*bool, bool)`

GetHas64bitOffsetsOk returns a tuple with the Has64bitOffsets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHas64bitOffsets

`func (o *MediaFields) SetHas64bitOffsets(v bool)`

SetHas64bitOffsets sets Has64bitOffsets field to given value.

### HasHas64bitOffsets

`func (o *MediaFields) HasHas64bitOffsets() bool`

HasHas64bitOffsets returns a boolean if a field has been set.

### GetHasVoiceActivity

`func (o *MediaFields) GetHasVoiceActivity() MediaHasVoiceActivity`

GetHasVoiceActivity returns the HasVoiceActivity field if non-nil, zero value otherwise.

### GetHasVoiceActivityOk

`func (o *MediaFields) GetHasVoiceActivityOk() (*MediaHasVoiceActivity, bool)`

GetHasVoiceActivityOk returns a tuple with the HasVoiceActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasVoiceActivity

`func (o *MediaFields) SetHasVoiceActivity(v MediaHasVoiceActivity)`

SetHasVoiceActivity sets HasVoiceActivity field to given value.

### HasHasVoiceActivity

`func (o *MediaFields) HasHasVoiceActivity() bool`

HasHasVoiceActivity returns a boolean if a field has been set.

### GetHeight

`func (o *MediaFields) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *MediaFields) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *MediaFields) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *MediaFields) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetOptimizedForStreaming

`func (o *MediaFields) GetOptimizedForStreaming() MediaOptimizedForStreaming`

GetOptimizedForStreaming returns the OptimizedForStreaming field if non-nil, zero value otherwise.

### GetOptimizedForStreamingOk

`func (o *MediaFields) GetOptimizedForStreamingOk() (*MediaOptimizedForStreaming, bool)`

GetOptimizedForStreamingOk returns a tuple with the OptimizedForStreaming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizedForStreaming

`func (o *MediaFields) SetOptimizedForStreaming(v MediaOptimizedForStreaming)`

SetOptimizedForStreaming sets OptimizedForStreaming field to given value.

### HasOptimizedForStreaming

`func (o *MediaFields) HasOptimizedForStreaming() bool`

HasOptimizedForStreaming returns a boolean if a field has been set.

### GetSelected

`func (o *MediaFields) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *MediaFields) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *MediaFields) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *MediaFields) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetUuid

`func (o *MediaFields) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *MediaFields) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *MediaFields) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *MediaFields) HasUuid() bool`

HasUuid returns a boolean if a field has been set.

### GetVideoCodec

`func (o *MediaFields) GetVideoCodec() string`

GetVideoCodec returns the VideoCodec field if non-nil, zero value otherwise.

### GetVideoCodecOk

`func (o *MediaFields) GetVideoCodecOk() (*string, bool)`

GetVideoCodecOk returns a tuple with the VideoCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoCodec

`func (o *MediaFields) SetVideoCodec(v string)`

SetVideoCodec sets VideoCodec field to given value.

### HasVideoCodec

`func (o *MediaFields) HasVideoCodec() bool`

HasVideoCodec returns a boolean if a field has been set.

### GetVideoFrameRate

`func (o *MediaFields) GetVideoFrameRate() string`

GetVideoFrameRate returns the VideoFrameRate field if non-nil, zero value otherwise.

### GetVideoFrameRateOk

`func (o *MediaFields) GetVideoFrameRateOk() (*string, bool)`

GetVideoFrameRateOk returns a tuple with the VideoFrameRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoFrameRate

`func (o *MediaFields) SetVideoFrameRate(v string)`

SetVideoFrameRate sets VideoFrameRate field to given value.

### HasVideoFrameRate

`func (o *MediaFields) HasVideoFrameRate() bool`

HasVideoFrameRate returns a boolean if a field has been set.

### GetVideoProfile

`func (o *MediaFields) GetVideoProfile() string`

GetVideoProfile returns the VideoProfile field if non-nil, zero value otherwise.

### GetVideoProfileOk

`func (o *MediaFields) GetVideoProfileOk() (*string, bool)`

GetVideoProfileOk returns a tuple with the VideoProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoProfile

`func (o *MediaFields) SetVideoProfile(v string)`

SetVideoProfile sets VideoProfile field to given value.

### HasVideoProfile

`func (o *MediaFields) HasVideoProfile() bool`

HasVideoProfile returns a boolean if a field has been set.

### GetVideoResolution

`func (o *MediaFields) GetVideoResolution() string`

GetVideoResolution returns the VideoResolution field if non-nil, zero value otherwise.

### GetVideoResolutionOk

`func (o *MediaFields) GetVideoResolutionOk() (*string, bool)`

GetVideoResolutionOk returns a tuple with the VideoResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoResolution

`func (o *MediaFields) SetVideoResolution(v string)`

SetVideoResolution sets VideoResolution field to given value.

### HasVideoResolution

`func (o *MediaFields) HasVideoResolution() bool`

HasVideoResolution returns a boolean if a field has been set.

### GetWidth

`func (o *MediaFields) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *MediaFields) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *MediaFields) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *MediaFields) HasWidth() bool`

HasWidth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


