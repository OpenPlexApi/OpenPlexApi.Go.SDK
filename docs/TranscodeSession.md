# TranscodeSession

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Complete** | Pointer to **bool** |  | [optional] 
**Context** | Pointer to **string** |  | [optional] 
**Duration** | Pointer to **int32** |  | [optional] 
**Error** | Pointer to **bool** |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**Progress** | Pointer to **float32** |  | [optional] 
**Protocol** | Pointer to **string** |  | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**SourceAudioCodec** | Pointer to **string** |  | [optional] 
**SourceVideoCodec** | Pointer to **string** |  | [optional] 
**Speed** | Pointer to **float32** |  | [optional] 
**Throttled** | Pointer to **bool** |  | [optional] 
**TranscodeHwFullPipeline** | Pointer to **bool** |  | [optional] 
**TranscodeHwRequested** | Pointer to **bool** |  | [optional] 
**VideoDecision** | Pointer to **string** | Video processing decision reported by the transcode session. | [optional] 
**AudioDecision** | Pointer to **string** | Audio processing decision reported by the transcode session. | [optional] 
**SubtitleDecision** | Pointer to **string** | Subtitle processing decision reported by the transcode session. | [optional] 
**VideoCodec** | Pointer to **string** |  | [optional] 
**AudioCodec** | Pointer to **string** |  | [optional] 
**TranscodeHwDecoding** | Pointer to **string** | Hardware API reported for video decoding, when present. | [optional] 
**TranscodeHwEncoding** | Pointer to **string** | Hardware API reported for video encoding, when present. | [optional] 
**Container** | Pointer to **string** |  | [optional] 
**AudioChannels** | Pointer to **int32** |  | [optional] 
**Width** | Pointer to **int32** |  | [optional] 
**Height** | Pointer to **int32** |  | [optional] 
**TranscodeHwDecodingTitle** | Pointer to **string** | Display name of the hardware decoding backend reported by the session. | [optional] 
**TranscodeHwEncodingTitle** | Pointer to **string** | Display name of the hardware encoding backend reported by the session. | [optional] 

## Methods

### NewTranscodeSession

`func NewTranscodeSession() *TranscodeSession`

NewTranscodeSession instantiates a new TranscodeSession object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTranscodeSessionWithDefaults

`func NewTranscodeSessionWithDefaults() *TranscodeSession`

NewTranscodeSessionWithDefaults instantiates a new TranscodeSession object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComplete

`func (o *TranscodeSession) GetComplete() bool`

GetComplete returns the Complete field if non-nil, zero value otherwise.

### GetCompleteOk

`func (o *TranscodeSession) GetCompleteOk() (*bool, bool)`

GetCompleteOk returns a tuple with the Complete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplete

`func (o *TranscodeSession) SetComplete(v bool)`

SetComplete sets Complete field to given value.

### HasComplete

`func (o *TranscodeSession) HasComplete() bool`

HasComplete returns a boolean if a field has been set.

### GetContext

`func (o *TranscodeSession) GetContext() string`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *TranscodeSession) GetContextOk() (*string, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *TranscodeSession) SetContext(v string)`

SetContext sets Context field to given value.

### HasContext

`func (o *TranscodeSession) HasContext() bool`

HasContext returns a boolean if a field has been set.

### GetDuration

`func (o *TranscodeSession) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *TranscodeSession) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *TranscodeSession) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *TranscodeSession) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetError

`func (o *TranscodeSession) GetError() bool`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *TranscodeSession) GetErrorOk() (*bool, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *TranscodeSession) SetError(v bool)`

SetError sets Error field to given value.

### HasError

`func (o *TranscodeSession) HasError() bool`

HasError returns a boolean if a field has been set.

### GetKey

`func (o *TranscodeSession) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *TranscodeSession) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *TranscodeSession) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *TranscodeSession) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetProgress

`func (o *TranscodeSession) GetProgress() float32`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *TranscodeSession) GetProgressOk() (*float32, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *TranscodeSession) SetProgress(v float32)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *TranscodeSession) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### GetProtocol

