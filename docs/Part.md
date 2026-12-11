# Part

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
**Stream** | Pointer to [**[]Stream**](Stream.md) |  | [optional] 

## Methods

### NewPart

`func NewPart() *Part`

NewPart instantiates a new Part object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPartWithDefaults

`func NewPartWithDefaults() *Part`

NewPartWithDefaults instantiates a new Part object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessible

`func (o *Part) GetAccessible() bool`

GetAccessible returns the Accessible field if non-nil, zero value otherwise.

### GetAccessibleOk

`func (o *Part) GetAccessibleOk() (*bool, bool)`

GetAccessibleOk returns a tuple with the Accessible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessible

`func (o *Part) SetAccessible(v bool)`

SetAccessible sets Accessible field to given value.

### HasAccessible

`func (o *Part) HasAccessible() bool`

HasAccessible returns a boolean if a field has been set.

### GetAudioProfile

`func (o *Part) GetAudioProfile() string`

GetAudioProfile returns the AudioProfile field if non-nil, zero value otherwise.

### GetAudioProfileOk

`func (o *Part) GetAudioProfileOk() (*string, bool)`

GetAudioProfileOk returns a tuple with the AudioProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioProfile

`func (o *Part) SetAudioProfile(v string)`

SetAudioProfile sets AudioProfile field to given value.

### HasAudioProfile

`func (o *Part) HasAudioProfile() bool`

HasAudioProfile returns a boolean if a field has been set.

### GetContainer

`func (o *Part) GetContainer() string`

GetContainer returns the Container field if non-nil, zero value otherwise.

### GetContainerOk

`func (o *Part) GetContainerOk() (*string, bool)`

GetContainerOk returns a tuple with the Container field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainer

`func (o *Part) SetContainer(v string)`

SetContainer sets Container field to given value.

### HasContainer

`func (o *Part) HasContainer() bool`

HasContainer returns a boolean if a field has been set.

### GetDeepAnalysisVersion

`func (o *Part) GetDeepAnalysisVersion() int32`

GetDeepAnalysisVersion returns the DeepAnalysisVersion field if non-nil, zero value otherwise.

### GetDeepAnalysisVersionOk

`func (o *Part) GetDeepAnalysisVersionOk() (*int32, bool)`

GetDeepAnalysisVersionOk returns a tuple with the DeepAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeepAnalysisVersion

`func (o *Part) SetDeepAnalysisVersion(v int32)`

SetDeepAnalysisVersion sets DeepAnalysisVersion field to given value.

### HasDeepAnalysisVersion

`func (o *Part) HasDeepAnalysisVersion() bool`

HasDeepAnalysisVersion returns a boolean if a field has been set.

### GetDuration

`func (o *Part) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *Part) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *Part) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *Part) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetExists

`func (o *Part) GetExists() bool`

GetExists returns the Exists field if non-nil, zero value otherwise.

### GetExistsOk

`func (o *Part) GetExistsOk() (*bool, bool)`

GetExistsOk returns a tuple with the Exists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExists

`func (o *Part) SetExists(v bool)`

SetExists sets Exists field to given value.

### HasExists

`func (o *Part) HasExists() bool`

HasExists returns a boolean if a field has been set.

### GetFile

`func (o *Part) GetFile() string`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *Part) GetFileOk() (*string, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *Part) SetFile(v string)`

SetFile sets File field to given value.

### HasFile

`func (o *Part) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetHas64bitOffsets

`func (o *Part) GetHas64bitOffsets() bool`

GetHas64bitOffsets returns the Has64bitOffsets field if non-nil, zero value otherwise.

### GetHas64bitOffsetsOk

`func (o *Part) GetHas64bitOffsetsOk() (*bool, bool)`

GetHas64bitOffsetsOk returns a tuple with the Has64bitOffsets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHas64bitOffsets

`func (o *Part) SetHas64bitOffsets(v bool)`

SetHas64bitOffsets sets Has64bitOffsets field to given value.

### HasHas64bitOffsets

`func (o *Part) HasHas64bitOffsets() bool`

HasHas64bitOffsets returns a boolean if a field has been set.

### GetIndexes

`func (o *Part) GetIndexes() string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *Part) GetIndexesOk() (*string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *Part) SetIndexes(v string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *Part) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetKey

`func (o *Part) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Part) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Part) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Part) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetOptimizedForStreaming

`func (o *Part) GetOptimizedForStreaming() bool`

GetOptimizedForStreaming returns the OptimizedForStreaming field if non-nil, zero value otherwise.

### GetOptimizedForStreamingOk

`func (o *Part) GetOptimizedForStreamingOk() (*bool, bool)`

GetOptimizedForStreamingOk returns a tuple with the OptimizedForStreaming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizedForStreaming

`func (o *Part) SetOptimizedForStreaming(v bool)`

SetOptimizedForStreaming sets OptimizedForStreaming field to given value.

### HasOptimizedForStreaming

`func (o *Part) HasOptimizedForStreaming() bool`

HasOptimizedForStreaming returns a boolean if a field has been set.

### GetPacketLength

`func (o *Part) GetPacketLength() int32`

GetPacketLength returns the PacketLength field if non-nil, zero value otherwise.

### GetPacketLengthOk

`func (o *Part) GetPacketLengthOk() (*int32, bool)`

GetPacketLengthOk returns a tuple with the PacketLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketLength

`func (o *Part) SetPacketLength(v int32)`

SetPacketLength sets PacketLength field to given value.

### HasPacketLength

`func (o *Part) HasPacketLength() bool`

HasPacketLength returns a boolean if a field has been set.

### GetProtocol

`func (o *Part) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *Part) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *Part) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *Part) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetRequiredBandwidths

`func (o *Part) GetRequiredBandwidths() string`

GetRequiredBandwidths returns the RequiredBandwidths field if non-nil, zero value otherwise.

### GetRequiredBandwidthsOk

`func (o *Part) GetRequiredBandwidthsOk() (*string, bool)`

GetRequiredBandwidthsOk returns a tuple with the RequiredBandwidths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiredBandwidths

`func (o *Part) SetRequiredBandwidths(v string)`

SetRequiredBandwidths sets RequiredBandwidths field to given value.

### HasRequiredBandwidths

`func (o *Part) HasRequiredBandwidths() bool`

HasRequiredBandwidths returns a boolean if a field has been set.

### GetSize

`func (o *Part) GetSize() int64`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *Part) GetSizeOk() (*int64, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *Part) SetSize(v int64)`

SetSize sets Size field to given value.

### HasSize

`func (o *Part) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetSyncItemId

`func (o *Part) GetSyncItemId() int32`

GetSyncItemId returns the SyncItemId field if non-nil, zero value otherwise.

### GetSyncItemIdOk

`func (o *Part) GetSyncItemIdOk() (*int32, bool)`

GetSyncItemIdOk returns a tuple with the SyncItemId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncItemId

`func (o *Part) SetSyncItemId(v int32)`

SetSyncItemId sets SyncItemId field to given value.

### HasSyncItemId

`func (o *Part) HasSyncItemId() bool`

HasSyncItemId returns a boolean if a field has been set.

### GetSyncState

`func (o *Part) GetSyncState() string`

GetSyncState returns the SyncState field if non-nil, zero value otherwise.

### GetSyncStateOk

`func (o *Part) GetSyncStateOk() (*string, bool)`

GetSyncStateOk returns a tuple with the SyncState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncState

`func (o *Part) SetSyncState(v string)`

SetSyncState sets SyncState field to given value.

### HasSyncState

`func (o *Part) HasSyncState() bool`

HasSyncState returns a boolean if a field has been set.

### GetVideoProfile

`func (o *Part) GetVideoProfile() string`

GetVideoProfile returns the VideoProfile field if non-nil, zero value otherwise.

### GetVideoProfileOk

`func (o *Part) GetVideoProfileOk() (*string, bool)`

GetVideoProfileOk returns a tuple with the VideoProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoProfile

`func (o *Part) SetVideoProfile(v string)`

SetVideoProfile sets VideoProfile field to given value.

### HasVideoProfile

`func (o *Part) HasVideoProfile() bool`

HasVideoProfile returns a boolean if a field has been set.

### GetId

`func (o *Part) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Part) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Part) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *Part) HasId() bool`

HasId returns a boolean if a field has been set.

### GetStream

`func (o *Part) GetStream() []Stream`

GetStream returns the Stream field if non-nil, zero value otherwise.

### GetStreamOk

`func (o *Part) GetStreamOk() (*[]Stream, bool)`

GetStreamOk returns a tuple with the Stream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStream

`func (o *Part) SetStream(v []Stream)`

SetStream sets Stream field to given value.

### HasStream

`func (o *Part) HasStream() bool`

HasStream returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


