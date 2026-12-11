# Stream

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
**Codec** | **string** | Codec used by the stream. | 
**CodedHeight** | Pointer to **int32** | Coded video height. | [optional] 
**CodedWidth** | Pointer to **int32** | Coded video width. | [optional] 
**ColorPrimaries** | Pointer to **string** | Color primaries used. | [optional] 
**ColorRange** | Pointer to **string** | Color range (e.g., tv). | [optional] 
**ColorSpace** | Pointer to **string** | Color space. | [optional] 
**ColorTrc** | Pointer to **string** | Color transfer characteristics. | [optional] 
**DisplayTitle** | **string** | Display title for the stream. | 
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
**Key** | **string** | Key to access this stream part. | 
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
**StreamType** | **int32** | Stream type:   - VIDEO &#x3D; 1 (Video stream)   - AUDIO &#x3D; 2 (Audio stream)   - SUBTITLE &#x3D; 3 (Subtitle stream)   - LYRICS &#x3D; 4 (Lyrics stream) | 
**Timed** | Pointer to [**StreamTimed**](StreamTimed.md) |  | [optional] 
**Transient** | Pointer to [**StreamTransient**](StreamTransient.md) |  | [optional] 
**UserID** | Pointer to [**StreamUserID**](StreamUserID.md) |  | [optional] 
**VisualImpaired** | Pointer to **bool** | Whether this audio track is an audio description track. | [optional] 
**Width** | Pointer to **int32** | Width of the video stream. | [optional] 
**Id** | **int32** | Unique stream identifier. | 
**CanNormalizeLoudness** | Pointer to **bool** | For audio streams, true means PMS can attempt loudness normalization. Documented by the official PMS API 1.2.5 stream schema; presence is not guaranteed for every stream or projection. | [optional] 

## Methods

### NewStream

`func NewStream(codec string, displayTitle string, key string, streamType int32, id int32, ) *Stream`

NewStream instantiates a new Stream object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamWithDefaults

`func NewStreamWithDefaults() *Stream`

NewStreamWithDefaults instantiates a new Stream object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Stream) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Stream) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Stream) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Stream) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetFormat

