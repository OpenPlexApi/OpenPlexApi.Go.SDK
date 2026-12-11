# DecisionStream

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Optional title for the stream (e.g., language variant). | [optional] 
**Format** | Pointer to **string** | Format of the stream (e.g., srt). | [optional] 
**Default** | Pointer to **bool** | Indicates if this stream is default. | [optional] 
**AlbumGain** | Pointer to [**StreamAlbumGain**](StreamAlbumGain.md) |  | [optional] 
**AlbumPeak** | Pointer to [**StreamAlbumPeak**](StreamAlbumPeak.md) |  | [optional] 
**AlbumRange** | Pointer to [**StreamAlbumRange**](StreamAlbumRange.md) |  | [optional] 
**AudioChannelLayout** | Pointer to **string** | Audio channel layout. | [optional] 
**BitDepth** | Pointer to **int32** | Bit depth of the video stream. | [optional] 
**Bitrate** | Pointer to **int32** | Bitrate of the stream. | [optional] 
**BitrateMode** | Pointer to [**StreamBitrateMode**](StreamBitrateMode.md) |  | [optional] 
**CanAutoSync** | Pointer to [**StreamCanAutoSync**](StreamCanAutoSync.md) |  | [optional] 
**Channels** | Pointer to **int32** | Number of audio channels (for audio streams). | [optional] 
**ChromaLocation** | Pointer to **string** | Chroma sample location. | [optional] 
**ChromaSubsampling** | Pointer to **string** | Chroma subsampling format. | [optional] 
**ClosedCaptions** | Pointer to **bool** |  | [optional] 
**Codec** | Pointer to **string** | Codec used by the stream. | [optional] 
**CodedHeight** | Pointer to **int32** | Coded video height. | [optional] 
**CodedWidth** | Pointer to **int32** | Coded video width. | [optional] 
**ColorPrimaries** | Pointer to **string** | Color primaries used. | [optional] 
**ColorRange** | Pointer to **string** | Color range (e.g., tv). | [optional] 
**ColorSpace** | Pointer to **string** | Color space. | [optional] 
**ColorTrc** | Pointer to **string** | Color transfer characteristics. | [optional] 
**DisplayTitle** | Pointer to **string** | Display title for the stream. | [optional] 
**DOVIBLCompatID** | Pointer to **int32** | Dolby Vision BL compatibility ID. | [optional] 
**DOVIBLPresent** | Pointer to **bool** | Indicates if Dolby Vision BL is present. | [optional] 
**DOVIELPresent** | Pointer to **bool** | Indicates if Dolby Vision EL is present. | [optional] 
**DOVILevel** | Pointer to **int32** | Dolby Vision level. | [optional] 
**DOVIPresent** | Pointer to **bool** | Indicates if Dolby Vision is present. | [optional] 
**DOVIProfile** | Pointer to **int32** | Dolby Vision profile. | [optional] 
**DOVIRPUPresent** | Pointer to **bool** | Indicates if Dolby Vision RPU is present. | [optional] 
**DOVIVersion** | Pointer to **string** | Dolby Vision version. | [optional] 
**Dub** | Pointer to **bool** | Indicates if the stream is a dub. | [optional] 
**EmbeddedInVideo** | Pointer to **string** |  | [optional] 
**EndRamp** | Pointer to **string** | Loudness ramp end type. | [optional] 
**ExtendedDisplayTitle** | Pointer to **string** | Extended display title for the stream. | [optional] 
**Forced** | Pointer to **bool** |  | [optional] 
**FrameRate** | Pointer to **float32** | Frame rate of the stream. | [optional] 
**Gain** | Pointer to [**StreamGain**](StreamGain.md) |  | [optional] 
**HasScalingMatrix** | Pointer to **bool** |  | [optional] 
**HeaderCompression** | Pointer to **bool** | Indicates whether header compression is enabled. | [optional] 
**HearingImpaired** | Pointer to **bool** | Indicates if the stream is for the hearing impaired. | [optional] 
**Height** | Pointer to **int32** | Height of the video stream. | [optional] 
**Index** | Pointer to **int32** | Index of the stream. | [optional] 
**Language** | Pointer to **string** | Language of the stream. | [optional] 
**LanguageCode** | Pointer to **string** | ISO language code. | [optional] 
**Key** | Pointer to **string** | Key to access this stream part. | [optional] 
**LanguageTag** | Pointer to **string** | Language tag (e.g., en). | [optional] 
**Level** | Pointer to **int32** | Video level. | [optional] 
**Loudness** | Pointer to [**StreamLoudness**](StreamLoudness.md) |  | [optional] 
**Lra** | Pointer to [**StreamLra**](StreamLra.md) |  | [optional] 
**MinLines** | Pointer to [**StreamMinLines**](StreamMinLines.md) |  | [optional] 
**Original** | Pointer to **bool** | Indicates if this is the original stream. | [optional] 
**Peak** | Pointer to [**StreamPeak**](StreamPeak.md) |  | [optional] 
**PerfectMatch** | Pointer to [**StreamPerfectMatch**](StreamPerfectMatch.md) |  | [optional] 
**Profile** | Pointer to **string** | Video profile. | [optional] 
**Provider** | Pointer to **string** | Lyric or subtitle provider name. | [optional] 
**ProviderTitle** | Pointer to **string** | Subtitle provider display name. | [optional] 
**RefFrames** | Pointer to **int32** | Number of reference frames. | [optional] 
**SamplingRate** | Pointer to **int32** | Sampling rate for the audio stream. | [optional] 
**ScanType** | Pointer to **string** |  | [optional] 
**Score** | Pointer to [**StreamScore**](StreamScore.md) |  | [optional] 
**Selected** | Pointer to **bool** | Indicates if this stream is selected (applicable for audio streams). | [optional] 
**SourceKey** | Pointer to **string** | Source identifier for the subtitle. | [optional] 
**StartRamp** | Pointer to **string** | Loudness ramp start type. | [optional] 
**StreamIdentifier** | Pointer to [**StreamStreamIdentifier**](StreamStreamIdentifier.md) |  | [optional] 
**StreamType** | Pointer to **int32** | Stream type:   - VIDEO &#x3D; 1 (Video stream)   - AUDIO &#x3D; 2 (Audio stream)   - SUBTITLE &#x3D; 3 (Subtitle stream)   - LYRICS &#x3D; 4 (Lyrics stream) | [optional] 
**Timed** | Pointer to [**StreamTimed**](StreamTimed.md) |  | [optional] 
**Transient** | Pointer to [**StreamTransient**](StreamTransient.md) |  | [optional] 
**UserID** | Pointer to [**StreamUserID**](StreamUserID.md) |  | [optional] 
**VisualImpaired** | Pointer to **bool** | Whether this audio track is an audio description track. | [optional] 
**Width** | Pointer to **int32** | Width of the video stream. | [optional] 
**Id** | **int32** | Unique stream identifier. | 
**CanNormalizeLoudness** | Pointer to **bool** | For audio streams, true means PMS can attempt loudness normalization. Documented by the official PMS API 1.2.5 stream schema; presence is not guaranteed for every stream or projection. | [optional] 
**Decision** | Pointer to [**StreamDecision**](StreamDecision.md) |  | [optional] 
**Location** | Pointer to [**StreamLocation**](StreamLocation.md) |  | [optional] 

