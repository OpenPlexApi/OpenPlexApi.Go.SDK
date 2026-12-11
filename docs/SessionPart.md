# SessionPart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Accessible** | Pointer to **bool** | Indicates if the part is accessible. | [optional] 
**AudioProfile** | Pointer to **string** |  | [optional] 
**Container** | Pointer to **string** | The container of the media file, such as &#x60;mp4&#x60; or &#x60;mkv&#x60; | [optional] 
**DeepAnalysisVersion** | Pointer to **int32** | Deep analysis version for this part. | [optional] 
**Duration** | Pointer to **int32** | The duration of the media item, in milliseconds | [optional] 
**Exists** | Pointer to **bool** | Indicates if the part exists. | [optional] 
**File** | Pointer to **string** | The local file path at which the part is stored on the server | [optional] 
**Has64bitOffsets** | Pointer to **bool** |  | [optional] 
**Indexes** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** | The key from which the media can be streamed | [optional] 
**OptimizedForStreaming** | Pointer to **bool** |  | [optional] 
**PacketLength** | Pointer to **int32** | RTP packet length for streaming. | [optional] 
**Protocol** | Pointer to **string** | Streaming protocol (e.g. dash, hls, direct). | [optional] 
**RequiredBandwidths** | Pointer to **string** | Comma-separated list of bandwidth requirements. | [optional] 
**Size** | Pointer to **int64** | The size of the media, in bytes | [optional] 
**SyncItemId** | Pointer to **int32** | Mobile sync item association ID. | [optional] 
**SyncState** | Pointer to **string** | Sync state (e.g. pending, downloaded, processing). | [optional] 
**VideoProfile** | Pointer to **string** |  | [optional] 
**Id** | [**SessionPartId**](SessionPartId.md) |  | 
**Stream** | Pointer to [**[]SessionStream**](SessionStream.md) |  | [optional] 
**Decision** | Pointer to [**PartDecision**](PartDecision.md) |  | [optional] 
**Selected** | Pointer to **bool** | Whether this part was selected. | [optional] 
**Bitrate** | Pointer to **int32** |  | [optional] 
**Height** | Pointer to **int32** |  | [optional] 
**Width** | Pointer to **int32** |  | [optional] 

## Methods

### NewSessionPart

`func NewSessionPart(id SessionPartId, ) *SessionPart`

NewSessionPart instantiates a new SessionPart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSessionPartWithDefaults

`func NewSessionPartWithDefaults() *SessionPart`

NewSessionPartWithDefaults instantiates a new SessionPart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessible

`func (o *SessionPart) GetAccessible() bool`

GetAccessible returns the Accessible field if non-nil, zero value otherwise.

### GetAccessibleOk

`func (o *SessionPart) GetAccessibleOk() (*bool, bool)`

GetAccessibleOk returns a tuple with the Accessible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessible

`func (o *SessionPart) SetAccessible(v bool)`

SetAccessible sets Accessible field to given value.

### HasAccessible

`func (o *SessionPart) HasAccessible() bool`

HasAccessible returns a boolean if a field has been set.

### GetAudioProfile

`func (o *SessionPart) GetAudioProfile() string`

GetAudioProfile returns the AudioProfile field if non-nil, zero value otherwise.

### GetAudioProfileOk

`func (o *SessionPart) GetAudioProfileOk() (*string, bool)`

GetAudioProfileOk returns a tuple with the AudioProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioProfile

`func (o *SessionPart) SetAudioProfile(v string)`

SetAudioProfile sets AudioProfile field to given value.

### HasAudioProfile

`func (o *SessionPart) HasAudioProfile() bool`

HasAudioProfile returns a boolean if a field has been set.

### GetContainer

`func (o *SessionPart) GetContainer() string`

GetContainer returns the Container field if non-nil, zero value otherwise.

### GetContainerOk

`func (o *SessionPart) GetContainerOk() (*string, bool)`

GetContainerOk returns a tuple with the Container field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainer

`func (o *SessionPart) SetContainer(v string)`

SetContainer sets Container field to given value.

### HasContainer

`func (o *SessionPart) HasContainer() bool`

HasContainer returns a boolean if a field has been set.

### GetDeepAnalysisVersion

`func (o *SessionPart) GetDeepAnalysisVersion() int32`

GetDeepAnalysisVersion returns the DeepAnalysisVersion field if non-nil, zero value otherwise.