`func (o *Stream) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *Stream) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *Stream) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *Stream) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetDefault

`func (o *Stream) GetDefault() bool`

GetDefault returns the Default field if non-nil, zero value otherwise.

### GetDefaultOk

`func (o *Stream) GetDefaultOk() (*bool, bool)`

GetDefaultOk returns a tuple with the Default field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefault

`func (o *Stream) SetDefault(v bool)`

SetDefault sets Default field to given value.

### HasDefault

`func (o *Stream) HasDefault() bool`

HasDefault returns a boolean if a field has been set.

### GetAlbumGain

`func (o *Stream) GetAlbumGain() StreamAlbumGain`

GetAlbumGain returns the AlbumGain field if non-nil, zero value otherwise.

### GetAlbumGainOk

`func (o *Stream) GetAlbumGainOk() (*StreamAlbumGain, bool)`

GetAlbumGainOk returns a tuple with the AlbumGain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumGain

`func (o *Stream) SetAlbumGain(v StreamAlbumGain)`

SetAlbumGain sets AlbumGain field to given value.

### HasAlbumGain

`func (o *Stream) HasAlbumGain() bool`

HasAlbumGain returns a boolean if a field has been set.

### GetAlbumPeak

`func (o *Stream) GetAlbumPeak() StreamAlbumPeak`

GetAlbumPeak returns the AlbumPeak field if non-nil, zero value otherwise.

### GetAlbumPeakOk

`func (o *Stream) GetAlbumPeakOk() (*StreamAlbumPeak, bool)`

GetAlbumPeakOk returns a tuple with the AlbumPeak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumPeak

`func (o *Stream) SetAlbumPeak(v StreamAlbumPeak)`

SetAlbumPeak sets AlbumPeak field to given value.

### HasAlbumPeak

`func (o *Stream) HasAlbumPeak() bool`

HasAlbumPeak returns a boolean if a field has been set.

### GetAlbumRange

`func (o *Stream) GetAlbumRange() StreamAlbumRange`

GetAlbumRange returns the AlbumRange field if non-nil, zero value otherwise.

### GetAlbumRangeOk

`func (o *Stream) GetAlbumRangeOk() (*StreamAlbumRange, bool)`

GetAlbumRangeOk returns a tuple with the AlbumRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumRange

`func (o *Stream) SetAlbumRange(v StreamAlbumRange)`

SetAlbumRange sets AlbumRange field to given value.

### HasAlbumRange

`func (o *Stream) HasAlbumRange() bool`

HasAlbumRange returns a boolean if a field has been set.

### GetAudioChannelLayout

`func (o *Stream) GetAudioChannelLayout() string`

GetAudioChannelLayout returns the AudioChannelLayout field if non-nil, zero value otherwise.

### GetAudioChannelLayoutOk

`func (o *Stream) GetAudioChannelLayoutOk() (*string, bool)`

GetAudioChannelLayoutOk returns a tuple with the AudioChannelLayout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannelLayout

`func (o *Stream) SetAudioChannelLayout(v string)`

SetAudioChannelLayout sets AudioChannelLayout field to given value.

### HasAudioChannelLayout

`func (o *Stream) HasAudioChannelLayout() bool`

HasAudioChannelLayout returns a boolean if a field has been set.

### GetBitDepth

`func (o *Stream) GetBitDepth() int32`

GetBitDepth returns the BitDepth field if non-nil, zero value otherwise.

### GetBitDepthOk

`func (o *Stream) GetBitDepthOk() (*int32, bool)`

GetBitDepthOk returns a tuple with the BitDepth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitDepth

`func (o *Stream) SetBitDepth(v int32)`

SetBitDepth sets BitDepth field to given value.

### HasBitDepth

`func (o *Stream) HasBitDepth() bool`

HasBitDepth returns a boolean if a field has been set.

### GetBitrate

`func (o *Stream) GetBitrate() int32`

GetBitrate returns the Bitrate field if non-nil, zero value otherwise.

### GetBitrateOk

`func (o *Stream) GetBitrateOk() (*int32, bool)`

GetBitrateOk returns a tuple with the Bitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrate

`func (o *Stream) SetBitrate(v int32)`

SetBitrate sets Bitrate field to given value.

### HasBitrate

`func (o *Stream) HasBitrate() bool`

HasBitrate returns a boolean if a field has been set.

### GetBitrateMode

`func (o *Stream) GetBitrateMode() StreamBitrateMode`

GetBitrateMode returns the BitrateMode field if non-nil, zero value otherwise.

### GetBitrateModeOk

`func (o *Stream) GetBitrateModeOk() (*StreamBitrateMode, bool)`

GetBitrateModeOk returns a tuple with the BitrateMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrateMode

`func (o *Stream) SetBitrateMode(v StreamBitrateMode)`

SetBitrateMode sets BitrateMode field to given value.

### HasBitrateMode

`func (o *Stream) HasBitrateMode() bool`

HasBitrateMode returns a boolean if a field has been set.

### GetCanAutoSync

`func (o *Stream) GetCanAutoSync() StreamCanAutoSync`

GetCanAutoSync returns the CanAutoSync field if non-nil, zero value otherwise.

### GetCanAutoSyncOk

`func (o *Stream) GetCanAutoSyncOk() (*StreamCanAutoSync, bool)`

GetCanAutoSyncOk returns a tuple with the CanAutoSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanAutoSync

`func (o *Stream) SetCanAutoSync(v StreamCanAutoSync)`

SetCanAutoSync sets CanAutoSync field to given value.

### HasCanAutoSync

`func (o *Stream) HasCanAutoSync() bool`

HasCanAutoSync returns a boolean if a field has been set.

### GetChannels

`func (o *Stream) GetChannels() int32`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *Stream) GetChannelsOk() (*int32, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *Stream) SetChannels(v int32)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *Stream) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetChromaLocation

`func (o *Stream) GetChromaLocation() string`

GetChromaLocation returns the ChromaLocation field if non-nil, zero value otherwise.

### GetChromaLocationOk

`func (o *Stream) GetChromaLocationOk() (*string, bool)`

GetChromaLocationOk returns a tuple with the ChromaLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromaLocation

`func (o *Stream) SetChromaLocation(v string)`

SetChromaLocation sets ChromaLocation field to given value.

### HasChromaLocation

`func (o *Stream) HasChromaLocation() bool`

HasChromaLocation returns a boolean if a field has been set.

### GetChromaSubsampling

`func (o *Stream) GetChromaSubsampling() string`

GetChromaSubsampling returns the ChromaSubsampling field if non-nil, zero value otherwise.

### GetChromaSubsamplingOk

`func (o *Stream) GetChromaSubsamplingOk() (*string, bool)`

GetChromaSubsamplingOk returns a tuple with the ChromaSubsampling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromaSubsampling

`func (o *Stream) SetChromaSubsampling(v string)`

SetChromaSubsampling sets ChromaSubsampling field to given value.

### HasChromaSubsampling

`func (o *Stream) HasChromaSubsampling() bool`

HasChromaSubsampling returns a boolean if a field has been set.

### GetClosedCaptions

`func (o *Stream) GetClosedCaptions() bool`

GetClosedCaptions returns the ClosedCaptions field if non-nil, zero value otherwise.

### GetClosedCaptionsOk

`func (o *Stream) GetClosedCaptionsOk() (*bool, bool)`

GetClosedCaptionsOk returns a tuple with the ClosedCaptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedCaptions

`func (o *Stream) SetClosedCaptions(v bool)`

SetClosedCaptions sets ClosedCaptions field to given value.

### HasClosedCaptions

`func (o *Stream) HasClosedCaptions() bool`

HasClosedCaptions returns a boolean if a field has been set.

### GetCodec

`func (o *Stream) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *Stream) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *Stream) SetCodec(v string)`

SetCodec sets Codec field to given value.


### GetCodedHeight

`func (o *Stream) GetCodedHeight() int32`

GetCodedHeight returns the CodedHeight field if non-nil, zero value otherwise.

### GetCodedHeightOk

`func (o *Stream) GetCodedHeightOk() (*int32, bool)`

GetCodedHeightOk returns a tuple with the CodedHeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodedHeight

`func (o *Stream) SetCodedHeight(v int32)`

SetCodedHeight sets CodedHeight field to given value.

### HasCodedHeight

`func (o *Stream) HasCodedHeight() bool`

HasCodedHeight returns a boolean if a field has been set.

### GetCodedWidth

`func (o *Stream) GetCodedWidth() int32`

GetCodedWidth returns the CodedWidth field if non-nil, zero value otherwise.

### GetCodedWidthOk

`func (o *Stream) GetCodedWidthOk() (*int32, bool)`

GetCodedWidthOk returns a tuple with the CodedWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodedWidth

`func (o *Stream) SetCodedWidth(v int32)`

SetCodedWidth sets CodedWidth field to given value.

### HasCodedWidth

`func (o *Stream) HasCodedWidth() bool`

HasCodedWidth returns a boolean if a field has been set.

### GetColorPrimaries

`func (o *Stream) GetColorPrimaries() string`

GetColorPrimaries returns the ColorPrimaries field if non-nil, zero value otherwise.

### GetColorPrimariesOk

`func (o *Stream) GetColorPrimariesOk() (*string, bool)`

GetColorPrimariesOk returns a tuple with the ColorPrimaries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorPrimaries

`func (o *Stream) SetColorPrimaries(v string)`

SetColorPrimaries sets ColorPrimaries field to given value.

### HasColorPrimaries

`func (o *Stream) HasColorPrimaries() bool`

HasColorPrimaries returns a boolean if a field has been set.

### GetColorRange

`func (o *Stream) GetColorRange() string`

GetColorRange returns the ColorRange field if non-nil, zero value otherwise.

### GetColorRangeOk

`func (o *Stream) GetColorRangeOk() (*string, bool)`

GetColorRangeOk returns a tuple with the ColorRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorRange

`func (o *Stream) SetColorRange(v string)`

SetColorRange sets ColorRange field to given value.

### HasColorRange

`func (o *Stream) HasColorRange() bool`

HasColorRange returns a boolean if a field has been set.

### GetColorSpace

`func (o *Stream) GetColorSpace() string`

GetColorSpace returns the ColorSpace field if non-nil, zero value otherwise.

### GetColorSpaceOk

`func (o *Stream) GetColorSpaceOk() (*string, bool)`

GetColorSpaceOk returns a tuple with the ColorSpace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorSpace

`func (o *Stream) SetColorSpace(v string)`

SetColorSpace sets ColorSpace field to given value.

### HasColorSpace

`func (o *Stream) HasColorSpace() bool`

HasColorSpace returns a boolean if a field has been set.

### GetColorTrc

`func (o *Stream) GetColorTrc() string`

GetColorTrc returns the ColorTrc field if non-nil, zero value otherwise.

### GetColorTrcOk

`func (o *Stream) GetColorTrcOk() (*string, bool)`

GetColorTrcOk returns a tuple with the ColorTrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorTrc

`func (o *Stream) SetColorTrc(v string)`

SetColorTrc sets ColorTrc field to given value.

### HasColorTrc

`func (o *Stream) HasColorTrc() bool`

HasColorTrc returns a boolean if a field has been set.

### GetDisplayTitle

`func (o *Stream) GetDisplayTitle() string`

GetDisplayTitle returns the DisplayTitle field if non-nil, zero value otherwise.

### GetDisplayTitleOk

`func (o *Stream) GetDisplayTitleOk() (*string, bool)`

GetDisplayTitleOk returns a tuple with the DisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTitle

`func (o *Stream) SetDisplayTitle(v string)`

SetDisplayTitle sets DisplayTitle field to given value.


### GetDOVIBLCompatID

`func (o *Stream) GetDOVIBLCompatID() int32`

GetDOVIBLCompatID returns the DOVIBLCompatID field if non-nil, zero value otherwise.

### GetDOVIBLCompatIDOk

`func (o *Stream) GetDOVIBLCompatIDOk() (*int32, bool)`

GetDOVIBLCompatIDOk returns a tuple with the DOVIBLCompatID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIBLCompatID

`func (o *Stream) SetDOVIBLCompatID(v int32)`

SetDOVIBLCompatID sets DOVIBLCompatID field to given value.

### HasDOVIBLCompatID

`func (o *Stream) HasDOVIBLCompatID() bool`

HasDOVIBLCompatID returns a boolean if a field has been set.

### GetDOVIBLPresent

`func (o *Stream) GetDOVIBLPresent() bool`

GetDOVIBLPresent returns the DOVIBLPresent field if non-nil, zero value otherwise.

### GetDOVIBLPresentOk

`func (o *Stream) GetDOVIBLPresentOk() (*bool, bool)`

GetDOVIBLPresentOk returns a tuple with the DOVIBLPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIBLPresent

`func (o *Stream) SetDOVIBLPresent(v bool)`

SetDOVIBLPresent sets DOVIBLPresent field to given value.

### HasDOVIBLPresent

`func (o *Stream) HasDOVIBLPresent() bool`

HasDOVIBLPresent returns a boolean if a field has been set.

### GetDOVIELPresent

`func (o *Stream) GetDOVIELPresent() bool`

GetDOVIELPresent returns the DOVIELPresent field if non-nil, zero value otherwise.

### GetDOVIELPresentOk

`func (o *Stream) GetDOVIELPresentOk() (*bool, bool)`

GetDOVIELPresentOk returns a tuple with the DOVIELPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIELPresent

`func (o *Stream) SetDOVIELPresent(v bool)`

SetDOVIELPresent sets DOVIELPresent field to given value.

### HasDOVIELPresent

`func (o *Stream) HasDOVIELPresent() bool`

HasDOVIELPresent returns a boolean if a field has been set.

### GetDOVILevel

`func (o *Stream) GetDOVILevel() int32`

GetDOVILevel returns the DOVILevel field if non-nil, zero value otherwise.

### GetDOVILevelOk

`func (o *Stream) GetDOVILevelOk() (*int32, bool)`

GetDOVILevelOk returns a tuple with the DOVILevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVILevel

`func (o *Stream) SetDOVILevel(v int32)`

SetDOVILevel sets DOVILevel field to given value.

### HasDOVILevel

`func (o *Stream) HasDOVILevel() bool`

HasDOVILevel returns a boolean if a field has been set.

### GetDOVIPresent

`func (o *Stream) GetDOVIPresent() bool`

GetDOVIPresent returns the DOVIPresent field if non-nil, zero value otherwise.

### GetDOVIPresentOk

`func (o *Stream) GetDOVIPresentOk() (*bool, bool)`

GetDOVIPresentOk returns a tuple with the DOVIPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIPresent

`func (o *Stream) SetDOVIPresent(v bool)`

SetDOVIPresent sets DOVIPresent field to given value.

### HasDOVIPresent

`func (o *Stream) HasDOVIPresent() bool`

HasDOVIPresent returns a boolean if a field has been set.

### GetDOVIProfile

`func (o *Stream) GetDOVIProfile() int32`

GetDOVIProfile returns the DOVIProfile field if non-nil, zero value otherwise.

### GetDOVIProfileOk

`func (o *Stream) GetDOVIProfileOk() (*int32, bool)`

GetDOVIProfileOk returns a tuple with the DOVIProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIProfile

`func (o *Stream) SetDOVIProfile(v int32)`

SetDOVIProfile sets DOVIProfile field to given value.

### HasDOVIProfile

`func (o *Stream) HasDOVIProfile() bool`

HasDOVIProfile returns a boolean if a field has been set.

### GetDOVIRPUPresent

`func (o *Stream) GetDOVIRPUPresent() bool`

GetDOVIRPUPresent returns the DOVIRPUPresent field if non-nil, zero value otherwise.

### GetDOVIRPUPresentOk

`func (o *Stream) GetDOVIRPUPresentOk() (*bool, bool)`

GetDOVIRPUPresentOk returns a tuple with the DOVIRPUPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIRPUPresent

`func (o *Stream) SetDOVIRPUPresent(v bool)`

SetDOVIRPUPresent sets DOVIRPUPresent field to given value.

### HasDOVIRPUPresent

`func (o *Stream) HasDOVIRPUPresent() bool`

HasDOVIRPUPresent returns a boolean if a field has been set.

### GetDOVIVersion

`func (o *Stream) GetDOVIVersion() string`

GetDOVIVersion returns the DOVIVersion field if non-nil, zero value otherwise.

### GetDOVIVersionOk

`func (o *Stream) GetDOVIVersionOk() (*string, bool)`

GetDOVIVersionOk returns a tuple with the DOVIVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIVersion

`func (o *Stream) SetDOVIVersion(v string)`

SetDOVIVersion sets DOVIVersion field to given value.

### HasDOVIVersion

`func (o *Stream) HasDOVIVersion() bool`

HasDOVIVersion returns a boolean if a field has been set.

### GetDub

`func (o *Stream) GetDub() bool`

GetDub returns the Dub field if non-nil, zero value otherwise.

### GetDubOk

`func (o *Stream) GetDubOk() (*bool, bool)`

GetDubOk returns a tuple with the Dub field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDub

`func (o *Stream) SetDub(v bool)`

SetDub sets Dub field to given value.

### HasDub

`func (o *Stream) HasDub() bool`

HasDub returns a boolean if a field has been set.

### GetEmbeddedInVideo

`func (o *Stream) GetEmbeddedInVideo() string`

GetEmbeddedInVideo returns the EmbeddedInVideo field if non-nil, zero value otherwise.

### GetEmbeddedInVideoOk

`func (o *Stream) GetEmbeddedInVideoOk() (*string, bool)`

GetEmbeddedInVideoOk returns a tuple with the EmbeddedInVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddedInVideo

`func (o *Stream) SetEmbeddedInVideo(v string)`

SetEmbeddedInVideo sets EmbeddedInVideo field to given value.

### HasEmbeddedInVideo

`func (o *Stream) HasEmbeddedInVideo() bool`

HasEmbeddedInVideo returns a boolean if a field has been set.

### GetEndRamp

`func (o *Stream) GetEndRamp() string`

GetEndRamp returns the EndRamp field if non-nil, zero value otherwise.

### GetEndRampOk

`func (o *Stream) GetEndRampOk() (*string, bool)`

GetEndRampOk returns a tuple with the EndRamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRamp

`func (o *Stream) SetEndRamp(v string)`

SetEndRamp sets EndRamp field to given value.

### HasEndRamp

`func (o *Stream) HasEndRamp() bool`

HasEndRamp returns a boolean if a field has been set.

### GetExtendedDisplayTitle

`func (o *Stream) GetExtendedDisplayTitle() string`

GetExtendedDisplayTitle returns the ExtendedDisplayTitle field if non-nil, zero value otherwise.

### GetExtendedDisplayTitleOk

`func (o *Stream) GetExtendedDisplayTitleOk() (*string, bool)`

GetExtendedDisplayTitleOk returns a tuple with the ExtendedDisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendedDisplayTitle

`func (o *Stream) SetExtendedDisplayTitle(v string)`

SetExtendedDisplayTitle sets ExtendedDisplayTitle field to given value.

### HasExtendedDisplayTitle

`func (o *Stream) HasExtendedDisplayTitle() bool`

HasExtendedDisplayTitle returns a boolean if a field has been set.

### GetForced

`func (o *Stream) GetForced() bool`

GetForced returns the Forced field if non-nil, zero value otherwise.

### GetForcedOk

`func (o *Stream) GetForcedOk() (*bool, bool)`

GetForcedOk returns a tuple with the Forced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForced

`func (o *Stream) SetForced(v bool)`

SetForced sets Forced field to given value.

### HasForced

`func (o *Stream) HasForced() bool`

HasForced returns a boolean if a field has been set.

### GetFrameRate

`func (o *Stream) GetFrameRate() float32`

GetFrameRate returns the FrameRate field if non-nil, zero value otherwise.

### GetFrameRateOk

`func (o *Stream) GetFrameRateOk() (*float32, bool)`

GetFrameRateOk returns a tuple with the FrameRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrameRate

`func (o *Stream) SetFrameRate(v float32)`

SetFrameRate sets FrameRate field to given value.

### HasFrameRate

`func (o *Stream) HasFrameRate() bool`

HasFrameRate returns a boolean if a field has been set.

### GetGain

`func (o *Stream) GetGain() StreamGain`

GetGain returns the Gain field if non-nil, zero value otherwise.

### GetGainOk

`func (o *Stream) GetGainOk() (*StreamGain, bool)`

GetGainOk returns a tuple with the Gain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGain

`func (o *Stream) SetGain(v StreamGain)`

SetGain sets Gain field to given value.

### HasGain

`func (o *Stream) HasGain() bool`

HasGain returns a boolean if a field has been set.

### GetHasScalingMatrix

`func (o *Stream) GetHasScalingMatrix() bool`

GetHasScalingMatrix returns the HasScalingMatrix field if non-nil, zero value otherwise.

### GetHasScalingMatrixOk

`func (o *Stream) GetHasScalingMatrixOk() (*bool, bool)`

GetHasScalingMatrixOk returns a tuple with the HasScalingMatrix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasScalingMatrix

`func (o *Stream) SetHasScalingMatrix(v bool)`

SetHasScalingMatrix sets HasScalingMatrix field to given value.

### HasHasScalingMatrix

`func (o *Stream) HasHasScalingMatrix() bool`

HasHasScalingMatrix returns a boolean if a field has been set.

### GetHeaderCompression

`func (o *Stream) GetHeaderCompression() bool`

GetHeaderCompression returns the HeaderCompression field if non-nil, zero value otherwise.

### GetHeaderCompressionOk

`func (o *Stream) GetHeaderCompressionOk() (*bool, bool)`

GetHeaderCompressionOk returns a tuple with the HeaderCompression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderCompression

`func (o *Stream) SetHeaderCompression(v bool)`

SetHeaderCompression sets HeaderCompression field to given value.

### HasHeaderCompression

`func (o *Stream) HasHeaderCompression() bool`

HasHeaderCompression returns a boolean if a field has been set.

### GetHearingImpaired

`func (o *Stream) GetHearingImpaired() bool`

GetHearingImpaired returns the HearingImpaired field if non-nil, zero value otherwise.

### GetHearingImpairedOk

`func (o *Stream) GetHearingImpairedOk() (*bool, bool)`

GetHearingImpairedOk returns a tuple with the HearingImpaired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHearingImpaired

`func (o *Stream) SetHearingImpaired(v bool)`

SetHearingImpaired sets HearingImpaired field to given value.

### HasHearingImpaired

`func (o *Stream) HasHearingImpaired() bool`

HasHearingImpaired returns a boolean if a field has been set.

### GetHeight

`func (o *Stream) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *Stream) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *Stream) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *Stream) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetIndex

`func (o *Stream) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *Stream) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *Stream) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *Stream) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetLanguage

`func (o *Stream) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *Stream) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *Stream) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *Stream) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetLanguageCode

`func (o *Stream) GetLanguageCode() string`

GetLanguageCode returns the LanguageCode field if non-nil, zero value otherwise.

### GetLanguageCodeOk

`func (o *Stream) GetLanguageCodeOk() (*string, bool)`

GetLanguageCodeOk returns a tuple with the LanguageCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageCode

`func (o *Stream) SetLanguageCode(v string)`

SetLanguageCode sets LanguageCode field to given value.

### HasLanguageCode

`func (o *Stream) HasLanguageCode() bool`

HasLanguageCode returns a boolean if a field has been set.

### GetKey

`func (o *Stream) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Stream) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Stream) SetKey(v string)`

SetKey sets Key field to given value.


### GetLanguageTag

`func (o *Stream) GetLanguageTag() string`

GetLanguageTag returns the LanguageTag field if non-nil, zero value otherwise.

### GetLanguageTagOk

`func (o *Stream) GetLanguageTagOk() (*string, bool)`

GetLanguageTagOk returns a tuple with the LanguageTag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageTag

`func (o *Stream) SetLanguageTag(v string)`

SetLanguageTag sets LanguageTag field to given value.