## Methods

### NewDecisionStream

`func NewDecisionStream(id int32, ) *DecisionStream`

NewDecisionStream instantiates a new DecisionStream object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDecisionStreamWithDefaults

`func NewDecisionStreamWithDefaults() *DecisionStream`

NewDecisionStreamWithDefaults instantiates a new DecisionStream object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *DecisionStream) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *DecisionStream) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *DecisionStream) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *DecisionStream) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetFormat

`func (o *DecisionStream) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *DecisionStream) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *DecisionStream) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *DecisionStream) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetDefault

`func (o *DecisionStream) GetDefault() bool`

GetDefault returns the Default field if non-nil, zero value otherwise.

### GetDefaultOk

`func (o *DecisionStream) GetDefaultOk() (*bool, bool)`

GetDefaultOk returns a tuple with the Default field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefault

`func (o *DecisionStream) SetDefault(v bool)`

SetDefault sets Default field to given value.

### HasDefault

`func (o *DecisionStream) HasDefault() bool`

HasDefault returns a boolean if a field has been set.

### GetAlbumGain

`func (o *DecisionStream) GetAlbumGain() StreamAlbumGain`

GetAlbumGain returns the AlbumGain field if non-nil, zero value otherwise.

### GetAlbumGainOk

`func (o *DecisionStream) GetAlbumGainOk() (*StreamAlbumGain, bool)`

GetAlbumGainOk returns a tuple with the AlbumGain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumGain

`func (o *DecisionStream) SetAlbumGain(v StreamAlbumGain)`

SetAlbumGain sets AlbumGain field to given value.

### HasAlbumGain

`func (o *DecisionStream) HasAlbumGain() bool`

HasAlbumGain returns a boolean if a field has been set.

### GetAlbumPeak

`func (o *DecisionStream) GetAlbumPeak() StreamAlbumPeak`

GetAlbumPeak returns the AlbumPeak field if non-nil, zero value otherwise.

### GetAlbumPeakOk

`func (o *DecisionStream) GetAlbumPeakOk() (*StreamAlbumPeak, bool)`

GetAlbumPeakOk returns a tuple with the AlbumPeak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumPeak

`func (o *DecisionStream) SetAlbumPeak(v StreamAlbumPeak)`

SetAlbumPeak sets AlbumPeak field to given value.

### HasAlbumPeak

`func (o *DecisionStream) HasAlbumPeak() bool`

HasAlbumPeak returns a boolean if a field has been set.

### GetAlbumRange

`func (o *DecisionStream) GetAlbumRange() StreamAlbumRange`

GetAlbumRange returns the AlbumRange field if non-nil, zero value otherwise.

### GetAlbumRangeOk

`func (o *DecisionStream) GetAlbumRangeOk() (*StreamAlbumRange, bool)`

GetAlbumRangeOk returns a tuple with the AlbumRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumRange

`func (o *DecisionStream) SetAlbumRange(v StreamAlbumRange)`

SetAlbumRange sets AlbumRange field to given value.

### HasAlbumRange

`func (o *DecisionStream) HasAlbumRange() bool`

HasAlbumRange returns a boolean if a field has been set.

### GetAudioChannelLayout

`func (o *DecisionStream) GetAudioChannelLayout() string`

GetAudioChannelLayout returns the AudioChannelLayout field if non-nil, zero value otherwise.

### GetAudioChannelLayoutOk

`func (o *DecisionStream) GetAudioChannelLayoutOk() (*string, bool)`

GetAudioChannelLayoutOk returns a tuple with the AudioChannelLayout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannelLayout

`func (o *DecisionStream) SetAudioChannelLayout(v string)`

SetAudioChannelLayout sets AudioChannelLayout field to given value.

### HasAudioChannelLayout

`func (o *DecisionStream) HasAudioChannelLayout() bool`

HasAudioChannelLayout returns a boolean if a field has been set.

### GetBitDepth

`func (o *DecisionStream) GetBitDepth() int32`

GetBitDepth returns the BitDepth field if non-nil, zero value otherwise.

### GetBitDepthOk

`func (o *DecisionStream) GetBitDepthOk() (*int32, bool)`

GetBitDepthOk returns a tuple with the BitDepth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitDepth

`func (o *DecisionStream) SetBitDepth(v int32)`

SetBitDepth sets BitDepth field to given value.

### HasBitDepth

`func (o *DecisionStream) HasBitDepth() bool`

HasBitDepth returns a boolean if a field has been set.

### GetBitrate

`func (o *DecisionStream) GetBitrate() int32`

GetBitrate returns the Bitrate field if non-nil, zero value otherwise.

### GetBitrateOk

`func (o *DecisionStream) GetBitrateOk() (*int32, bool)`

GetBitrateOk returns a tuple with the Bitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrate

`func (o *DecisionStream) SetBitrate(v int32)`

SetBitrate sets Bitrate field to given value.

### HasBitrate

`func (o *DecisionStream) HasBitrate() bool`

HasBitrate returns a boolean if a field has been set.

### GetBitrateMode

`func (o *DecisionStream) GetBitrateMode() StreamBitrateMode`

GetBitrateMode returns the BitrateMode field if non-nil, zero value otherwise.

### GetBitrateModeOk

`func (o *DecisionStream) GetBitrateModeOk() (*StreamBitrateMode, bool)`

GetBitrateModeOk returns a tuple with the BitrateMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrateMode

`func (o *DecisionStream) SetBitrateMode(v StreamBitrateMode)`

SetBitrateMode sets BitrateMode field to given value.

### HasBitrateMode

`func (o *DecisionStream) HasBitrateMode() bool`

HasBitrateMode returns a boolean if a field has been set.

### GetCanAutoSync

`func (o *DecisionStream) GetCanAutoSync() StreamCanAutoSync`

GetCanAutoSync returns the CanAutoSync field if non-nil, zero value otherwise.

### GetCanAutoSyncOk

`func (o *DecisionStream) GetCanAutoSyncOk() (*StreamCanAutoSync, bool)`

GetCanAutoSyncOk returns a tuple with the CanAutoSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanAutoSync

`func (o *DecisionStream) SetCanAutoSync(v StreamCanAutoSync)`

SetCanAutoSync sets CanAutoSync field to given value.

### HasCanAutoSync

`func (o *DecisionStream) HasCanAutoSync() bool`

HasCanAutoSync returns a boolean if a field has been set.

### GetChannels

`func (o *DecisionStream) GetChannels() int32`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *DecisionStream) GetChannelsOk() (*int32, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *DecisionStream) SetChannels(v int32)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *DecisionStream) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetChromaLocation

`func (o *DecisionStream) GetChromaLocation() string`

GetChromaLocation returns the ChromaLocation field if non-nil, zero value otherwise.

### GetChromaLocationOk

`func (o *DecisionStream) GetChromaLocationOk() (*string, bool)`

GetChromaLocationOk returns a tuple with the ChromaLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromaLocation

`func (o *DecisionStream) SetChromaLocation(v string)`

SetChromaLocation sets ChromaLocation field to given value.

### HasChromaLocation

`func (o *DecisionStream) HasChromaLocation() bool`

HasChromaLocation returns a boolean if a field has been set.

### GetChromaSubsampling

`func (o *DecisionStream) GetChromaSubsampling() string`

GetChromaSubsampling returns the ChromaSubsampling field if non-nil, zero value otherwise.

### GetChromaSubsamplingOk

`func (o *DecisionStream) GetChromaSubsamplingOk() (*string, bool)`

GetChromaSubsamplingOk returns a tuple with the ChromaSubsampling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromaSubsampling

`func (o *DecisionStream) SetChromaSubsampling(v string)`

SetChromaSubsampling sets ChromaSubsampling field to given value.

### HasChromaSubsampling

`func (o *DecisionStream) HasChromaSubsampling() bool`

HasChromaSubsampling returns a boolean if a field has been set.

### GetClosedCaptions

`func (o *DecisionStream) GetClosedCaptions() bool`

GetClosedCaptions returns the ClosedCaptions field if non-nil, zero value otherwise.

### GetClosedCaptionsOk

`func (o *DecisionStream) GetClosedCaptionsOk() (*bool, bool)`

GetClosedCaptionsOk returns a tuple with the ClosedCaptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedCaptions

`func (o *DecisionStream) SetClosedCaptions(v bool)`

SetClosedCaptions sets ClosedCaptions field to given value.

### HasClosedCaptions

`func (o *DecisionStream) HasClosedCaptions() bool`

HasClosedCaptions returns a boolean if a field has been set.

### GetCodec

`func (o *DecisionStream) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *DecisionStream) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *DecisionStream) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *DecisionStream) HasCodec() bool`

HasCodec returns a boolean if a field has been set.

### GetCodedHeight

`func (o *DecisionStream) GetCodedHeight() int32`

GetCodedHeight returns the CodedHeight field if non-nil, zero value otherwise.

### GetCodedHeightOk

`func (o *DecisionStream) GetCodedHeightOk() (*int32, bool)`

GetCodedHeightOk returns a tuple with the CodedHeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodedHeight

`func (o *DecisionStream) SetCodedHeight(v int32)`

SetCodedHeight sets CodedHeight field to given value.

### HasCodedHeight

`func (o *DecisionStream) HasCodedHeight() bool`

HasCodedHeight returns a boolean if a field has been set.

### GetCodedWidth

`func (o *DecisionStream) GetCodedWidth() int32`

GetCodedWidth returns the CodedWidth field if non-nil, zero value otherwise.

### GetCodedWidthOk

`func (o *DecisionStream) GetCodedWidthOk() (*int32, bool)`

GetCodedWidthOk returns a tuple with the CodedWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodedWidth

`func (o *DecisionStream) SetCodedWidth(v int32)`

SetCodedWidth sets CodedWidth field to given value.

### HasCodedWidth

`func (o *DecisionStream) HasCodedWidth() bool`

HasCodedWidth returns a boolean if a field has been set.

### GetColorPrimaries

`func (o *DecisionStream) GetColorPrimaries() string`

GetColorPrimaries returns the ColorPrimaries field if non-nil, zero value otherwise.

### GetColorPrimariesOk

`func (o *DecisionStream) GetColorPrimariesOk() (*string, bool)`

GetColorPrimariesOk returns a tuple with the ColorPrimaries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorPrimaries

`func (o *DecisionStream) SetColorPrimaries(v string)`

SetColorPrimaries sets ColorPrimaries field to given value.

### HasColorPrimaries

`func (o *DecisionStream) HasColorPrimaries() bool`

HasColorPrimaries returns a boolean if a field has been set.

### GetColorRange

`func (o *DecisionStream) GetColorRange() string`

GetColorRange returns the ColorRange field if non-nil, zero value otherwise.

### GetColorRangeOk

`func (o *DecisionStream) GetColorRangeOk() (*string, bool)`

GetColorRangeOk returns a tuple with the ColorRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorRange

`func (o *DecisionStream) SetColorRange(v string)`

SetColorRange sets ColorRange field to given value.

### HasColorRange

`func (o *DecisionStream) HasColorRange() bool`

HasColorRange returns a boolean if a field has been set.

### GetColorSpace

`func (o *DecisionStream) GetColorSpace() string`

GetColorSpace returns the ColorSpace field if non-nil, zero value otherwise.

### GetColorSpaceOk

`func (o *DecisionStream) GetColorSpaceOk() (*string, bool)`

GetColorSpaceOk returns a tuple with the ColorSpace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorSpace

`func (o *DecisionStream) SetColorSpace(v string)`

SetColorSpace sets ColorSpace field to given value.

### HasColorSpace

`func (o *DecisionStream) HasColorSpace() bool`

HasColorSpace returns a boolean if a field has been set.

### GetColorTrc

`func (o *DecisionStream) GetColorTrc() string`

GetColorTrc returns the ColorTrc field if non-nil, zero value otherwise.

### GetColorTrcOk

`func (o *DecisionStream) GetColorTrcOk() (*string, bool)`

GetColorTrcOk returns a tuple with the ColorTrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorTrc

`func (o *DecisionStream) SetColorTrc(v string)`

SetColorTrc sets ColorTrc field to given value.

### HasColorTrc

`func (o *DecisionStream) HasColorTrc() bool`

HasColorTrc returns a boolean if a field has been set.

### GetDisplayTitle

`func (o *DecisionStream) GetDisplayTitle() string`

GetDisplayTitle returns the DisplayTitle field if non-nil, zero value otherwise.

### GetDisplayTitleOk

`func (o *DecisionStream) GetDisplayTitleOk() (*string, bool)`

GetDisplayTitleOk returns a tuple with the DisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTitle

`func (o *DecisionStream) SetDisplayTitle(v string)`

SetDisplayTitle sets DisplayTitle field to given value.

### HasDisplayTitle

`func (o *DecisionStream) HasDisplayTitle() bool`

HasDisplayTitle returns a boolean if a field has been set.

### GetDOVIBLCompatID

`func (o *DecisionStream) GetDOVIBLCompatID() int32`

GetDOVIBLCompatID returns the DOVIBLCompatID field if non-nil, zero value otherwise.

### GetDOVIBLCompatIDOk

`func (o *DecisionStream) GetDOVIBLCompatIDOk() (*int32, bool)`

GetDOVIBLCompatIDOk returns a tuple with the DOVIBLCompatID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIBLCompatID

`func (o *DecisionStream) SetDOVIBLCompatID(v int32)`

SetDOVIBLCompatID sets DOVIBLCompatID field to given value.

### HasDOVIBLCompatID

`func (o *DecisionStream) HasDOVIBLCompatID() bool`

HasDOVIBLCompatID returns a boolean if a field has been set.

### GetDOVIBLPresent

`func (o *DecisionStream) GetDOVIBLPresent() bool`

GetDOVIBLPresent returns the DOVIBLPresent field if non-nil, zero value otherwise.

### GetDOVIBLPresentOk

`func (o *DecisionStream) GetDOVIBLPresentOk() (*bool, bool)`

GetDOVIBLPresentOk returns a tuple with the DOVIBLPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIBLPresent

`func (o *DecisionStream) SetDOVIBLPresent(v bool)`

SetDOVIBLPresent sets DOVIBLPresent field to given value.

### HasDOVIBLPresent

`func (o *DecisionStream) HasDOVIBLPresent() bool`

HasDOVIBLPresent returns a boolean if a field has been set.

### GetDOVIELPresent

`func (o *DecisionStream) GetDOVIELPresent() bool`

GetDOVIELPresent returns the DOVIELPresent field if non-nil, zero value otherwise.

### GetDOVIELPresentOk

`func (o *DecisionStream) GetDOVIELPresentOk() (*bool, bool)`

GetDOVIELPresentOk returns a tuple with the DOVIELPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIELPresent

`func (o *DecisionStream) SetDOVIELPresent(v bool)`

SetDOVIELPresent sets DOVIELPresent field to given value.

### HasDOVIELPresent

`func (o *DecisionStream) HasDOVIELPresent() bool`

HasDOVIELPresent returns a boolean if a field has been set.

### GetDOVILevel

`func (o *DecisionStream) GetDOVILevel() int32`

GetDOVILevel returns the DOVILevel field if non-nil, zero value otherwise.

### GetDOVILevelOk

`func (o *DecisionStream) GetDOVILevelOk() (*int32, bool)`

GetDOVILevelOk returns a tuple with the DOVILevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVILevel

`func (o *DecisionStream) SetDOVILevel(v int32)`

SetDOVILevel sets DOVILevel field to given value.

### HasDOVILevel

`func (o *DecisionStream) HasDOVILevel() bool`

HasDOVILevel returns a boolean if a field has been set.

### GetDOVIPresent

`func (o *DecisionStream) GetDOVIPresent() bool`

GetDOVIPresent returns the DOVIPresent field if non-nil, zero value otherwise.

### GetDOVIPresentOk

`func (o *DecisionStream) GetDOVIPresentOk() (*bool, bool)`

GetDOVIPresentOk returns a tuple with the DOVIPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIPresent

`func (o *DecisionStream) SetDOVIPresent(v bool)`

SetDOVIPresent sets DOVIPresent field to given value.

### HasDOVIPresent

`func (o *DecisionStream) HasDOVIPresent() bool`

HasDOVIPresent returns a boolean if a field has been set.

### GetDOVIProfile

`func (o *DecisionStream) GetDOVIProfile() int32`

GetDOVIProfile returns the DOVIProfile field if non-nil, zero value otherwise.

### GetDOVIProfileOk

`func (o *DecisionStream) GetDOVIProfileOk() (*int32, bool)`

GetDOVIProfileOk returns a tuple with the DOVIProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIProfile

`func (o *DecisionStream) SetDOVIProfile(v int32)`

SetDOVIProfile sets DOVIProfile field to given value.

### HasDOVIProfile

`func (o *DecisionStream) HasDOVIProfile() bool`

HasDOVIProfile returns a boolean if a field has been set.

### GetDOVIRPUPresent

`func (o *DecisionStream) GetDOVIRPUPresent() bool`

GetDOVIRPUPresent returns the DOVIRPUPresent field if non-nil, zero value otherwise.

### GetDOVIRPUPresentOk

`func (o *DecisionStream) GetDOVIRPUPresentOk() (*bool, bool)`

GetDOVIRPUPresentOk returns a tuple with the DOVIRPUPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIRPUPresent

`func (o *DecisionStream) SetDOVIRPUPresent(v bool)`

SetDOVIRPUPresent sets DOVIRPUPresent field to given value.

### HasDOVIRPUPresent

`func (o *DecisionStream) HasDOVIRPUPresent() bool`

HasDOVIRPUPresent returns a boolean if a field has been set.

### GetDOVIVersion

`func (o *DecisionStream) GetDOVIVersion() string`

GetDOVIVersion returns the DOVIVersion field if non-nil, zero value otherwise.

### GetDOVIVersionOk

`func (o *DecisionStream) GetDOVIVersionOk() (*string, bool)`

GetDOVIVersionOk returns a tuple with the DOVIVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIVersion

`func (o *DecisionStream) SetDOVIVersion(v string)`

SetDOVIVersion sets DOVIVersion field to given value.

### HasDOVIVersion

`func (o *DecisionStream) HasDOVIVersion() bool`

HasDOVIVersion returns a boolean if a field has been set.

### GetDub

`func (o *DecisionStream) GetDub() bool`

GetDub returns the Dub field if non-nil, zero value otherwise.

### GetDubOk

`func (o *DecisionStream) GetDubOk() (*bool, bool)`

GetDubOk returns a tuple with the Dub field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDub

`func (o *DecisionStream) SetDub(v bool)`

SetDub sets Dub field to given value.

### HasDub

`func (o *DecisionStream) HasDub() bool`

HasDub returns a boolean if a field has been set.

### GetEmbeddedInVideo

`func (o *DecisionStream) GetEmbeddedInVideo() string`

GetEmbeddedInVideo returns the EmbeddedInVideo field if non-nil, zero value otherwise.

### GetEmbeddedInVideoOk

`func (o *DecisionStream) GetEmbeddedInVideoOk() (*string, bool)`

GetEmbeddedInVideoOk returns a tuple with the EmbeddedInVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddedInVideo

`func (o *DecisionStream) SetEmbeddedInVideo(v string)`

SetEmbeddedInVideo sets EmbeddedInVideo field to given value.

### HasEmbeddedInVideo

`func (o *DecisionStream) HasEmbeddedInVideo() bool`

HasEmbeddedInVideo returns a boolean if a field has been set.

### GetEndRamp

`func (o *DecisionStream) GetEndRamp() string`

GetEndRamp returns the EndRamp field if non-nil, zero value otherwise.

### GetEndRampOk

`func (o *DecisionStream) GetEndRampOk() (*string, bool)`

GetEndRampOk returns a tuple with the EndRamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRamp

`func (o *DecisionStream) SetEndRamp(v string)`

SetEndRamp sets EndRamp field to given value.

### HasEndRamp

`func (o *DecisionStream) HasEndRamp() bool`

HasEndRamp returns a boolean if a field has been set.

### GetExtendedDisplayTitle

`func (o *DecisionStream) GetExtendedDisplayTitle() string`

GetExtendedDisplayTitle returns the ExtendedDisplayTitle field if non-nil, zero value otherwise.

### GetExtendedDisplayTitleOk

`func (o *DecisionStream) GetExtendedDisplayTitleOk() (*string, bool)`

GetExtendedDisplayTitleOk returns a tuple with the ExtendedDisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendedDisplayTitle

`func (o *DecisionStream) SetExtendedDisplayTitle(v string)`

SetExtendedDisplayTitle sets ExtendedDisplayTitle field to given value.

### HasExtendedDisplayTitle

`func (o *DecisionStream) HasExtendedDisplayTitle() bool`

HasExtendedDisplayTitle returns a boolean if a field has been set.

### GetForced

`func (o *DecisionStream) GetForced() bool`

GetForced returns the Forced field if non-nil, zero value otherwise.

### GetForcedOk

`func (o *DecisionStream) GetForcedOk() (*bool, bool)`

GetForcedOk returns a tuple with the Forced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForced

`func (o *DecisionStream) SetForced(v bool)`

SetForced sets Forced field to given value.

### HasForced

`func (o *DecisionStream) HasForced() bool`

HasForced returns a boolean if a field has been set.

### GetFrameRate

`func (o *DecisionStream) GetFrameRate() float32`

GetFrameRate returns the FrameRate field if non-nil, zero value otherwise.

### GetFrameRateOk

`func (o *DecisionStream) GetFrameRateOk() (*float32, bool)`

GetFrameRateOk returns a tuple with the FrameRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrameRate

`func (o *DecisionStream) SetFrameRate(v float32)`

SetFrameRate sets FrameRate field to given value.

### HasFrameRate

`func (o *DecisionStream) HasFrameRate() bool`

HasFrameRate returns a boolean if a field has been set.

### GetGain

`func (o *DecisionStream) GetGain() StreamGain`

GetGain returns the Gain field if non-nil, zero value otherwise.

### GetGainOk

`func (o *DecisionStream) GetGainOk() (*StreamGain, bool)`

GetGainOk returns a tuple with the Gain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGain

`func (o *DecisionStream) SetGain(v StreamGain)`

SetGain sets Gain field to given value.

### HasGain

`func (o *DecisionStream) HasGain() bool`

HasGain returns a boolean if a field has been set.

### GetHasScalingMatrix

`func (o *DecisionStream) GetHasScalingMatrix() bool`

GetHasScalingMatrix returns the HasScalingMatrix field if non-nil, zero value otherwise.

### GetHasScalingMatrixOk

`func (o *DecisionStream) GetHasScalingMatrixOk() (*bool, bool)`

GetHasScalingMatrixOk returns a tuple with the HasScalingMatrix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasScalingMatrix

`func (o *DecisionStream) SetHasScalingMatrix(v bool)`

SetHasScalingMatrix sets HasScalingMatrix field to given value.

### HasHasScalingMatrix

`func (o *DecisionStream) HasHasScalingMatrix() bool`

HasHasScalingMatrix returns a boolean if a field has been set.

### GetHeaderCompression

`func (o *DecisionStream) GetHeaderCompression() bool`

GetHeaderCompression returns the HeaderCompression field if non-nil, zero value otherwise.

### GetHeaderCompressionOk

`func (o *DecisionStream) GetHeaderCompressionOk() (*bool, bool)`

GetHeaderCompressionOk returns a tuple with the HeaderCompression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderCompression

`func (o *DecisionStream) SetHeaderCompression(v bool)`

SetHeaderCompression sets HeaderCompression field to given value.

### HasHeaderCompression

`func (o *DecisionStream) HasHeaderCompression() bool`

HasHeaderCompression returns a boolean if a field has been set.

### GetHearingImpaired

`func (o *DecisionStream) GetHearingImpaired() bool`

GetHearingImpaired returns the HearingImpaired field if non-nil, zero value otherwise.

### GetHearingImpairedOk

`func (o *DecisionStream) GetHearingImpairedOk() (*bool, bool)`

GetHearingImpairedOk returns a tuple with the HearingImpaired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHearingImpaired

`func (o *DecisionStream) SetHearingImpaired(v bool)`

SetHearingImpaired sets HearingImpaired field to given value.

### HasHearingImpaired

`func (o *DecisionStream) HasHearingImpaired() bool`

HasHearingImpaired returns a boolean if a field has been set.

### GetHeight

`func (o *DecisionStream) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *DecisionStream) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *DecisionStream) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *DecisionStream) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetIndex

`func (o *DecisionStream) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *DecisionStream) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *DecisionStream) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *DecisionStream) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetLanguage

`func (o *DecisionStream) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *DecisionStream) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *DecisionStream) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *DecisionStream) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetLanguageCode

`func (o *DecisionStream) GetLanguageCode() string`

GetLanguageCode returns the LanguageCode field if non-nil, zero value otherwise.

### GetLanguageCodeOk

`func (o *DecisionStream) GetLanguageCodeOk() (*string, bool)`

GetLanguageCodeOk returns a tuple with the LanguageCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageCode

`func (o *DecisionStream) SetLanguageCode(v string)`

SetLanguageCode sets LanguageCode field to given value.

### HasLanguageCode

`func (o *DecisionStream) HasLanguageCode() bool`

HasLanguageCode returns a boolean if a field has been set.

### GetKey

`func (o *DecisionStream) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DecisionStream) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DecisionStream) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *DecisionStream) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageTag

`func (o *DecisionStream) GetLanguageTag() string`

GetLanguageTag returns the LanguageTag field if non-nil, zero value otherwise.

### GetLanguageTagOk

`func (o *DecisionStream) GetLanguageTagOk() (*string, bool)`

GetLanguageTagOk returns a tuple with the LanguageTag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageTag

`func (o *DecisionStream) SetLanguageTag(v string)`

SetLanguageTag sets LanguageTag field to given value.

### HasLanguageTag

`func (o *DecisionStream) HasLanguageTag() bool`

HasLanguageTag returns a boolean if a field has been set.

### GetLevel

`func (o *DecisionStream) GetLevel() int32`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *DecisionStream) GetLevelOk() (*int32, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *DecisionStream) SetLevel(v int32)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *DecisionStream) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetLoudness

`func (o *DecisionStream) GetLoudness() StreamLoudness`

GetLoudness returns the Loudness field if non-nil, zero value otherwise.

### GetLoudnessOk

`func (o *DecisionStream) GetLoudnessOk() (*StreamLoudness, bool)`

GetLoudnessOk returns a tuple with the Loudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoudness

`func (o *DecisionStream) SetLoudness(v StreamLoudness)`

SetLoudness sets Loudness field to given value.

### HasLoudness

`func (o *DecisionStream) HasLoudness() bool`

HasLoudness returns a boolean if a field has been set.

### GetLra

`func (o *DecisionStream) GetLra() StreamLra`

GetLra returns the Lra field if non-nil, zero value otherwise.

### GetLraOk

`func (o *DecisionStream) GetLraOk() (*StreamLra, bool)`

GetLraOk returns a tuple with the Lra field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLra

`func (o *DecisionStream) SetLra(v StreamLra)`

SetLra sets Lra field to given value.

### HasLra

`func (o *DecisionStream) HasLra() bool`

HasLra returns a boolean if a field has been set.

### GetMinLines

`func (o *DecisionStream) GetMinLines() StreamMinLines`

GetMinLines returns the MinLines field if non-nil, zero value otherwise.

### GetMinLinesOk

`func (o *DecisionStream) GetMinLinesOk() (*StreamMinLines, bool)`

GetMinLinesOk returns a tuple with the MinLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLines

`func (o *DecisionStream) SetMinLines(v StreamMinLines)`

SetMinLines sets MinLines field to given value.

### HasMinLines

`func (o *DecisionStream) HasMinLines() bool`

HasMinLines returns a boolean if a field has been set.

### GetOriginal

`func (o *DecisionStream) GetOriginal() bool`

GetOriginal returns the Original field if non-nil, zero value otherwise.

### GetOriginalOk

`func (o *DecisionStream) GetOriginalOk() (*bool, bool)`

GetOriginalOk returns a tuple with the Original field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginal

`func (o *DecisionStream) SetOriginal(v bool)`

SetOriginal sets Original field to given value.

### HasOriginal

`func (o *DecisionStream) HasOriginal() bool`

HasOriginal returns a boolean if a field has been set.

### GetPeak

`func (o *DecisionStream) GetPeak() StreamPeak`

GetPeak returns the Peak field if non-nil, zero value otherwise.

### GetPeakOk

`func (o *DecisionStream) GetPeakOk() (*StreamPeak, bool)`

GetPeakOk returns a tuple with the Peak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeak

`func (o *DecisionStream) SetPeak(v StreamPeak)`

SetPeak sets Peak field to given value.

### HasPeak

`func (o *DecisionStream) HasPeak() bool`

HasPeak returns a boolean if a field has been set.

### GetPerfectMatch

`func (o *DecisionStream) GetPerfectMatch() StreamPerfectMatch`

GetPerfectMatch returns the PerfectMatch field if non-nil, zero value otherwise.

### GetPerfectMatchOk

`func (o *DecisionStream) GetPerfectMatchOk() (*StreamPerfectMatch, bool)`

GetPerfectMatchOk returns a tuple with the PerfectMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerfectMatch

`func (o *DecisionStream) SetPerfectMatch(v StreamPerfectMatch)`

SetPerfectMatch sets PerfectMatch field to given value.

### HasPerfectMatch

`func (o *DecisionStream) HasPerfectMatch() bool`

HasPerfectMatch returns a boolean if a field has been set.

### GetProfile

`func (o *DecisionStream) GetProfile() string`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *DecisionStream) GetProfileOk() (*string, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *DecisionStream) SetProfile(v string)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *DecisionStream) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetProvider

`func (o *DecisionStream) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *DecisionStream) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *DecisionStream) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *DecisionStream) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetProviderTitle

`func (o *DecisionStream) GetProviderTitle() string`

GetProviderTitle returns the ProviderTitle field if non-nil, zero value otherwise.

### GetProviderTitleOk

`func (o *DecisionStream) GetProviderTitleOk() (*string, bool)`

GetProviderTitleOk returns a tuple with the ProviderTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderTitle

`func (o *DecisionStream) SetProviderTitle(v string)`

SetProviderTitle sets ProviderTitle field to given value.

### HasProviderTitle

`func (o *DecisionStream) HasProviderTitle() bool`

HasProviderTitle returns a boolean if a field has been set.

### GetRefFrames

`func (o *DecisionStream) GetRefFrames() int32`

GetRefFrames returns the RefFrames field if non-nil, zero value otherwise.

### GetRefFramesOk

`func (o *DecisionStream) GetRefFramesOk() (*int32, bool)`

GetRefFramesOk returns a tuple with the RefFrames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefFrames

`func (o *DecisionStream) SetRefFrames(v int32)`

SetRefFrames sets RefFrames field to given value.

### HasRefFrames

`func (o *DecisionStream) HasRefFrames() bool`

HasRefFrames returns a boolean if a field has been set.

### GetSamplingRate

`func (o *DecisionStream) GetSamplingRate() int32`

GetSamplingRate returns the SamplingRate field if non-nil, zero value otherwise.

