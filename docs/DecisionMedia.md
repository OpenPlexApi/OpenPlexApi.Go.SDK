# DecisionMedia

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
**Id** | Pointer to **int64** |  | [optional] 
**Part** | Pointer to [**[]DecisionPart**](DecisionPart.md) |  | [optional] 
**Abr** | Pointer to **bool** |  | [optional] 
**ResourceSession** | Pointer to **string** |  | [optional] 

## Methods

### NewDecisionMedia

`func NewDecisionMedia() *DecisionMedia`

NewDecisionMedia instantiates a new DecisionMedia object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDecisionMediaWithDefaults

`func NewDecisionMediaWithDefaults() *DecisionMedia`

NewDecisionMediaWithDefaults instantiates a new DecisionMedia object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAspectRatio

`func (o *DecisionMedia) GetAspectRatio() float32`

GetAspectRatio returns the AspectRatio field if non-nil, zero value otherwise.

### GetAspectRatioOk

`func (o *DecisionMedia) GetAspectRatioOk() (*float32, bool)`

GetAspectRatioOk returns a tuple with the AspectRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAspectRatio

`func (o *DecisionMedia) SetAspectRatio(v float32)`

SetAspectRatio sets AspectRatio field to given value.

### HasAspectRatio

`func (o *DecisionMedia) HasAspectRatio() bool`

HasAspectRatio returns a boolean if a field has been set.

### GetAudioChannels

`func (o *DecisionMedia) GetAudioChannels() int32`

GetAudioChannels returns the AudioChannels field if non-nil, zero value otherwise.

### GetAudioChannelsOk

`func (o *DecisionMedia) GetAudioChannelsOk() (*int32, bool)`

GetAudioChannelsOk returns a tuple with the AudioChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannels

`func (o *DecisionMedia) SetAudioChannels(v int32)`

SetAudioChannels sets AudioChannels field to given value.

### HasAudioChannels

`func (o *DecisionMedia) HasAudioChannels() bool`

HasAudioChannels returns a boolean if a field has been set.

### GetAudioCodec

`func (o *DecisionMedia) GetAudioCodec() string`

GetAudioCodec returns the AudioCodec field if non-nil, zero value otherwise.

### GetAudioCodecOk

`func (o *DecisionMedia) GetAudioCodecOk() (*string, bool)`

GetAudioCodecOk returns a tuple with the AudioCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioCodec

`func (o *DecisionMedia) SetAudioCodec(v string)`

SetAudioCodec sets AudioCodec field to given value.

### HasAudioCodec

`func (o *DecisionMedia) HasAudioCodec() bool`

HasAudioCodec returns a boolean if a field has been set.

### GetAudioProfile

`func (o *DecisionMedia) GetAudioProfile() string`

GetAudioProfile returns the AudioProfile field if non-nil, zero value otherwise.

### GetAudioProfileOk

`func (o *DecisionMedia) GetAudioProfileOk() (*string, bool)`

GetAudioProfileOk returns a tuple with the AudioProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioProfile

`func (o *DecisionMedia) SetAudioProfile(v string)`

SetAudioProfile sets AudioProfile field to given value.

### HasAudioProfile

`func (o *DecisionMedia) HasAudioProfile() bool`

HasAudioProfile returns a boolean if a field has been set.

### GetBitrate

`func (o *DecisionMedia) GetBitrate() int32`

GetBitrate returns the Bitrate field if non-nil, zero value otherwise.

### GetBitrateOk

`func (o *DecisionMedia) GetBitrateOk() (*int32, bool)`

GetBitrateOk returns a tuple with the Bitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrate

`func (o *DecisionMedia) SetBitrate(v int32)`

SetBitrate sets Bitrate field to given value.

### HasBitrate

`func (o *DecisionMedia) HasBitrate() bool`

HasBitrate returns a boolean if a field has been set.

### GetContainer

`func (o *DecisionMedia) GetContainer() string`