### HasLanguageTag

`func (o *Stream) HasLanguageTag() bool`

HasLanguageTag returns a boolean if a field has been set.

### GetLevel

`func (o *Stream) GetLevel() int32`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *Stream) GetLevelOk() (*int32, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *Stream) SetLevel(v int32)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *Stream) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetLoudness

`func (o *Stream) GetLoudness() StreamLoudness`

GetLoudness returns the Loudness field if non-nil, zero value otherwise.

### GetLoudnessOk

`func (o *Stream) GetLoudnessOk() (*StreamLoudness, bool)`

GetLoudnessOk returns a tuple with the Loudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoudness

`func (o *Stream) SetLoudness(v StreamLoudness)`

SetLoudness sets Loudness field to given value.

### HasLoudness

`func (o *Stream) HasLoudness() bool`

HasLoudness returns a boolean if a field has been set.

### GetLra

`func (o *Stream) GetLra() StreamLra`

GetLra returns the Lra field if non-nil, zero value otherwise.

### GetLraOk

`func (o *Stream) GetLraOk() (*StreamLra, bool)`

GetLraOk returns a tuple with the Lra field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLra

`func (o *Stream) SetLra(v StreamLra)`

SetLra sets Lra field to given value.

### HasLra

`func (o *Stream) HasLra() bool`