`func (o *TranscodeSession) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *TranscodeSession) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *TranscodeSession) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *TranscodeSession) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetSize

`func (o *TranscodeSession) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *TranscodeSession) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *TranscodeSession) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *TranscodeSession) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetSourceAudioCodec

`func (o *TranscodeSession) GetSourceAudioCodec() string`

GetSourceAudioCodec returns the SourceAudioCodec field if non-nil, zero value otherwise.

### GetSourceAudioCodecOk

`func (o *TranscodeSession) GetSourceAudioCodecOk() (*string, bool)`

GetSourceAudioCodecOk returns a tuple with the SourceAudioCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceAudioCodec

`func (o *TranscodeSession) SetSourceAudioCodec(v string)`

SetSourceAudioCodec sets SourceAudioCodec field to given value.

### HasSourceAudioCodec

`func (o *TranscodeSession) HasSourceAudioCodec() bool`

HasSourceAudioCodec returns a boolean if a field has been set.

### GetSourceVideoCodec

`func (o *TranscodeSession) GetSourceVideoCodec() string`

GetSourceVideoCodec returns the SourceVideoCodec field if non-nil, zero value otherwise.

### GetSourceVideoCodecOk

`func (o *TranscodeSession) GetSourceVideoCodecOk() (*string, bool)`

GetSourceVideoCodecOk returns a tuple with the SourceVideoCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceVideoCodec

`func (o *TranscodeSession) SetSourceVideoCodec(v string)`

SetSourceVideoCodec sets SourceVideoCodec field to given value.

### HasSourceVideoCodec

`func (o *TranscodeSession) HasSourceVideoCodec() bool`

HasSourceVideoCodec returns a boolean if a field has been set.

### GetSpeed

`func (o *TranscodeSession) GetSpeed() float32`

GetSpeed returns the Speed field if non-nil, zero value otherwise.

### GetSpeedOk

`func (o *TranscodeSession) GetSpeedOk() (*float32, bool)`

GetSpeedOk returns a tuple with the Speed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeed

`func (o *TranscodeSession) SetSpeed(v float32)`

SetSpeed sets Speed field to given value.

### HasSpeed

`func (o *TranscodeSession) HasSpeed() bool`

HasSpeed returns a boolean if a field has been set.

### GetThrottled

`func (o *TranscodeSession) GetThrottled() bool`

GetThrottled returns the Throttled field if non-nil, zero value otherwise.

### GetThrottledOk

`func (o *TranscodeSession) GetThrottledOk() (*bool, bool)`

GetThrottledOk returns a tuple with the Throttled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThrottled

`func (o *TranscodeSession) SetThrottled(v bool)`

SetThrottled sets Throttled field to given value.

### HasThrottled

`func (o *TranscodeSession) HasThrottled() bool`

HasThrottled returns a boolean if a field has been set.

### GetTranscodeHwFullPipeline

`func (o *TranscodeSession) GetTranscodeHwFullPipeline() bool`

GetTranscodeHwFullPipeline returns the TranscodeHwFullPipeline field if non-nil, zero value otherwise.

### GetTranscodeHwFullPipelineOk

`func (o *TranscodeSession) GetTranscodeHwFullPipelineOk() (*bool, bool)`

GetTranscodeHwFullPipelineOk returns a tuple with the TranscodeHwFullPipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeHwFullPipeline

`func (o *TranscodeSession) SetTranscodeHwFullPipeline(v bool)`

SetTranscodeHwFullPipeline sets TranscodeHwFullPipeline field to given value.

### HasTranscodeHwFullPipeline

`func (o *TranscodeSession) HasTranscodeHwFullPipeline() bool`

HasTranscodeHwFullPipeline returns a boolean if a field has been set.

### GetTranscodeHwRequested

`func (o *TranscodeSession) GetTranscodeHwRequested() bool`

GetTranscodeHwRequested returns the TranscodeHwRequested field if non-nil, zero value otherwise.

### GetTranscodeHwRequestedOk

`func (o *TranscodeSession) GetTranscodeHwRequestedOk() (*bool, bool)`

GetTranscodeHwRequestedOk returns a tuple with the TranscodeHwRequested field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeHwRequested

`func (o *TranscodeSession) SetTranscodeHwRequested(v bool)`

