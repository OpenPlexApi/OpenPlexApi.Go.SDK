# MetadataStream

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

## Methods

### NewMetadataStream

`func NewMetadataStream(id int32, ) *MetadataStream`

NewMetadataStream instantiates a new MetadataStream object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataStreamWithDefaults

`func NewMetadataStreamWithDefaults() *MetadataStream`

NewMetadataStreamWithDefaults instantiates a new MetadataStream object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *MetadataStream) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MetadataStream) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MetadataStream) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MetadataStream) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetFormat

`func (o *MetadataStream) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *MetadataStream) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *MetadataStream) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *MetadataStream) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetDefault

`func (o *MetadataStream) GetDefault() bool`

GetDefault returns the Default field if non-nil, zero value otherwise.

### GetDefaultOk

`func (o *MetadataStream) GetDefaultOk() (*bool, bool)`

GetDefaultOk returns a tuple with the Default field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefault

`func (o *MetadataStream) SetDefault(v bool)`

SetDefault sets Default field to given value.

### HasDefault

`func (o *MetadataStream) HasDefault() bool`

HasDefault returns a boolean if a field has been set.

### GetAlbumGain

`func (o *MetadataStream) GetAlbumGain() StreamAlbumGain`

GetAlbumGain returns the AlbumGain field if non-nil, zero value otherwise.

### GetAlbumGainOk

`func (o *MetadataStream) GetAlbumGainOk() (*StreamAlbumGain, bool)`

GetAlbumGainOk returns a tuple with the AlbumGain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumGain

`func (o *MetadataStream) SetAlbumGain(v StreamAlbumGain)`

SetAlbumGain sets AlbumGain field to given value.

### HasAlbumGain

`func (o *MetadataStream) HasAlbumGain() bool`

HasAlbumGain returns a boolean if a field has been set.

### GetAlbumPeak

`func (o *MetadataStream) GetAlbumPeak() StreamAlbumPeak`

GetAlbumPeak returns the AlbumPeak field if non-nil, zero value otherwise.

### GetAlbumPeakOk

`func (o *MetadataStream) GetAlbumPeakOk() (*StreamAlbumPeak, bool)`

GetAlbumPeakOk returns a tuple with the AlbumPeak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumPeak

`func (o *MetadataStream) SetAlbumPeak(v StreamAlbumPeak)`

SetAlbumPeak sets AlbumPeak field to given value.

### HasAlbumPeak

`func (o *MetadataStream) HasAlbumPeak() bool`

HasAlbumPeak returns a boolean if a field has been set.

### GetAlbumRange

`func (o *MetadataStream) GetAlbumRange() StreamAlbumRange`

GetAlbumRange returns the AlbumRange field if non-nil, zero value otherwise.

### GetAlbumRangeOk

`func (o *MetadataStream) GetAlbumRangeOk() (*StreamAlbumRange, bool)`

GetAlbumRangeOk returns a tuple with the AlbumRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlbumRange

`func (o *MetadataStream) SetAlbumRange(v StreamAlbumRange)`

SetAlbumRange sets AlbumRange field to given value.

### HasAlbumRange

`func (o *MetadataStream) HasAlbumRange() bool`

HasAlbumRange returns a boolean if a field has been set.

### GetAudioChannelLayout

`func (o *MetadataStream) GetAudioChannelLayout() string`

GetAudioChannelLayout returns the AudioChannelLayout field if non-nil, zero value otherwise.

### GetAudioChannelLayoutOk

`func (o *MetadataStream) GetAudioChannelLayoutOk() (*string, bool)`

GetAudioChannelLayoutOk returns a tuple with the AudioChannelLayout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannelLayout

`func (o *MetadataStream) SetAudioChannelLayout(v string)`

SetAudioChannelLayout sets AudioChannelLayout field to given value.

### HasAudioChannelLayout

`func (o *MetadataStream) HasAudioChannelLayout() bool`

HasAudioChannelLayout returns a boolean if a field has been set.

### GetBitDepth

`func (o *MetadataStream) GetBitDepth() int32`

GetBitDepth returns the BitDepth field if non-nil, zero value otherwise.

### GetBitDepthOk

`func (o *MetadataStream) GetBitDepthOk() (*int32, bool)`

GetBitDepthOk returns a tuple with the BitDepth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitDepth

`func (o *MetadataStream) SetBitDepth(v int32)`

SetBitDepth sets BitDepth field to given value.

### HasBitDepth

`func (o *MetadataStream) HasBitDepth() bool`

HasBitDepth returns a boolean if a field has been set.

### GetBitrate

`func (o *MetadataStream) GetBitrate() int32`

GetBitrate returns the Bitrate field if non-nil, zero value otherwise.

### GetBitrateOk

`func (o *MetadataStream) GetBitrateOk() (*int32, bool)`

GetBitrateOk returns a tuple with the Bitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrate

`func (o *MetadataStream) SetBitrate(v int32)`

SetBitrate sets Bitrate field to given value.

### HasBitrate

`func (o *MetadataStream) HasBitrate() bool`

HasBitrate returns a boolean if a field has been set.

### GetBitrateMode

`func (o *MetadataStream) GetBitrateMode() StreamBitrateMode`

GetBitrateMode returns the BitrateMode field if non-nil, zero value otherwise.

### GetBitrateModeOk

`func (o *MetadataStream) GetBitrateModeOk() (*StreamBitrateMode, bool)`

GetBitrateModeOk returns a tuple with the BitrateMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrateMode

`func (o *MetadataStream) SetBitrateMode(v StreamBitrateMode)`

SetBitrateMode sets BitrateMode field to given value.

### HasBitrateMode

`func (o *MetadataStream) HasBitrateMode() bool`

HasBitrateMode returns a boolean if a field has been set.

### GetCanAutoSync

`func (o *MetadataStream) GetCanAutoSync() StreamCanAutoSync`

GetCanAutoSync returns the CanAutoSync field if non-nil, zero value otherwise.

### GetCanAutoSyncOk

`func (o *MetadataStream) GetCanAutoSyncOk() (*StreamCanAutoSync, bool)`

GetCanAutoSyncOk returns a tuple with the CanAutoSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanAutoSync

`func (o *MetadataStream) SetCanAutoSync(v StreamCanAutoSync)`

SetCanAutoSync sets CanAutoSync field to given value.

### HasCanAutoSync

`func (o *MetadataStream) HasCanAutoSync() bool`

HasCanAutoSync returns a boolean if a field has been set.

### GetChannels

`func (o *MetadataStream) GetChannels() int32`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *MetadataStream) GetChannelsOk() (*int32, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *MetadataStream) SetChannels(v int32)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *MetadataStream) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetChromaLocation

`func (o *MetadataStream) GetChromaLocation() string`

GetChromaLocation returns the ChromaLocation field if non-nil, zero value otherwise.

### GetChromaLocationOk

`func (o *MetadataStream) GetChromaLocationOk() (*string, bool)`

GetChromaLocationOk returns a tuple with the ChromaLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromaLocation

`func (o *MetadataStream) SetChromaLocation(v string)`

SetChromaLocation sets ChromaLocation field to given value.

### HasChromaLocation

`func (o *MetadataStream) HasChromaLocation() bool`

HasChromaLocation returns a boolean if a field has been set.

### GetChromaSubsampling

`func (o *MetadataStream) GetChromaSubsampling() string`

GetChromaSubsampling returns the ChromaSubsampling field if non-nil, zero value otherwise.

### GetChromaSubsamplingOk

`func (o *MetadataStream) GetChromaSubsamplingOk() (*string, bool)`

GetChromaSubsamplingOk returns a tuple with the ChromaSubsampling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromaSubsampling

`func (o *MetadataStream) SetChromaSubsampling(v string)`

SetChromaSubsampling sets ChromaSubsampling field to given value.

### HasChromaSubsampling

`func (o *MetadataStream) HasChromaSubsampling() bool`

HasChromaSubsampling returns a boolean if a field has been set.

### GetClosedCaptions

`func (o *MetadataStream) GetClosedCaptions() bool`

GetClosedCaptions returns the ClosedCaptions field if non-nil, zero value otherwise.

### GetClosedCaptionsOk

`func (o *MetadataStream) GetClosedCaptionsOk() (*bool, bool)`

GetClosedCaptionsOk returns a tuple with the ClosedCaptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedCaptions

`func (o *MetadataStream) SetClosedCaptions(v bool)`

SetClosedCaptions sets ClosedCaptions field to given value.

### HasClosedCaptions

`func (o *MetadataStream) HasClosedCaptions() bool`

HasClosedCaptions returns a boolean if a field has been set.

### GetCodec

`func (o *MetadataStream) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *MetadataStream) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *MetadataStream) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *MetadataStream) HasCodec() bool`

HasCodec returns a boolean if a field has been set.

### GetCodedHeight

`func (o *MetadataStream) GetCodedHeight() int32`

GetCodedHeight returns the CodedHeight field if non-nil, zero value otherwise.

### GetCodedHeightOk

`func (o *MetadataStream) GetCodedHeightOk() (*int32, bool)`

GetCodedHeightOk returns a tuple with the CodedHeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodedHeight

`func (o *MetadataStream) SetCodedHeight(v int32)`

SetCodedHeight sets CodedHeight field to given value.

### HasCodedHeight

`func (o *MetadataStream) HasCodedHeight() bool`

HasCodedHeight returns a boolean if a field has been set.

### GetCodedWidth

`func (o *MetadataStream) GetCodedWidth() int32`

GetCodedWidth returns the CodedWidth field if non-nil, zero value otherwise.

### GetCodedWidthOk

`func (o *MetadataStream) GetCodedWidthOk() (*int32, bool)`

GetCodedWidthOk returns a tuple with the CodedWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodedWidth

`func (o *MetadataStream) SetCodedWidth(v int32)`

SetCodedWidth sets CodedWidth field to given value.

### HasCodedWidth

`func (o *MetadataStream) HasCodedWidth() bool`

HasCodedWidth returns a boolean if a field has been set.

### GetColorPrimaries

`func (o *MetadataStream) GetColorPrimaries() string`

GetColorPrimaries returns the ColorPrimaries field if non-nil, zero value otherwise.

### GetColorPrimariesOk

`func (o *MetadataStream) GetColorPrimariesOk() (*string, bool)`

GetColorPrimariesOk returns a tuple with the ColorPrimaries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorPrimaries

`func (o *MetadataStream) SetColorPrimaries(v string)`

SetColorPrimaries sets ColorPrimaries field to given value.

### HasColorPrimaries

`func (o *MetadataStream) HasColorPrimaries() bool`

HasColorPrimaries returns a boolean if a field has been set.

### GetColorRange

`func (o *MetadataStream) GetColorRange() string`

GetColorRange returns the ColorRange field if non-nil, zero value otherwise.

### GetColorRangeOk

`func (o *MetadataStream) GetColorRangeOk() (*string, bool)`

GetColorRangeOk returns a tuple with the ColorRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorRange

`func (o *MetadataStream) SetColorRange(v string)`

SetColorRange sets ColorRange field to given value.

### HasColorRange

`func (o *MetadataStream) HasColorRange() bool`

HasColorRange returns a boolean if a field has been set.

### GetColorSpace

`func (o *MetadataStream) GetColorSpace() string`

GetColorSpace returns the ColorSpace field if non-nil, zero value otherwise.

### GetColorSpaceOk

`func (o *MetadataStream) GetColorSpaceOk() (*string, bool)`

GetColorSpaceOk returns a tuple with the ColorSpace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorSpace

`func (o *MetadataStream) SetColorSpace(v string)`

SetColorSpace sets ColorSpace field to given value.

### HasColorSpace

`func (o *MetadataStream) HasColorSpace() bool`

HasColorSpace returns a boolean if a field has been set.

### GetColorTrc

`func (o *MetadataStream) GetColorTrc() string`

GetColorTrc returns the ColorTrc field if non-nil, zero value otherwise.

### GetColorTrcOk

`func (o *MetadataStream) GetColorTrcOk() (*string, bool)`

GetColorTrcOk returns a tuple with the ColorTrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColorTrc

`func (o *MetadataStream) SetColorTrc(v string)`

SetColorTrc sets ColorTrc field to given value.

### HasColorTrc

`func (o *MetadataStream) HasColorTrc() bool`

HasColorTrc returns a boolean if a field has been set.

### GetDisplayTitle

`func (o *MetadataStream) GetDisplayTitle() string`

GetDisplayTitle returns the DisplayTitle field if non-nil, zero value otherwise.

### GetDisplayTitleOk

`func (o *MetadataStream) GetDisplayTitleOk() (*string, bool)`

GetDisplayTitleOk returns a tuple with the DisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTitle

`func (o *MetadataStream) SetDisplayTitle(v string)`

SetDisplayTitle sets DisplayTitle field to given value.

### HasDisplayTitle

`func (o *MetadataStream) HasDisplayTitle() bool`

HasDisplayTitle returns a boolean if a field has been set.

### GetDOVIBLCompatID

`func (o *MetadataStream) GetDOVIBLCompatID() int32`

GetDOVIBLCompatID returns the DOVIBLCompatID field if non-nil, zero value otherwise.

### GetDOVIBLCompatIDOk

`func (o *MetadataStream) GetDOVIBLCompatIDOk() (*int32, bool)`

GetDOVIBLCompatIDOk returns a tuple with the DOVIBLCompatID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIBLCompatID

`func (o *MetadataStream) SetDOVIBLCompatID(v int32)`

SetDOVIBLCompatID sets DOVIBLCompatID field to given value.

### HasDOVIBLCompatID

`func (o *MetadataStream) HasDOVIBLCompatID() bool`

HasDOVIBLCompatID returns a boolean if a field has been set.

### GetDOVIBLPresent

`func (o *MetadataStream) GetDOVIBLPresent() bool`

GetDOVIBLPresent returns the DOVIBLPresent field if non-nil, zero value otherwise.

### GetDOVIBLPresentOk

`func (o *MetadataStream) GetDOVIBLPresentOk() (*bool, bool)`

GetDOVIBLPresentOk returns a tuple with the DOVIBLPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIBLPresent

`func (o *MetadataStream) SetDOVIBLPresent(v bool)`

SetDOVIBLPresent sets DOVIBLPresent field to given value.

### HasDOVIBLPresent

`func (o *MetadataStream) HasDOVIBLPresent() bool`

HasDOVIBLPresent returns a boolean if a field has been set.

### GetDOVIELPresent

`func (o *MetadataStream) GetDOVIELPresent() bool`

GetDOVIELPresent returns the DOVIELPresent field if non-nil, zero value otherwise.

### GetDOVIELPresentOk

`func (o *MetadataStream) GetDOVIELPresentOk() (*bool, bool)`

GetDOVIELPresentOk returns a tuple with the DOVIELPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIELPresent

`func (o *MetadataStream) SetDOVIELPresent(v bool)`

SetDOVIELPresent sets DOVIELPresent field to given value.

### HasDOVIELPresent

`func (o *MetadataStream) HasDOVIELPresent() bool`

HasDOVIELPresent returns a boolean if a field has been set.

### GetDOVILevel

`func (o *MetadataStream) GetDOVILevel() int32`

GetDOVILevel returns the DOVILevel field if non-nil, zero value otherwise.

### GetDOVILevelOk

`func (o *MetadataStream) GetDOVILevelOk() (*int32, bool)`

GetDOVILevelOk returns a tuple with the DOVILevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVILevel

`func (o *MetadataStream) SetDOVILevel(v int32)`

SetDOVILevel sets DOVILevel field to given value.

### HasDOVILevel

`func (o *MetadataStream) HasDOVILevel() bool`

HasDOVILevel returns a boolean if a field has been set.

### GetDOVIPresent

`func (o *MetadataStream) GetDOVIPresent() bool`

GetDOVIPresent returns the DOVIPresent field if non-nil, zero value otherwise.

### GetDOVIPresentOk

`func (o *MetadataStream) GetDOVIPresentOk() (*bool, bool)`

GetDOVIPresentOk returns a tuple with the DOVIPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIPresent

`func (o *MetadataStream) SetDOVIPresent(v bool)`

SetDOVIPresent sets DOVIPresent field to given value.

### HasDOVIPresent

`func (o *MetadataStream) HasDOVIPresent() bool`

HasDOVIPresent returns a boolean if a field has been set.

### GetDOVIProfile

`func (o *MetadataStream) GetDOVIProfile() int32`

GetDOVIProfile returns the DOVIProfile field if non-nil, zero value otherwise.

### GetDOVIProfileOk

`func (o *MetadataStream) GetDOVIProfileOk() (*int32, bool)`

GetDOVIProfileOk returns a tuple with the DOVIProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIProfile

`func (o *MetadataStream) SetDOVIProfile(v int32)`

SetDOVIProfile sets DOVIProfile field to given value.

### HasDOVIProfile

`func (o *MetadataStream) HasDOVIProfile() bool`

HasDOVIProfile returns a boolean if a field has been set.

### GetDOVIRPUPresent

`func (o *MetadataStream) GetDOVIRPUPresent() bool`

GetDOVIRPUPresent returns the DOVIRPUPresent field if non-nil, zero value otherwise.

### GetDOVIRPUPresentOk

`func (o *MetadataStream) GetDOVIRPUPresentOk() (*bool, bool)`

GetDOVIRPUPresentOk returns a tuple with the DOVIRPUPresent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIRPUPresent

`func (o *MetadataStream) SetDOVIRPUPresent(v bool)`

SetDOVIRPUPresent sets DOVIRPUPresent field to given value.

### HasDOVIRPUPresent

`func (o *MetadataStream) HasDOVIRPUPresent() bool`

HasDOVIRPUPresent returns a boolean if a field has been set.

### GetDOVIVersion

`func (o *MetadataStream) GetDOVIVersion() string`

GetDOVIVersion returns the DOVIVersion field if non-nil, zero value otherwise.

### GetDOVIVersionOk

`func (o *MetadataStream) GetDOVIVersionOk() (*string, bool)`

GetDOVIVersionOk returns a tuple with the DOVIVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDOVIVersion

`func (o *MetadataStream) SetDOVIVersion(v string)`

SetDOVIVersion sets DOVIVersion field to given value.

### HasDOVIVersion

`func (o *MetadataStream) HasDOVIVersion() bool`

HasDOVIVersion returns a boolean if a field has been set.

### GetDub

`func (o *MetadataStream) GetDub() bool`

GetDub returns the Dub field if non-nil, zero value otherwise.

### GetDubOk

`func (o *MetadataStream) GetDubOk() (*bool, bool)`

GetDubOk returns a tuple with the Dub field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDub

`func (o *MetadataStream) SetDub(v bool)`

SetDub sets Dub field to given value.

### HasDub

`func (o *MetadataStream) HasDub() bool`

HasDub returns a boolean if a field has been set.

### GetEmbeddedInVideo

`func (o *MetadataStream) GetEmbeddedInVideo() string`

GetEmbeddedInVideo returns the EmbeddedInVideo field if non-nil, zero value otherwise.

### GetEmbeddedInVideoOk

`func (o *MetadataStream) GetEmbeddedInVideoOk() (*string, bool)`

GetEmbeddedInVideoOk returns a tuple with the EmbeddedInVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddedInVideo

`func (o *MetadataStream) SetEmbeddedInVideo(v string)`

SetEmbeddedInVideo sets EmbeddedInVideo field to given value.

### HasEmbeddedInVideo

`func (o *MetadataStream) HasEmbeddedInVideo() bool`

HasEmbeddedInVideo returns a boolean if a field has been set.

### GetEndRamp

`func (o *MetadataStream) GetEndRamp() string`

GetEndRamp returns the EndRamp field if non-nil, zero value otherwise.

### GetEndRampOk

`func (o *MetadataStream) GetEndRampOk() (*string, bool)`

GetEndRampOk returns a tuple with the EndRamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRamp

`func (o *MetadataStream) SetEndRamp(v string)`

SetEndRamp sets EndRamp field to given value.

### HasEndRamp

`func (o *MetadataStream) HasEndRamp() bool`

HasEndRamp returns a boolean if a field has been set.

### GetExtendedDisplayTitle

`func (o *MetadataStream) GetExtendedDisplayTitle() string`

GetExtendedDisplayTitle returns the ExtendedDisplayTitle field if non-nil, zero value otherwise.

### GetExtendedDisplayTitleOk

`func (o *MetadataStream) GetExtendedDisplayTitleOk() (*string, bool)`

GetExtendedDisplayTitleOk returns a tuple with the ExtendedDisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendedDisplayTitle

`func (o *MetadataStream) SetExtendedDisplayTitle(v string)`

SetExtendedDisplayTitle sets ExtendedDisplayTitle field to given value.

### HasExtendedDisplayTitle

`func (o *MetadataStream) HasExtendedDisplayTitle() bool`

HasExtendedDisplayTitle returns a boolean if a field has been set.

### GetForced

`func (o *MetadataStream) GetForced() bool`

GetForced returns the Forced field if non-nil, zero value otherwise.

### GetForcedOk

`func (o *MetadataStream) GetForcedOk() (*bool, bool)`

GetForcedOk returns a tuple with the Forced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForced

`func (o *MetadataStream) SetForced(v bool)`

SetForced sets Forced field to given value.

### HasForced

`func (o *MetadataStream) HasForced() bool`

HasForced returns a boolean if a field has been set.

### GetFrameRate

`func (o *MetadataStream) GetFrameRate() float32`

GetFrameRate returns the FrameRate field if non-nil, zero value otherwise.

### GetFrameRateOk

`func (o *MetadataStream) GetFrameRateOk() (*float32, bool)`

GetFrameRateOk returns a tuple with the FrameRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrameRate

`func (o *MetadataStream) SetFrameRate(v float32)`

SetFrameRate sets FrameRate field to given value.

### HasFrameRate

`func (o *MetadataStream) HasFrameRate() bool`

HasFrameRate returns a boolean if a field has been set.

### GetGain

`func (o *MetadataStream) GetGain() StreamGain`

GetGain returns the Gain field if non-nil, zero value otherwise.

### GetGainOk

`func (o *MetadataStream) GetGainOk() (*StreamGain, bool)`

GetGainOk returns a tuple with the Gain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGain

`func (o *MetadataStream) SetGain(v StreamGain)`

SetGain sets Gain field to given value.

### HasGain

`func (o *MetadataStream) HasGain() bool`

HasGain returns a boolean if a field has been set.

### GetHasScalingMatrix

`func (o *MetadataStream) GetHasScalingMatrix() bool`

GetHasScalingMatrix returns the HasScalingMatrix field if non-nil, zero value otherwise.

### GetHasScalingMatrixOk

`func (o *MetadataStream) GetHasScalingMatrixOk() (*bool, bool)`

GetHasScalingMatrixOk returns a tuple with the HasScalingMatrix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasScalingMatrix

`func (o *MetadataStream) SetHasScalingMatrix(v bool)`

SetHasScalingMatrix sets HasScalingMatrix field to given value.

### HasHasScalingMatrix

`func (o *MetadataStream) HasHasScalingMatrix() bool`

HasHasScalingMatrix returns a boolean if a field has been set.

### GetHeaderCompression

`func (o *MetadataStream) GetHeaderCompression() bool`

GetHeaderCompression returns the HeaderCompression field if non-nil, zero value otherwise.

### GetHeaderCompressionOk

`func (o *MetadataStream) GetHeaderCompressionOk() (*bool, bool)`

GetHeaderCompressionOk returns a tuple with the HeaderCompression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderCompression

`func (o *MetadataStream) SetHeaderCompression(v bool)`

SetHeaderCompression sets HeaderCompression field to given value.

### HasHeaderCompression

`func (o *MetadataStream) HasHeaderCompression() bool`

HasHeaderCompression returns a boolean if a field has been set.

### GetHearingImpaired

`func (o *MetadataStream) GetHearingImpaired() bool`

GetHearingImpaired returns the HearingImpaired field if non-nil, zero value otherwise.

### GetHearingImpairedOk

`func (o *MetadataStream) GetHearingImpairedOk() (*bool, bool)`

GetHearingImpairedOk returns a tuple with the HearingImpaired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHearingImpaired

`func (o *MetadataStream) SetHearingImpaired(v bool)`

SetHearingImpaired sets HearingImpaired field to given value.

### HasHearingImpaired

`func (o *MetadataStream) HasHearingImpaired() bool`

HasHearingImpaired returns a boolean if a field has been set.

### GetHeight

`func (o *MetadataStream) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *MetadataStream) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *MetadataStream) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *MetadataStream) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetIndex

`func (o *MetadataStream) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *MetadataStream) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *MetadataStream) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *MetadataStream) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetLanguage

`func (o *MetadataStream) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *MetadataStream) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *MetadataStream) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *MetadataStream) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetLanguageCode

`func (o *MetadataStream) GetLanguageCode() string`

GetLanguageCode returns the LanguageCode field if non-nil, zero value otherwise.

### GetLanguageCodeOk

`func (o *MetadataStream) GetLanguageCodeOk() (*string, bool)`

GetLanguageCodeOk returns a tuple with the LanguageCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageCode

`func (o *MetadataStream) SetLanguageCode(v string)`

SetLanguageCode sets LanguageCode field to given value.

### HasLanguageCode

`func (o *MetadataStream) HasLanguageCode() bool`

HasLanguageCode returns a boolean if a field has been set.

### GetKey

`func (o *MetadataStream) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *MetadataStream) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *MetadataStream) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *MetadataStream) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageTag

`func (o *MetadataStream) GetLanguageTag() string`

GetLanguageTag returns the LanguageTag field if non-nil, zero value otherwise.

### GetLanguageTagOk

`func (o *MetadataStream) GetLanguageTagOk() (*string, bool)`

GetLanguageTagOk returns a tuple with the LanguageTag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageTag

`func (o *MetadataStream) SetLanguageTag(v string)`

SetLanguageTag sets LanguageTag field to given value.

### HasLanguageTag

`func (o *MetadataStream) HasLanguageTag() bool`

HasLanguageTag returns a boolean if a field has been set.

### GetLevel

`func (o *MetadataStream) GetLevel() int32`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *MetadataStream) GetLevelOk() (*int32, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *MetadataStream) SetLevel(v int32)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *MetadataStream) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetLoudness

`func (o *MetadataStream) GetLoudness() StreamLoudness`

GetLoudness returns the Loudness field if non-nil, zero value otherwise.

### GetLoudnessOk

`func (o *MetadataStream) GetLoudnessOk() (*StreamLoudness, bool)`

GetLoudnessOk returns a tuple with the Loudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoudness

`func (o *MetadataStream) SetLoudness(v StreamLoudness)`

SetLoudness sets Loudness field to given value.

### HasLoudness

`func (o *MetadataStream) HasLoudness() bool`

HasLoudness returns a boolean if a field has been set.

### GetLra

`func (o *MetadataStream) GetLra() StreamLra`

GetLra returns the Lra field if non-nil, zero value otherwise.

### GetLraOk

`func (o *MetadataStream) GetLraOk() (*StreamLra, bool)`

GetLraOk returns a tuple with the Lra field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLra

`func (o *MetadataStream) SetLra(v StreamLra)`

SetLra sets Lra field to given value.

### HasLra

`func (o *MetadataStream) HasLra() bool`

HasLra returns a boolean if a field has been set.

### GetMinLines

`func (o *MetadataStream) GetMinLines() StreamMinLines`

GetMinLines returns the MinLines field if non-nil, zero value otherwise.

### GetMinLinesOk

`func (o *MetadataStream) GetMinLinesOk() (*StreamMinLines, bool)`

GetMinLinesOk returns a tuple with the MinLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLines

`func (o *MetadataStream) SetMinLines(v StreamMinLines)`

SetMinLines sets MinLines field to given value.

### HasMinLines

`func (o *MetadataStream) HasMinLines() bool`

HasMinLines returns a boolean if a field has been set.

### GetOriginal

`func (o *MetadataStream) GetOriginal() bool`

GetOriginal returns the Original field if non-nil, zero value otherwise.

### GetOriginalOk

`func (o *MetadataStream) GetOriginalOk() (*bool, bool)`

GetOriginalOk returns a tuple with the Original field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginal

`func (o *MetadataStream) SetOriginal(v bool)`

SetOriginal sets Original field to given value.

### HasOriginal

`func (o *MetadataStream) HasOriginal() bool`

HasOriginal returns a boolean if a field has been set.

### GetPeak

`func (o *MetadataStream) GetPeak() StreamPeak`

GetPeak returns the Peak field if non-nil, zero value otherwise.

### GetPeakOk

`func (o *MetadataStream) GetPeakOk() (*StreamPeak, bool)`

GetPeakOk returns a tuple with the Peak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeak

`func (o *MetadataStream) SetPeak(v StreamPeak)`

SetPeak sets Peak field to given value.

### HasPeak

`func (o *MetadataStream) HasPeak() bool`

HasPeak returns a boolean if a field has been set.

### GetPerfectMatch

`func (o *MetadataStream) GetPerfectMatch() StreamPerfectMatch`

GetPerfectMatch returns the PerfectMatch field if non-nil, zero value otherwise.

### GetPerfectMatchOk

`func (o *MetadataStream) GetPerfectMatchOk() (*StreamPerfectMatch, bool)`

GetPerfectMatchOk returns a tuple with the PerfectMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerfectMatch

`func (o *MetadataStream) SetPerfectMatch(v StreamPerfectMatch)`

SetPerfectMatch sets PerfectMatch field to given value.

### HasPerfectMatch

`func (o *MetadataStream) HasPerfectMatch() bool`

HasPerfectMatch returns a boolean if a field has been set.

### GetProfile

`func (o *MetadataStream) GetProfile() string`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *MetadataStream) GetProfileOk() (*string, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *MetadataStream) SetProfile(v string)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *MetadataStream) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetProvider

`func (o *MetadataStream) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *MetadataStream) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *MetadataStream) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *MetadataStream) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetProviderTitle

`func (o *MetadataStream) GetProviderTitle() string`

GetProviderTitle returns the ProviderTitle field if non-nil, zero value otherwise.

### GetProviderTitleOk

`func (o *MetadataStream) GetProviderTitleOk() (*string, bool)`

GetProviderTitleOk returns a tuple with the ProviderTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderTitle

`func (o *MetadataStream) SetProviderTitle(v string)`

SetProviderTitle sets ProviderTitle field to given value.

### HasProviderTitle

`func (o *MetadataStream) HasProviderTitle() bool`

HasProviderTitle returns a boolean if a field has been set.

### GetRefFrames

`func (o *MetadataStream) GetRefFrames() int32`

GetRefFrames returns the RefFrames field if non-nil, zero value otherwise.

### GetRefFramesOk

`func (o *MetadataStream) GetRefFramesOk() (*int32, bool)`

GetRefFramesOk returns a tuple with the RefFrames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefFrames

`func (o *MetadataStream) SetRefFrames(v int32)`

SetRefFrames sets RefFrames field to given value.

### HasRefFrames

`func (o *MetadataStream) HasRefFrames() bool`

HasRefFrames returns a boolean if a field has been set.

### GetSamplingRate

`func (o *MetadataStream) GetSamplingRate() int32`

GetSamplingRate returns the SamplingRate field if non-nil, zero value otherwise.