HasLra returns a boolean if a field has been set.

### GetMinLines

`func (o *Stream) GetMinLines() StreamMinLines`

GetMinLines returns the MinLines field if non-nil, zero value otherwise.

### GetMinLinesOk

`func (o *Stream) GetMinLinesOk() (*StreamMinLines, bool)`

GetMinLinesOk returns a tuple with the MinLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLines

`func (o *Stream) SetMinLines(v StreamMinLines)`

SetMinLines sets MinLines field to given value.

### HasMinLines

`func (o *Stream) HasMinLines() bool`

HasMinLines returns a boolean if a field has been set.

### GetOriginal

`func (o *Stream) GetOriginal() bool`

GetOriginal returns the Original field if non-nil, zero value otherwise.

### GetOriginalOk

`func (o *Stream) GetOriginalOk() (*bool, bool)`

GetOriginalOk returns a tuple with the Original field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginal

`func (o *Stream) SetOriginal(v bool)`

SetOriginal sets Original field to given value.

### HasOriginal

`func (o *Stream) HasOriginal() bool`

HasOriginal returns a boolean if a field has been set.

### GetPeak

`func (o *Stream) GetPeak() StreamPeak`

GetPeak returns the Peak field if non-nil, zero value otherwise.

### GetPeakOk