SetTranscodeHwRequested sets TranscodeHwRequested field to given value.

### HasTranscodeHwRequested

`func (o *TranscodeSession) HasTranscodeHwRequested() bool`

HasTranscodeHwRequested returns a boolean if a field has been set.

### GetVideoDecision

`func (o *TranscodeSession) GetVideoDecision() string`

GetVideoDecision returns the VideoDecision field if non-nil, zero value otherwise.

### GetVideoDecisionOk

`func (o *TranscodeSession) GetVideoDecisionOk() (*string, bool)`

GetVideoDecisionOk returns a tuple with the VideoDecision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoDecision

`func (o *TranscodeSession) SetVideoDecision(v string)`

SetVideoDecision sets VideoDecision field to given value.

### HasVideoDecision

`func (o *TranscodeSession) HasVideoDecision() bool`

HasVideoDecision returns a boolean if a field has been set.

### GetAudioDecision

`func (o *TranscodeSession) GetAudioDecision() string`

GetAudioDecision returns the AudioDecision field if non-nil, zero value otherwise.

### GetAudioDecisionOk

`func (o *TranscodeSession) GetAudioDecisionOk() (*string, bool)`

GetAudioDecisionOk returns a tuple with the AudioDecision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioDecision

`func (o *TranscodeSession) SetAudioDecision(v string)`

SetAudioDecision sets AudioDecision field to given value.

### HasAudioDecision

`func (o *TranscodeSession) HasAudioDecision() bool`

HasAudioDecision returns a boolean if a field has been set.

### GetSubtitleDecision

`func (o *TranscodeSession) GetSubtitleDecision() string`

GetSubtitleDecision returns the SubtitleDecision field if non-nil, zero value otherwise.

### GetSubtitleDecisionOk

`func (o *TranscodeSession) GetSubtitleDecisionOk() (*string, bool)`

GetSubtitleDecisionOk returns a tuple with the SubtitleDecision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitleDecision

`func (o *TranscodeSession) SetSubtitleDecision(v string)`

SetSubtitleDecision sets SubtitleDecision field to given value.

### HasSubtitleDecision

`func (o *TranscodeSession) HasSubtitleDecision() bool`

HasSubtitleDecision returns a boolean if a field has been set.

### GetVideoCodec

`func (o *TranscodeSession) GetVideoCodec() string`

GetVideoCodec returns the VideoCodec field if non-nil, zero value otherwise.

### GetVideoCodecOk

`func (o *TranscodeSession) GetVideoCodecOk() (*string, bool)`

GetVideoCodecOk returns a tuple with the VideoCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoCodec

`func (o *TranscodeSession) SetVideoCodec(v string)`

SetVideoCodec sets VideoCodec field to given value.

### HasVideoCodec

`func (o *TranscodeSession) HasVideoCodec() bool`

HasVideoCodec returns a boolean if a field has been set.

### GetAudioCodec

`func (o *TranscodeSession) GetAudioCodec() string`

GetAudioCodec returns the AudioCodec field if non-nil, zero value otherwise.

### GetAudioCodecOk

`func (o *TranscodeSession) GetAudioCodecOk() (*string, bool)`

GetAudioCodecOk returns a tuple with the AudioCodec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioCodec

`func (o *TranscodeSession) SetAudioCodec(v string)`

SetAudioCodec sets AudioCodec field to given value.

### HasAudioCodec

`func (o *TranscodeSession) HasAudioCodec() bool`

HasAudioCodec returns a boolean if a field has been set.

### GetTranscodeHwDecoding

`func (o *TranscodeSession) GetTranscodeHwDecoding() string`

GetTranscodeHwDecoding returns the TranscodeHwDecoding field if non-nil, zero value otherwise.

### GetTranscodeHwDecodingOk

`func (o *TranscodeSession) GetTranscodeHwDecodingOk() (*string, bool)`

GetTranscodeHwDecodingOk returns a tuple with the TranscodeHwDecoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeHwDecoding

`func (o *TranscodeSession) SetTranscodeHwDecoding(v string)`

SetTranscodeHwDecoding sets TranscodeHwDecoding field to given value.

### HasTranscodeHwDecoding