GetContainer returns the Container field if non-nil, zero value otherwise.

### GetContainerOk

`func (o *DecisionMedia) GetContainerOk() (*string, bool)`

GetContainerOk returns a tuple with the Container field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainer

`func (o *DecisionMedia) SetContainer(v string)`

SetContainer sets Container field to given value.

### HasContainer

`func (o *DecisionMedia) HasContainer() bool`

HasContainer returns a boolean if a field has been set.

### GetDuration

`func (o *DecisionMedia) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *DecisionMedia) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *DecisionMedia) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *DecisionMedia) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetHas64bitOffsets

`func (o *DecisionMedia) GetHas64bitOffsets() bool`

GetHas64bitOffsets returns the Has64bitOffsets field if non-nil, zero value otherwise.

### GetHas64bitOffsetsOk

`func (o *DecisionMedia) GetHas64bitOffsetsOk() (*bool, bool)`

GetHas64bitOffsetsOk returns a tuple with the Has64bitOffsets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHas64bitOffsets

`func (o *DecisionMedia) SetHas64bitOffsets(v bool)`

SetHas64bitOffsets sets Has64bitOffsets field to given value.

### HasHas64bitOffsets

`func (o *DecisionMedia) HasHas64bitOffsets() bool`

HasHas64bitOffsets returns a boolean if a field has been set.

### GetHasVoiceActivity

`func (o *DecisionMedia) GetHasVoiceActivity() MediaHasVoiceActivity`

GetHasVoiceActivity returns the HasVoiceActivity field if non-nil, zero value otherwise.

### GetHasVoiceActivityOk

`func (o *DecisionMedia) GetHasVoiceActivityOk() (*MediaHasVoiceActivity, bool)`

GetHasVoiceActivityOk returns a tuple with the HasVoiceActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasVoiceActivity

`func (o *DecisionMedia) SetHasVoiceActivity(v MediaHasVoiceActivity)`

SetHasVoiceActivity sets HasVoiceActivity field to given value.

### HasHasVoiceActivity

`func (o *DecisionMedia) HasHasVoiceActivity() bool`

HasHasVoiceActivity returns a boolean if a field has been set.

### GetHeight

`func (o *DecisionMedia) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *DecisionMedia) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *DecisionMedia) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *DecisionMedia) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetOptimizedForStreaming

`func (o *DecisionMedia) GetOptimizedForStreaming() MediaOptimizedForStreaming`

GetOptimizedForStreaming returns the OptimizedForStreaming field if non-nil, zero value otherwise.

### GetOptimizedForStreamingOk

`func (o *DecisionMedia) GetOptimizedForStreamingOk() (*MediaOptimizedForStreaming, bool)`

GetOptimizedForStreamingOk returns a tuple with the OptimizedForStreaming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizedForStreaming

`func (o *DecisionMedia) SetOptimizedForStreaming(v MediaOptimizedForStreaming)`

SetOptimizedForStreaming sets OptimizedForStreaming field to given value.

### HasOptimizedForStreaming

`func (o *DecisionMedia) HasOptimizedForStreaming() bool`

HasOptimizedForStreaming returns a boolean if a field has been set.

### GetSelected

