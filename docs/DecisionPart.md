# DecisionPart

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
**Id** | Pointer to **int64** |  | [optional] 
**Stream** | Pointer to [**[]DecisionStream**](DecisionStream.md) |  | [optional] 
**Decision** | Pointer to [**PartDecision**](PartDecision.md) |  | [optional] 
**Selected** | Pointer to **bool** | Whether this part was selected. | [optional] 

## Methods

### NewDecisionPart

`func NewDecisionPart() *DecisionPart`

NewDecisionPart instantiates a new DecisionPart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDecisionPartWithDefaults

`func NewDecisionPartWithDefaults() *DecisionPart`

NewDecisionPartWithDefaults instantiates a new DecisionPart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessible

`func (o *DecisionPart) GetAccessible() bool`

GetAccessible returns the Accessible field if non-nil, zero value otherwise.

### GetAccessibleOk

`func (o *DecisionPart) GetAccessibleOk() (*bool, bool)`

GetAccessibleOk returns a tuple with the Accessible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessible

`func (o *DecisionPart) SetAccessible(v bool)`

SetAccessible sets Accessible field to given value.

### HasAccessible

`func (o *DecisionPart) HasAccessible() bool`

HasAccessible returns a boolean if a field has been set.

### GetAudioProfile

`func (o *DecisionPart) GetAudioProfile() string`

GetAudioProfile returns the AudioProfile field if non-nil, zero value otherwise.

### GetAudioProfileOk

`func (o *DecisionPart) GetAudioProfileOk() (*string, bool)`

GetAudioProfileOk returns a tuple with the AudioProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioProfile

`func (o *DecisionPart) SetAudioProfile(v string)`

SetAudioProfile sets AudioProfile field to given value.

### HasAudioProfile

`func (o *DecisionPart) HasAudioProfile() bool`

HasAudioProfile returns a boolean if a field has been set.

### GetContainer

`func (o *DecisionPart) GetContainer() string`

GetContainer returns the Container field if non-nil, zero value otherwise.

### GetContainerOk

`func (o *DecisionPart) GetContainerOk() (*string, bool)`

GetContainerOk returns a tuple with the Container field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainer

`func (o *DecisionPart) SetContainer(v string)`

SetContainer sets Container field to given value.

### HasContainer

`func (o *DecisionPart) HasContainer() bool`

HasContainer returns a boolean if a field has been set.

### GetDeepAnalysisVersion

`func (o *DecisionPart) GetDeepAnalysisVersion() int32`

GetDeepAnalysisVersion returns the DeepAnalysisVersion field if non-nil, zero value otherwise.

### GetDeepAnalysisVersionOk

`func (o *DecisionPart) GetDeepAnalysisVersionOk() (*int32, bool)`

GetDeepAnalysisVersionOk returns a tuple with the DeepAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeepAnalysisVersion

`func (o *DecisionPart) SetDeepAnalysisVersion(v int32)`

SetDeepAnalysisVersion sets DeepAnalysisVersion field to given value.

### HasDeepAnalysisVersion

`func (o *DecisionPart) HasDeepAnalysisVersion() bool`

HasDeepAnalysisVersion returns a boolean if a field has been set.

### GetDuration

`func (o *DecisionPart) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *DecisionPart) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *DecisionPart) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *DecisionPart) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetExists

`func (o *DecisionPart) GetExists() bool`

GetExists returns the Exists field if non-nil, zero value otherwise.

### GetExistsOk

`func (o *DecisionPart) GetExistsOk() (*bool, bool)`

GetExistsOk returns a tuple with the Exists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExists

`func (o *DecisionPart) SetExists(v bool)`

SetExists sets Exists field to given value.

### HasExists

`func (o *DecisionPart) HasExists() bool`

HasExists returns a boolean if a field has been set.

### GetFile

`func (o *DecisionPart) GetFile() string`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *DecisionPart) GetFileOk() (*string, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *DecisionPart) SetFile(v string)`

SetFile sets File field to given value.

### HasFile

`func (o *DecisionPart) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetHas64bitOffsets

`func (o *DecisionPart) GetHas64bitOffsets() bool`

GetHas64bitOffsets returns the Has64bitOffsets field if non-nil, zero value otherwise.

### GetHas64bitOffsetsOk

`func (o *DecisionPart) GetHas64bitOffsetsOk() (*bool, bool)`

GetHas64bitOffsetsOk returns a tuple with the Has64bitOffsets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHas64bitOffsets

`func (o *DecisionPart) SetHas64bitOffsets(v bool)`

SetHas64bitOffsets sets Has64bitOffsets field to given value.

### HasHas64bitOffsets

`func (o *DecisionPart) HasHas64bitOffsets() bool`

HasHas64bitOffsets returns a boolean if a field has been set.

### GetIndexes

`func (o *DecisionPart) GetIndexes() string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *DecisionPart) GetIndexesOk() (*string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *DecisionPart) SetIndexes(v string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *DecisionPart) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetKey

`func (o *DecisionPart) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DecisionPart) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DecisionPart) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *DecisionPart) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetOptimizedForStreaming

`func (o *DecisionPart) GetOptimizedForStreaming() bool`

GetOptimizedForStreaming returns the OptimizedForStreaming field if non-nil, zero value otherwise.

### GetOptimizedForStreamingOk

`func (o *DecisionPart) GetOptimizedForStreamingOk() (*bool, bool)`

GetOptimizedForStreamingOk returns a tuple with the OptimizedForStreaming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizedForStreaming

`func (o *DecisionPart) SetOptimizedForStreaming(v bool)`

SetOptimizedForStreaming sets OptimizedForStreaming field to given value.

### HasOptimizedForStreaming

`func (o *DecisionPart) HasOptimizedForStreaming() bool`

HasOptimizedForStreaming returns a boolean if a field has been set.

### GetPacketLength

`func (o *DecisionPart) GetPacketLength() int32`

GetPacketLength returns the PacketLength field if non-nil, zero value otherwise.

### GetPacketLengthOk

`func (o *DecisionPart) GetPacketLengthOk() (*int32, bool)`

GetPacketLengthOk returns a tuple with the PacketLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketLength

`func (o *DecisionPart) SetPacketLength(v int32)`

SetPacketLength sets PacketLength field to given value.

### HasPacketLength

`func (o *DecisionPart) HasPacketLength() bool`

HasPacketLength returns a boolean if a field has been set.

### GetProtocol

`func (o *DecisionPart) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *DecisionPart) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *DecisionPart) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *DecisionPart) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetRequiredBandwidths

`func (o *DecisionPart) GetRequiredBandwidths() string`

GetRequiredBandwidths returns the RequiredBandwidths field if non-nil, zero value otherwise.

### GetRequiredBandwidthsOk

`func (o *DecisionPart) GetRequiredBandwidthsOk() (*string, bool)`

GetRequiredBandwidthsOk returns a tuple with the RequiredBandwidths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiredBandwidths

`func (o *DecisionPart) SetRequiredBandwidths(v string)`

SetRequiredBandwidths sets RequiredBandwidths field to given value.

### HasRequiredBandwidths

`func (o *DecisionPart) HasRequiredBandwidths() bool`

HasRequiredBandwidths returns a boolean if a field has been set.

### GetSize

`func (o *DecisionPart) GetSize() int64`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DecisionPart) GetSizeOk() (*int64, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DecisionPart) SetSize(v int64)`

SetSize sets Size field to given value.

### HasSize

`func (o *DecisionPart) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetSyncItemId

`func (o *DecisionPart) GetSyncItemId() int32`

GetSyncItemId returns the SyncItemId field if non-nil, zero value otherwise.

### GetSyncItemIdOk

`func (o *DecisionPart) GetSyncItemIdOk() (*int32, bool)`

GetSyncItemIdOk returns a tuple with the SyncItemId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncItemId

`func (o *DecisionPart) SetSyncItemId(v int32)`

SetSyncItemId sets SyncItemId field to given value.

### HasSyncItemId

`func (o *DecisionPart) HasSyncItemId() bool`

HasSyncItemId returns a boolean if a field has been set.

### GetSyncState

`func (o *DecisionPart) GetSyncState() string`

GetSyncState returns the SyncState field if non-nil, zero value otherwise.

### GetSyncStateOk

`func (o *DecisionPart) GetSyncStateOk() (*string, bool)`

GetSyncStateOk returns a tuple with the SyncState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncState

`func (o *DecisionPart) SetSyncState(v string)`

SetSyncState sets SyncState field to given value.

### HasSyncState

`func (o *DecisionPart) HasSyncState() bool`

HasSyncState returns a boolean if a field has been set.

### GetVideoProfile

`func (o *DecisionPart) GetVideoProfile() string`

GetVideoProfile returns the VideoProfile field if non-nil, zero value otherwise.

### GetVideoProfileOk

`func (o *DecisionPart) GetVideoProfileOk() (*string, bool)`

GetVideoProfileOk returns a tuple with the VideoProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoProfile

`func (o *DecisionPart) SetVideoProfile(v string)`

SetVideoProfile sets VideoProfile field to given value.

### HasVideoProfile

`func (o *DecisionPart) HasVideoProfile() bool`

HasVideoProfile returns a boolean if a field has been set.

### GetId

`func (o *DecisionPart) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DecisionPart) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DecisionPart) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *DecisionPart) HasId() bool`

HasId returns a boolean if a field has been set.

### GetStream

`func (o *DecisionPart) GetStream() []DecisionStream`

GetStream returns the Stream field if non-nil, zero value otherwise.

### GetStreamOk

`func (o *DecisionPart) GetStreamOk() (*[]DecisionStream, bool)`

GetStreamOk returns a tuple with the Stream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStream

`func (o *DecisionPart) SetStream(v []DecisionStream)`

SetStream sets Stream field to given value.

### HasStream

`func (o *DecisionPart) HasStream() bool`

HasStream returns a boolean if a field has been set.

### GetDecision

`func (o *DecisionPart) GetDecision() PartDecision`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *DecisionPart) GetDecisionOk() (*PartDecision, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *DecisionPart) SetDecision(v PartDecision)`

SetDecision sets Decision field to given value.

### HasDecision

`func (o *DecisionPart) HasDecision() bool`

HasDecision returns a boolean if a field has been set.

### GetSelected

`func (o *DecisionPart) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *DecisionPart) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *DecisionPart) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *DecisionPart) HasSelected() bool`

HasSelected returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