### GetSamplingRateOk

`func (o *DecisionStream) GetSamplingRateOk() (*int32, bool)`

GetSamplingRateOk returns a tuple with the SamplingRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamplingRate

`func (o *DecisionStream) SetSamplingRate(v int32)`

SetSamplingRate sets SamplingRate field to given value.

### HasSamplingRate

`func (o *DecisionStream) HasSamplingRate() bool`

HasSamplingRate returns a boolean if a field has been set.

### GetScanType

`func (o *DecisionStream) GetScanType() string`

GetScanType returns the ScanType field if non-nil, zero value otherwise.

### GetScanTypeOk

`func (o *DecisionStream) GetScanTypeOk() (*string, bool)`

GetScanTypeOk returns a tuple with the ScanType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanType

`func (o *DecisionStream) SetScanType(v string)`

SetScanType sets ScanType field to given value.

### HasScanType

`func (o *DecisionStream) HasScanType() bool`

HasScanType returns a boolean if a field has been set.

### GetScore

`func (o *DecisionStream) GetScore() StreamScore`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *DecisionStream) GetScoreOk() (*StreamScore, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *DecisionStream) SetScore(v StreamScore)`

SetScore sets Score field to given value.

### HasScore

`func (o *DecisionStream) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetSelected

`func (o *DecisionStream) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *DecisionStream) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *DecisionStream) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *DecisionStream) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetSourceKey

`func (o *DecisionStream) GetSourceKey() string`

GetSourceKey returns the SourceKey field if non-nil, zero value otherwise.

### GetSourceKeyOk

`func (o *DecisionStream) GetSourceKeyOk() (*string, bool)`

GetSourceKeyOk returns a tuple with the SourceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceKey

`func (o *DecisionStream) SetSourceKey(v string)`

SetSourceKey sets SourceKey field to given value.

### HasSourceKey

`func (o *DecisionStream) HasSourceKey() bool`

HasSourceKey returns a boolean if a field has been set.

### GetStartRamp

`func (o *DecisionStream) GetStartRamp() string`

GetStartRamp returns the StartRamp field if non-nil, zero value otherwise.

### GetStartRampOk

`func (o *DecisionStream) GetStartRampOk() (*string, bool)`

GetStartRampOk returns a tuple with the StartRamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRamp

`func (o *DecisionStream) SetStartRamp(v string)`

SetStartRamp sets StartRamp field to given value.

### HasStartRamp

`func (o *DecisionStream) HasStartRamp() bool`

HasStartRamp returns a boolean if a field has been set.

### GetStreamIdentifier

`func (o *DecisionStream) GetStreamIdentifier() StreamStreamIdentifier`

GetStreamIdentifier returns the StreamIdentifier field if non-nil, zero value otherwise.

### GetStreamIdentifierOk

`func (o *DecisionStream) GetStreamIdentifierOk() (*StreamStreamIdentifier, bool)`

GetStreamIdentifierOk returns a tuple with the StreamIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamIdentifier

`func (o *DecisionStream) SetStreamIdentifier(v StreamStreamIdentifier)`

SetStreamIdentifier sets StreamIdentifier field to given value.

### HasStreamIdentifier

`func (o *DecisionStream) HasStreamIdentifier() bool`

HasStreamIdentifier returns a boolean if a field has been set.

### GetStreamType

`func (o *DecisionStream) GetStreamType() int32`

GetStreamType returns the StreamType field if non-nil, zero value otherwise.

### GetStreamTypeOk

`func (o *DecisionStream) GetStreamTypeOk() (*int32, bool)`

GetStreamTypeOk returns a tuple with the StreamType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamType

`func (o *DecisionStream) SetStreamType(v int32)`

SetStreamType sets StreamType field to given value.

### HasStreamType

`func (o *DecisionStream) HasStreamType() bool`

HasStreamType returns a boolean if a field has been set.

### GetTimed

`func (o *DecisionStream) GetTimed() StreamTimed`

GetTimed returns the Timed field if non-nil, zero value otherwise.

### GetTimedOk

`func (o *DecisionStream) GetTimedOk() (*StreamTimed, bool)`

GetTimedOk returns a tuple with the Timed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimed

`func (o *DecisionStream) SetTimed(v StreamTimed)`

SetTimed sets Timed field to given value.

### HasTimed

`func (o *DecisionStream) HasTimed() bool`

HasTimed returns a boolean if a field has been set.

### GetTransient

`func (o *DecisionStream) GetTransient() StreamTransient`

GetTransient returns the Transient field if non-nil, zero value otherwise.

### GetTransientOk

`func (o *DecisionStream) GetTransientOk() (*StreamTransient, bool)`

GetTransientOk returns a tuple with the Transient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransient

`func (o *DecisionStream) SetTransient(v StreamTransient)`

SetTransient sets Transient field to given value.

### HasTransient

`func (o *DecisionStream) HasTransient() bool`

HasTransient returns a boolean if a field has been set.

### GetUserID

`func (o *DecisionStream) GetUserID() StreamUserID`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *DecisionStream) GetUserIDOk() (*StreamUserID, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *DecisionStream) SetUserID(v StreamUserID)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *DecisionStream) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetVisualImpaired

`func (o *DecisionStream) GetVisualImpaired() bool`

GetVisualImpaired returns the VisualImpaired field if non-nil, zero value otherwise.

### GetVisualImpairedOk

`func (o *DecisionStream) GetVisualImpairedOk() (*bool, bool)`

GetVisualImpairedOk returns a tuple with the VisualImpaired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualImpaired

`func (o *DecisionStream) SetVisualImpaired(v bool)`

SetVisualImpaired sets VisualImpaired field to given value.

### HasVisualImpaired

`func (o *DecisionStream) HasVisualImpaired() bool`

HasVisualImpaired returns a boolean if a field has been set.

### GetWidth

`func (o *DecisionStream) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *DecisionStream) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *DecisionStream) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *DecisionStream) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetId

`func (o *DecisionStream) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DecisionStream) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DecisionStream) SetId(v int32)`

SetId sets Id field to given value.


### GetCanNormalizeLoudness

`func (o *DecisionStream) GetCanNormalizeLoudness() bool`

GetCanNormalizeLoudness returns the CanNormalizeLoudness field if non-nil, zero value otherwise.

### GetCanNormalizeLoudnessOk

`func (o *DecisionStream) GetCanNormalizeLoudnessOk() (*bool, bool)`

GetCanNormalizeLoudnessOk returns a tuple with the CanNormalizeLoudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanNormalizeLoudness

`func (o *DecisionStream) SetCanNormalizeLoudness(v bool)`

SetCanNormalizeLoudness sets CanNormalizeLoudness field to given value.

### HasCanNormalizeLoudness

`func (o *DecisionStream) HasCanNormalizeLoudness() bool`

HasCanNormalizeLoudness returns a boolean if a field has been set.

### GetDecision

`func (o *DecisionStream) GetDecision() StreamDecision`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *DecisionStream) GetDecisionOk() (*StreamDecision, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *DecisionStream) SetDecision(v StreamDecision)`

SetDecision sets Decision field to given value.

### HasDecision

`func (o *DecisionStream) HasDecision() bool`

HasDecision returns a boolean if a field has been set.

### GetLocation

`func (o *DecisionStream) GetLocation() StreamLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *DecisionStream) GetLocationOk() (*StreamLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *DecisionStream) SetLocation(v StreamLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *DecisionStream) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