`func (o *DecisionMedia) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *DecisionMedia) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *DecisionMedia) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *DecisionMedia) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetUuid

`func (o *DecisionMedia) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *DecisionMedia) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *DecisionMedia) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *DecisionMedia) HasUuid() bool`

HasUuid returns a boolean if a field has been set.

### GetVideoCodec

`func (o *DecisionMedia) GetVideoCodec() string`

GetVideoCodec returns the VideoCodec field if non-nil, zero value otherwise.

### GetVideoCodecOk

`func (o *DecisionMedia) GetVideoCodecOk() (*string, bool)`

GetVideoCodecOk returns a tuple with the VideoCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoCodec

`func (o *DecisionMedia) SetVideoCodec(v string)`

SetVideoCodec sets VideoCodec field to given value.

### HasVideoCodec

`func (o *DecisionMedia) HasVideoCodec() bool`

HasVideoCodec returns a boolean if a field has been set.

### GetVideoFrameRate

`func (o *DecisionMedia) GetVideoFrameRate() string`

GetVideoFrameRate returns the VideoFrameRate field if non-nil, zero value otherwise.

### GetVideoFrameRateOk

`func (o *DecisionMedia) GetVideoFrameRateOk() (*string, bool)`

GetVideoFrameRateOk returns a tuple with the VideoFrameRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoFrameRate

`func (o *DecisionMedia) SetVideoFrameRate(v string)`

SetVideoFrameRate sets VideoFrameRate field to given value.

### HasVideoFrameRate

`func (o *DecisionMedia) HasVideoFrameRate() bool`

HasVideoFrameRate returns a boolean if a field has been set.

### GetVideoProfile

`func (o *DecisionMedia) GetVideoProfile() string`

GetVideoProfile returns the VideoProfile field if non-nil, zero value otherwise.

### GetVideoProfileOk

`func (o *DecisionMedia) GetVideoProfileOk() (*string, bool)`

GetVideoProfileOk returns a tuple with the VideoProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoProfile

`func (o *DecisionMedia) SetVideoProfile(v string)`

SetVideoProfile sets VideoProfile field to given value.

### HasVideoProfile

`func (o *DecisionMedia) HasVideoProfile() bool`

HasVideoProfile returns a boolean if a field has been set.

### GetVideoResolution

`func (o *DecisionMedia) GetVideoResolution() string`

GetVideoResolution returns the VideoResolution field if non-nil, zero value otherwise.

### GetVideoResolutionOk

`func (o *DecisionMedia) GetVideoResolutionOk() (*string, bool)`

GetVideoResolutionOk returns a tuple with the VideoResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoResolution

`func (o *DecisionMedia) SetVideoResolution(v string)`

SetVideoResolution sets VideoResolution field to given value.

### HasVideoResolution

`func (o *DecisionMedia) HasVideoResolution() bool`

HasVideoResolution returns a boolean if a field has been set.

### GetWidth

`func (o *DecisionMedia) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *DecisionMedia) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *DecisionMedia) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *DecisionMedia) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetId

`func (o *DecisionMedia) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DecisionMedia) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DecisionMedia) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *DecisionMedia) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPart

`func (o *DecisionMedia) GetPart() []DecisionPart`

GetPart returns the Part field if non-nil, zero value otherwise.

### GetPartOk

`func (o *DecisionMedia) GetPartOk() (*[]DecisionPart, bool)`

GetPartOk returns a tuple with the Part field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPart

`func (o *DecisionMedia) SetPart(v []DecisionPart)`

SetPart sets Part field to given value.

### HasPart

`func (o *DecisionMedia) HasPart() bool`

HasPart returns a boolean if a field has been set.

### GetAbr

`func (o *DecisionMedia) GetAbr() bool`

GetAbr returns the Abr field if non-nil, zero value otherwise.

### GetAbrOk

`func (o *DecisionMedia) GetAbrOk() (*bool, bool)`

GetAbrOk returns a tuple with the Abr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbr

`func (o *DecisionMedia) SetAbr(v bool)`

SetAbr sets Abr field to given value.

### HasAbr

`func (o *DecisionMedia) HasAbr() bool`

HasAbr returns a boolean if a field has been set.

### GetResourceSession

`func (o *DecisionMedia) GetResourceSession() string`

GetResourceSession returns the ResourceSession field if non-nil, zero value otherwise.

### GetResourceSessionOk

`func (o *DecisionMedia) GetResourceSessionOk() (*string, bool)`

GetResourceSessionOk returns a tuple with the ResourceSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceSession

`func (o *DecisionMedia) SetResourceSession(v string)`

SetResourceSession sets ResourceSession field to given value.

### HasResourceSession

`func (o *DecisionMedia) HasResourceSession() bool`

HasResourceSession returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