### GetDeepAnalysisVersionOk

`func (o *SessionPart) GetDeepAnalysisVersionOk() (*int32, bool)`

GetDeepAnalysisVersionOk returns a tuple with the DeepAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeepAnalysisVersion

`func (o *SessionPart) SetDeepAnalysisVersion(v int32)`

SetDeepAnalysisVersion sets DeepAnalysisVersion field to given value.

### HasDeepAnalysisVersion

`func (o *SessionPart) HasDeepAnalysisVersion() bool`

HasDeepAnalysisVersion returns a boolean if a field has been set.

### GetDuration

`func (o *SessionPart) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *SessionPart) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *SessionPart) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *SessionPart) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetExists

`func (o *SessionPart) GetExists() bool`

GetExists returns the Exists field if non-nil, zero value otherwise.

### GetExistsOk

`func (o *SessionPart) GetExistsOk() (*bool, bool)`

GetExistsOk returns a tuple with the Exists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExists

`func (o *SessionPart) SetExists(v bool)`

SetExists sets Exists field to given value.

### HasExists

`func (o *SessionPart) HasExists() bool`

HasExists returns a boolean if a field has been set.

### GetFile

`func (o *SessionPart) GetFile() string`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *SessionPart) GetFileOk() (*string, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *SessionPart) SetFile(v string)`

SetFile sets File field to given value.

### HasFile

`func (o *SessionPart) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetHas64bitOffsets

`func (o *SessionPart) GetHas64bitOffsets() bool`

GetHas64bitOffsets returns the Has64bitOffsets field if non-nil, zero value otherwise.

### GetHas64bitOffsetsOk

`func (o *SessionPart) GetHas64bitOffsetsOk() (*bool, bool)`

GetHas64bitOffsetsOk returns a tuple with the Has64bitOffsets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHas64bitOffsets

`func (o *SessionPart) SetHas64bitOffsets(v bool)`

SetHas64bitOffsets sets Has64bitOffsets field to given value.

### HasHas64bitOffsets

`func (o *SessionPart) HasHas64bitOffsets() bool`

HasHas64bitOffsets returns a boolean if a field has been set.

### GetIndexes

`func (o *SessionPart) GetIndexes() string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *SessionPart) GetIndexesOk() (*string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *SessionPart) SetIndexes(v string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *SessionPart) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetKey

`func (o *SessionPart) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *SessionPart) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *SessionPart) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *SessionPart) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetOptimizedForStreaming

`func (o *SessionPart) GetOptimizedForStreaming() bool`

GetOptimizedForStreaming returns the OptimizedForStreaming field if non-nil, zero value otherwise.

### GetOptimizedForStreamingOk

`func (o *SessionPart) GetOptimizedForStreamingOk() (*bool, bool)`

GetOptimizedForStreamingOk returns a tuple with the OptimizedForStreaming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizedForStreaming

`func (o *SessionPart) SetOptimizedForStreaming(v bool)`

SetOptimizedForStreaming sets OptimizedForStreaming field to given value.

### HasOptimizedForStreaming

`func (o *SessionPart) HasOptimizedForStreaming() bool`

HasOptimizedForStreaming returns a boolean if a field has been set.

### GetPacketLength

`func (o *SessionPart) GetPacketLength() int32`

GetPacketLength returns the PacketLength field if non-nil, zero value otherwise.

### GetPacketLengthOk

`func (o *SessionPart) GetPacketLengthOk() (*int32, bool)`

GetPacketLengthOk returns a tuple with the PacketLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketLength

`func (o *SessionPart) SetPacketLength(v int32)`

SetPacketLength sets PacketLength field to given value.

### HasPacketLength

`func (o *SessionPart) HasPacketLength() bool`

HasPacketLength returns a boolean if a field has been set.

### GetProtocol

`func (o *SessionPart) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *SessionPart) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *SessionPart) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *SessionPart) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetRequiredBandwidths

`func (o *SessionPart) GetRequiredBandwidths() string`

GetRequiredBandwidths returns the RequiredBandwidths field if non-nil, zero value otherwise.

### GetRequiredBandwidthsOk

`func (o *SessionPart) GetRequiredBandwidthsOk() (*string, bool)`

GetRequiredBandwidthsOk returns a tuple with the RequiredBandwidths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiredBandwidths

`func (o *SessionPart) SetRequiredBandwidths(v string)`

SetRequiredBandwidths sets RequiredBandwidths field to given value.

### HasRequiredBandwidths

`func (o *SessionPart) HasRequiredBandwidths() bool`

HasRequiredBandwidths returns a boolean if a field has been set.

### GetSize

`func (o *SessionPart) GetSize() int64`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *SessionPart) GetSizeOk() (*int64, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *SessionPart) SetSize(v int64)`

SetSize sets Size field to given value.

### HasSize

`func (o *SessionPart) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetSyncItemId

`func (o *SessionPart) GetSyncItemId() int32`

GetSyncItemId returns the SyncItemId field if non-nil, zero value otherwise.

### GetSyncItemIdOk

`func (o *SessionPart) GetSyncItemIdOk() (*int32, bool)`

GetSyncItemIdOk returns a tuple with the SyncItemId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncItemId

`func (o *SessionPart) SetSyncItemId(v int32)`

SetSyncItemId sets SyncItemId field to given value.

### HasSyncItemId

`func (o *SessionPart) HasSyncItemId() bool`

HasSyncItemId returns a boolean if a field has been set.

### GetSyncState

`func (o *SessionPart) GetSyncState() string`

GetSyncState returns the SyncState field if non-nil, zero value otherwise.

### GetSyncStateOk

`func (o *SessionPart) GetSyncStateOk() (*string, bool)`

GetSyncStateOk returns a tuple with the SyncState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncState

`func (o *SessionPart) SetSyncState(v string)`

SetSyncState sets SyncState field to given value.

### HasSyncState

`func (o *SessionPart) HasSyncState() bool`

HasSyncState returns a boolean if a field has been set.

### GetVideoProfile

`func (o *SessionPart) GetVideoProfile() string`

GetVideoProfile returns the VideoProfile field if non-nil, zero value otherwise.

### GetVideoProfileOk

`func (o *SessionPart) GetVideoProfileOk() (*string, bool)`

GetVideoProfileOk returns a tuple with the VideoProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoProfile

`func (o *SessionPart) SetVideoProfile(v string)`

SetVideoProfile sets VideoProfile field to given value.

### HasVideoProfile

`func (o *SessionPart) HasVideoProfile() bool`

HasVideoProfile returns a boolean if a field has been set.

### GetId

`func (o *SessionPart) GetId() SessionPartId`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SessionPart) GetIdOk() (*SessionPartId, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SessionPart) SetId(v SessionPartId)`

SetId sets Id field to given value.


### GetStream

`func (o *SessionPart) GetStream() []SessionStream`

GetStream returns the Stream field if non-nil, zero value otherwise.

### GetStreamOk

`func (o *SessionPart) GetStreamOk() (*[]SessionStream, bool)`

GetStreamOk returns a tuple with the Stream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStream

`func (o *SessionPart) SetStream(v []SessionStream)`

SetStream sets Stream field to given value.

### HasStream

`func (o *SessionPart) HasStream() bool`

HasStream returns a boolean if a field has been set.

### GetDecision

`func (o *SessionPart) GetDecision() PartDecision`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *SessionPart) GetDecisionOk() (*PartDecision, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *SessionPart) SetDecision(v PartDecision)`

SetDecision sets Decision field to given value.

### HasDecision

`func (o *SessionPart) HasDecision() bool`

HasDecision returns a boolean if a field has been set.

### GetSelected

`func (o *SessionPart) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *SessionPart) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *SessionPart) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *SessionPart) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetBitrate

`func (o *SessionPart) GetBitrate() int32`

GetBitrate returns the Bitrate field if non-nil, zero value otherwise.

### GetBitrateOk

`func (o *SessionPart) GetBitrateOk() (*int32, bool)`

GetBitrateOk returns a tuple with the Bitrate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBitrate

`func (o *SessionPart) SetBitrate(v int32)`

SetBitrate sets Bitrate field to given value.

### HasBitrate

`func (o *SessionPart) HasBitrate() bool`

HasBitrate returns a boolean if a field has been set.

### GetHeight

`func (o *SessionPart) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *SessionPart) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *SessionPart) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *SessionPart) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetWidth

`func (o *SessionPart) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *SessionPart) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *SessionPart) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *SessionPart) HasWidth() bool`

HasWidth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