### GetSamplingRateOk

`func (o *MetadataStream) GetSamplingRateOk() (*int32, bool)`

GetSamplingRateOk returns a tuple with the SamplingRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamplingRate

`func (o *MetadataStream) SetSamplingRate(v int32)`

SetSamplingRate sets SamplingRate field to given value.

### HasSamplingRate

`func (o *MetadataStream) HasSamplingRate() bool`

HasSamplingRate returns a boolean if a field has been set.

### GetScanType

`func (o *MetadataStream) GetScanType() string`

GetScanType returns the ScanType field if non-nil, zero value otherwise.

### GetScanTypeOk

`func (o *MetadataStream) GetScanTypeOk() (*string, bool)`

GetScanTypeOk returns a tuple with the ScanType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanType

`func (o *MetadataStream) SetScanType(v string)`

SetScanType sets ScanType field to given value.

### HasScanType

`func (o *MetadataStream) HasScanType() bool`

HasScanType returns a boolean if a field has been set.

### GetScore

`func (o *MetadataStream) GetScore() StreamScore`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *MetadataStream) GetScoreOk() (*StreamScore, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *MetadataStream) SetScore(v StreamScore)`

SetScore sets Score field to given value.

### HasScore

`func (o *MetadataStream) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetSelected

`func (o *MetadataStream) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *MetadataStream) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *MetadataStream) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *MetadataStream) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetSourceKey

`func (o *MetadataStream) GetSourceKey() string`

GetSourceKey returns the SourceKey field if non-nil, zero value otherwise.

### GetSourceKeyOk

`func (o *MetadataStream) GetSourceKeyOk() (*string, bool)`

GetSourceKeyOk returns a tuple with the SourceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceKey

`func (o *MetadataStream) SetSourceKey(v string)`

SetSourceKey sets SourceKey field to given value.

### HasSourceKey

`func (o *MetadataStream) HasSourceKey() bool`

HasSourceKey returns a boolean if a field has been set.

### GetStartRamp

`func (o *MetadataStream) GetStartRamp() string`

GetStartRamp returns the StartRamp field if non-nil, zero value otherwise.

### GetStartRampOk

`func (o *MetadataStream) GetStartRampOk() (*string, bool)`

GetStartRampOk returns a tuple with the StartRamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRamp

`func (o *MetadataStream) SetStartRamp(v string)`

SetStartRamp sets StartRamp field to given value.

### HasStartRamp

`func (o *MetadataStream) HasStartRamp() bool`

HasStartRamp returns a boolean if a field has been set.

### GetStreamIdentifier

`func (o *MetadataStream) GetStreamIdentifier() StreamStreamIdentifier`

GetStreamIdentifier returns the StreamIdentifier field if non-nil, zero value otherwise.

### GetStreamIdentifierOk

`func (o *MetadataStream) GetStreamIdentifierOk() (*StreamStreamIdentifier, bool)`

GetStreamIdentifierOk returns a tuple with the StreamIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamIdentifier

`func (o *MetadataStream) SetStreamIdentifier(v StreamStreamIdentifier)`

SetStreamIdentifier sets StreamIdentifier field to given value.

### HasStreamIdentifier

`func (o *MetadataStream) HasStreamIdentifier() bool`

HasStreamIdentifier returns a boolean if a field has been set.

### GetStreamType

`func (o *MetadataStream) GetStreamType() int32`

GetStreamType returns the StreamType field if non-nil, zero value otherwise.

### GetStreamTypeOk

`func (o *MetadataStream) GetStreamTypeOk() (*int32, bool)`

GetStreamTypeOk returns a tuple with the StreamType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamType

`func (o *MetadataStream) SetStreamType(v int32)`

SetStreamType sets StreamType field to given value.

### HasStreamType

`func (o *MetadataStream) HasStreamType() bool`

HasStreamType returns a boolean if a field has been set.

### GetTimed

`func (o *MetadataStream) GetTimed() StreamTimed`

GetTimed returns the Timed field if non-nil, zero value otherwise.

### GetTimedOk

`func (o *MetadataStream) GetTimedOk() (*StreamTimed, bool)`

GetTimedOk returns a tuple with the Timed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimed

`func (o *MetadataStream) SetTimed(v StreamTimed)`

SetTimed sets Timed field to given value.

### HasTimed

`func (o *MetadataStream) HasTimed() bool`

HasTimed returns a boolean if a field has been set.

### GetTransient

`func (o *MetadataStream) GetTransient() StreamTransient`

GetTransient returns the Transient field if non-nil, zero value otherwise.

### GetTransientOk

`func (o *MetadataStream) GetTransientOk() (*StreamTransient, bool)`

GetTransientOk returns a tuple with the Transient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransient

`func (o *MetadataStream) SetTransient(v StreamTransient)`

SetTransient sets Transient field to given value.

### HasTransient

`func (o *MetadataStream) HasTransient() bool`

HasTransient returns a boolean if a field has been set.

### GetUserID

`func (o *MetadataStream) GetUserID() StreamUserID`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *MetadataStream) GetUserIDOk() (*StreamUserID, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *MetadataStream) SetUserID(v StreamUserID)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *MetadataStream) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetVisualImpaired

`func (o *MetadataStream) GetVisualImpaired() bool`

GetVisualImpaired returns the VisualImpaired field if non-nil, zero value otherwise.

### GetVisualImpairedOk

`func (o *MetadataStream) GetVisualImpairedOk() (*bool, bool)`

GetVisualImpairedOk returns a tuple with the VisualImpaired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualImpaired

`func (o *MetadataStream) SetVisualImpaired(v bool)`

SetVisualImpaired sets VisualImpaired field to given value.

### HasVisualImpaired

`func (o *MetadataStream) HasVisualImpaired() bool`

HasVisualImpaired returns a boolean if a field has been set.

### GetWidth

`func (o *MetadataStream) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *MetadataStream) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *MetadataStream) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *MetadataStream) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetId

`func (o *MetadataStream) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetadataStream) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetadataStream) SetId(v int32)`

SetId sets Id field to given value.


### GetCanNormalizeLoudness

`func (o *MetadataStream) GetCanNormalizeLoudness() bool`

GetCanNormalizeLoudness returns the CanNormalizeLoudness field if non-nil, zero value otherwise.

### GetCanNormalizeLoudnessOk

`func (o *MetadataStream) GetCanNormalizeLoudnessOk() (*bool, bool)`

GetCanNormalizeLoudnessOk returns a tuple with the CanNormalizeLoudness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanNormalizeLoudness

`func (o *MetadataStream) SetCanNormalizeLoudness(v bool)`

SetCanNormalizeLoudness sets CanNormalizeLoudness field to given value.

### HasCanNormalizeLoudness

`func (o *MetadataStream) HasCanNormalizeLoudness() bool`

HasCanNormalizeLoudness returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