`func (o *Stream) GetPeakOk() (*StreamPeak, bool)`

GetPeakOk returns a tuple with the Peak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeak

`func (o *Stream) SetPeak(v StreamPeak)`

SetPeak sets Peak field to given value.

### HasPeak

`func (o *Stream) HasPeak() bool`

HasPeak returns a boolean if a field has been set.

### GetPerfectMatch

`func (o *Stream) GetPerfectMatch() StreamPerfectMatch`

GetPerfectMatch returns the PerfectMatch field if non-nil, zero value otherwise.

### GetPerfectMatchOk

`func (o *Stream) GetPerfectMatchOk() (*StreamPerfectMatch, bool)`

GetPerfectMatchOk returns a tuple with the PerfectMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerfectMatch

`func (o *Stream) SetPerfectMatch(v StreamPerfectMatch)`

SetPerfectMatch sets PerfectMatch field to given value.

### HasPerfectMatch

`func (o *Stream) HasPerfectMatch() bool`

HasPerfectMatch returns a boolean if a field has been set.

### GetProfile

`func (o *Stream) GetProfile() string`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *Stream) GetProfileOk() (*string, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *Stream) SetProfile(v string)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *Stream) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetProvider

`func (o *Stream) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *Stream) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *Stream) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *Stream) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetProviderTitle

`func (o *Stream) GetProviderTitle() string`

GetProviderTitle returns the ProviderTitle field if non-nil, zero value otherwise.

### GetProviderTitleOk

`func (o *Stream) GetProviderTitleOk() (*string, bool)`

GetProviderTitleOk returns a tuple with the ProviderTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderTitle

`func (o *Stream) SetProviderTitle(v string)`

SetProviderTitle sets ProviderTitle field to given value.

### HasProviderTitle

`func (o *Stream) HasProviderTitle() bool`

HasProviderTitle returns a boolean if a field has been set.

### GetRefFrames

`func (o *Stream) GetRefFrames() int32`

GetRefFrames returns the RefFrames field if non-nil, zero value otherwise.

### GetRefFramesOk

`func (o *Stream) GetRefFramesOk() (*int32, bool)`

GetRefFramesOk returns a tuple with the RefFrames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefFrames

`func (o *Stream) SetRefFrames(v int32)`

SetRefFrames sets RefFrames field to given value.

### HasRefFrames

`func (o *Stream) HasRefFrames() bool`

HasRefFrames returns a boolean if a field has been set.

### GetSamplingRate

`func (o *Stream) GetSamplingRate() int32`

GetSamplingRate returns the SamplingRate field if non-nil, zero value otherwise.

### GetSamplingRateOk

`func (o *Stream) GetSamplingRateOk() (*int32, bool)`

GetSamplingRateOk returns a tuple with the SamplingRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamplingRate

`func (o *Stream) SetSamplingRate(v int32)`

SetSamplingRate sets SamplingRate field to given value.

### HasSamplingRate

`func (o *Stream) HasSamplingRate() bool`

HasSamplingRate returns a boolean if a field has been set.

### GetScanType

`func (o *Stream) GetScanType() string`

GetScanType returns the ScanType field if non-nil, zero value otherwise.

### GetScanTypeOk

`func (o *Stream) GetScanTypeOk() (*string, bool)`

GetScanTypeOk returns a tuple with the ScanType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanType

`func (o *Stream) SetScanType(v string)`

SetScanType sets ScanType field to given value.

### HasScanType

`func (o *Stream) HasScanType() bool`

HasScanType returns a boolean if a field has been set.

### GetScore

`func (o *Stream) GetScore() StreamScore`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *Stream) GetScoreOk() (*StreamScore, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *Stream) SetScore(v StreamScore)`