`func (o *TranscodeSession) HasTranscodeHwDecoding() bool`

HasTranscodeHwDecoding returns a boolean if a field has been set.

### GetTranscodeHwEncoding

`func (o *TranscodeSession) GetTranscodeHwEncoding() string`

GetTranscodeHwEncoding returns the TranscodeHwEncoding field if non-nil, zero value otherwise.

### GetTranscodeHwEncodingOk

`func (o *TranscodeSession) GetTranscodeHwEncodingOk() (*string, bool)`

GetTranscodeHwEncodingOk returns a tuple with the TranscodeHwEncoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeHwEncoding

`func (o *TranscodeSession) SetTranscodeHwEncoding(v string)`

SetTranscodeHwEncoding sets TranscodeHwEncoding field to given value.

### HasTranscodeHwEncoding

`func (o *TranscodeSession) HasTranscodeHwEncoding() bool`

HasTranscodeHwEncoding returns a boolean if a field has been set.

### GetContainer

`func (o *TranscodeSession) GetContainer() string`

GetContainer returns the Container field if non-nil, zero value otherwise.

### GetContainerOk

`func (o *TranscodeSession) GetContainerOk() (*string, bool)`

GetContainerOk returns a tuple with the Container field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainer

`func (o *TranscodeSession) SetContainer(v string)`

SetContainer sets Container field to given value.

### HasContainer

`func (o *TranscodeSession) HasContainer() bool`

HasContainer returns a boolean if a field has been set.

### GetAudioChannels

`func (o *TranscodeSession) GetAudioChannels() int32`

GetAudioChannels returns the AudioChannels field if non-nil, zero value otherwise.

### GetAudioChannelsOk

`func (o *TranscodeSession) GetAudioChannelsOk() (*int32, bool)`

GetAudioChannelsOk returns a tuple with the AudioChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannels

`func (o *TranscodeSession) SetAudioChannels(v int32)`

SetAudioChannels sets AudioChannels field to given value.

### HasAudioChannels

`func (o *TranscodeSession) HasAudioChannels() bool`

HasAudioChannels returns a boolean if a field has been set.

### GetWidth

`func (o *TranscodeSession) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *TranscodeSession) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *TranscodeSession) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *TranscodeSession) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetHeight

`func (o *TranscodeSession) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *TranscodeSession) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *TranscodeSession) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *TranscodeSession) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetTranscodeHwDecodingTitle

`func (o *TranscodeSession) GetTranscodeHwDecodingTitle() string`

GetTranscodeHwDecodingTitle returns the TranscodeHwDecodingTitle field if non-nil, zero value otherwise.

### GetTranscodeHwDecodingTitleOk

`func (o *TranscodeSession) GetTranscodeHwDecodingTitleOk() (*string, bool)`

GetTranscodeHwDecodingTitleOk returns a tuple with the TranscodeHwDecodingTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeHwDecodingTitle

`func (o *TranscodeSession) SetTranscodeHwDecodingTitle(v string)`

SetTranscodeHwDecodingTitle sets TranscodeHwDecodingTitle field to given value.

### HasTranscodeHwDecodingTitle

`func (o *TranscodeSession) HasTranscodeHwDecodingTitle() bool`

HasTranscodeHwDecodingTitle returns a boolean if a field has been set.

### GetTranscodeHwEncodingTitle

`func (o *TranscodeSession) GetTranscodeHwEncodingTitle() string`

GetTranscodeHwEncodingTitle returns the TranscodeHwEncodingTitle field if non-nil, zero value otherwise.

### GetTranscodeHwEncodingTitleOk

`func (o *TranscodeSession) GetTranscodeHwEncodingTitleOk() (*string, bool)`

GetTranscodeHwEncodingTitleOk returns a tuple with the TranscodeHwEncodingTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeHwEncodingTitle

`func (o *TranscodeSession) SetTranscodeHwEncodingTitle(v string)`

SetTranscodeHwEncodingTitle sets TranscodeHwEncodingTitle field to given value.

### HasTranscodeHwEncodingTitle

`func (o *TranscodeSession) HasTranscodeHwEncodingTitle() bool`

HasTranscodeHwEncodingTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