SetScore sets Score field to given value.

### HasScore

`func (o *Stream) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetSelected

`func (o *Stream) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *Stream) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *Stream) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *Stream) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetSourceKey

`func (o *Stream) GetSourceKey() string`

GetSourceKey returns the SourceKey field if non-nil, zero value otherwise.

### GetSourceKeyOk

`func (o *Stream) GetSourceKeyOk() (*string, bool)`

GetSourceKeyOk returns a tuple with the SourceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceKey

`func (o *Stream) SetSourceKey(v string)`

SetSourceKey sets SourceKey field to given value.

### HasSourceKey

`func (o *Stream) HasSourceKey() bool`

HasSourceKey returns a boolean if a field has been set.

### GetStartRamp

`func (o *Stream) GetStartRamp() string`

GetStartRamp returns the StartRamp field if non-nil, zero value otherwise.

### GetStartRampOk

`func (o *Stream) GetStartRampOk() (*string, bool)`

GetStartRampOk returns a tuple with the StartRamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRamp

`func (o *Stream) SetStartRamp(v string)`

SetStartRamp sets StartRamp field to given value.

### HasStartRamp

`func (o *Stream) HasStartRamp() bool`

HasStartRamp returns a boolean if a field has been set.

### GetStreamIdentifier

`func (o *Stream) GetStreamIdentifier() StreamStreamIdentifier`

GetStreamIdentifier returns the StreamIdentifier field if non-nil, zero value otherwise.

### GetStreamIdentifierOk

`func (o *Stream) GetStreamIdentifierOk() (*StreamStreamIdentifier, bool)`

GetStreamIdentifierOk returns a tuple with the StreamIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamIdentifier

`func (o *Stream) SetStreamIdentifier(v StreamStreamIdentifier)`

SetStreamIdentifier sets StreamIdentifier field to given value.

### HasStreamIdentifier

`func (o *Stream) HasStreamIdentifier() bool`

HasStreamIdentifier returns a boolean if a field has been set.

### GetStreamType

`func (o *Stream) GetStreamType() int32`

GetStreamType returns the StreamType field if non-nil, zero value otherwise.

### GetStreamTypeOk

`func (o *Stream) GetStreamTypeOk() (*int32, bool)`

GetStreamTypeOk returns a tuple with the StreamType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamType

`func (o *Stream) SetStreamType(v int32)`

SetStreamType sets StreamType field to given value.


### GetTimed

`func (o *Stream) GetTimed() StreamTimed`

GetTimed returns the Timed field if non-nil, zero value otherwise.

### GetTimedOk

`func (o *Stream) GetTimedOk() (*StreamTimed, bool)`

GetTimedOk returns a tuple with the Timed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimed

`func (o *Stream) SetTimed(v StreamTimed)`

SetTimed sets Timed field to given value.

### HasTimed

`func (o *Stream) HasTimed() bool`

HasTimed returns a boolean if a field has been set.

### GetTransient

`func (o *Stream) GetTransient() StreamTransient`

GetTransient returns the Transient field if non-nil, zero value otherwise.

### GetTransientOk

`func (o *Stream) GetTransientOk() (*StreamTransient, bool)`

GetTransientOk returns a tuple with the Transient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransient

`func (o *Stream) SetTransient(v StreamTransient)`

SetTransient sets Transient field to given value.

### HasTransient

`func (o *Stream) HasTransient() bool`

HasTransient returns a boolean if a field has been set.

### GetUserID

`func (o *Stream) GetUserID() StreamUserID`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *Stream) GetUserIDOk() (*StreamUserID, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *Stream) SetUserID(v StreamUserID)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *Stream) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetVisualImpaired

`func (o *Stream) GetVisualImpaired() bool`

GetVisualImpaired returns the VisualImpaired field if non-nil, zero value otherwise.

### GetVisualImpairedOk

`func (o *Stream) GetVisualImpairedOk() (*bool, bool)`

GetVisualImpairedOk returns a tuple with the VisualImpaired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualImpaired

`func (o *Stream) SetVisualImpaired(v bool)`

SetVisualImpaired sets VisualImpaired field to given value.

### HasVisualImpaired

`func (o *Stream) HasVisualImpaired() bool`

HasVisualImpaired returns a boolean if a field has been set.

### GetWidth

`func (o *Stream) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *Stream) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *Stream) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *Stream) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetId

`func (o *Stream) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Stream) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Stream) SetId(v int32)`

SetId sets Id field to given value.


### GetCanNormalizeLoudness

`func (o *Stream) GetCanNormalizeLoudness() bool`

GetCanNormalizeLoudness returns the CanNormalizeLoudness field if non-nil, zero value otherwise.

### GetCanNormalizeLoudnessOk

`func (o *Stream) GetCanNormalizeLoudnessOk() (*bool, bool)`

GetCanNormalizeLoudnessOk returns a tuple with the CanNormalizeLoudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanNormalizeLoudness

`func (o *Stream) SetCanNormalizeLoudness(v bool)`

SetCanNormalizeLoudness sets CanNormalizeLoudness field to given value.

### HasCanNormalizeLoudness

`func (o *Stream) HasCanNormalizeLoudness() bool`

HasCanNormalizeLoudness returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


