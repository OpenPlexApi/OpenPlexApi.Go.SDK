# MediaContainerWithDecisionMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**DirectPlayDecisionCode** | Pointer to **int32** |  | [optional] 
**DirectPlayDecisionText** | Pointer to **string** |  | [optional] 
**GeneralDecisionCode** | Pointer to **int32** | Overall playback decision. The 1xxx range indicates playback can succeed; 2xxx indicates a general error, 3xxx a direct-play error, and 4xxx a transcode error. | [optional] 
**GeneralDecisionText** | Pointer to **string** | Text accompanying the overall playback decision. | [optional] 
**MdeDecisionCode** | Pointer to **int32** | The status of the playback evaluation when the client indicates &#x60;hasMDE&#x3D;1&#x60;. | [optional] 
**MdeDecisionText** | Pointer to **string** | Text accompanying the playback evaluation code. | [optional] 
**TranscodeDecisionCode** | Pointer to **int32** |  | [optional] 
**TranscodeDecisionText** | Pointer to **string** |  | [optional] 
**AvailableBandwidth** | Pointer to **int32** | The maximum available bitrate when the decision was rendered. | [optional] 
**Metadata** | Pointer to [**[]DecisionMetadata**](DecisionMetadata.md) |  | [optional] 

## Methods

### NewMediaContainerWithDecisionMediaContainer

`func NewMediaContainerWithDecisionMediaContainer() *MediaContainerWithDecisionMediaContainer`

NewMediaContainerWithDecisionMediaContainer instantiates a new MediaContainerWithDecisionMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithDecisionMediaContainerWithDefaults

`func NewMediaContainerWithDecisionMediaContainerWithDefaults() *MediaContainerWithDecisionMediaContainer`

NewMediaContainerWithDecisionMediaContainerWithDefaults instantiates a new MediaContainerWithDecisionMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithDecisionMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithDecisionMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithDecisionMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithDecisionMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithDecisionMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithDecisionMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithDecisionMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithDecisionMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithDecisionMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithDecisionMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithDecisionMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithDecisionMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithDecisionMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithDecisionMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithDecisionMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithDecisionMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetDirectPlayDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) GetDirectPlayDecisionCode() int32`

GetDirectPlayDecisionCode returns the DirectPlayDecisionCode field if non-nil, zero value otherwise.

### GetDirectPlayDecisionCodeOk

`func (o *MediaContainerWithDecisionMediaContainer) GetDirectPlayDecisionCodeOk() (*int32, bool)`

GetDirectPlayDecisionCodeOk returns a tuple with the DirectPlayDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectPlayDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) SetDirectPlayDecisionCode(v int32)`

SetDirectPlayDecisionCode sets DirectPlayDecisionCode field to given value.

### HasDirectPlayDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) HasDirectPlayDecisionCode() bool`

HasDirectPlayDecisionCode returns a boolean if a field has been set.

### GetDirectPlayDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) GetDirectPlayDecisionText() string`

GetDirectPlayDecisionText returns the DirectPlayDecisionText field if non-nil, zero value otherwise.

### GetDirectPlayDecisionTextOk

`func (o *MediaContainerWithDecisionMediaContainer) GetDirectPlayDecisionTextOk() (*string, bool)`

GetDirectPlayDecisionTextOk returns a tuple with the DirectPlayDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectPlayDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) SetDirectPlayDecisionText(v string)`

SetDirectPlayDecisionText sets DirectPlayDecisionText field to given value.

### HasDirectPlayDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) HasDirectPlayDecisionText() bool`

HasDirectPlayDecisionText returns a boolean if a field has been set.

### GetGeneralDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) GetGeneralDecisionCode() int32`

GetGeneralDecisionCode returns the GeneralDecisionCode field if non-nil, zero value otherwise.

### GetGeneralDecisionCodeOk

`func (o *MediaContainerWithDecisionMediaContainer) GetGeneralDecisionCodeOk() (*int32, bool)`

GetGeneralDecisionCodeOk returns a tuple with the GeneralDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneralDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) SetGeneralDecisionCode(v int32)`

SetGeneralDecisionCode sets GeneralDecisionCode field to given value.

### HasGeneralDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) HasGeneralDecisionCode() bool`

HasGeneralDecisionCode returns a boolean if a field has been set.

### GetGeneralDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) GetGeneralDecisionText() string`

GetGeneralDecisionText returns the GeneralDecisionText field if non-nil, zero value otherwise.

### GetGeneralDecisionTextOk

`func (o *MediaContainerWithDecisionMediaContainer) GetGeneralDecisionTextOk() (*string, bool)`

GetGeneralDecisionTextOk returns a tuple with the GeneralDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneralDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) SetGeneralDecisionText(v string)`

SetGeneralDecisionText sets GeneralDecisionText field to given value.

### HasGeneralDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) HasGeneralDecisionText() bool`

HasGeneralDecisionText returns a boolean if a field has been set.

### GetMdeDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) GetMdeDecisionCode() int32`

GetMdeDecisionCode returns the MdeDecisionCode field if non-nil, zero value otherwise.

### GetMdeDecisionCodeOk

`func (o *MediaContainerWithDecisionMediaContainer) GetMdeDecisionCodeOk() (*int32, bool)`

GetMdeDecisionCodeOk returns a tuple with the MdeDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMdeDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) SetMdeDecisionCode(v int32)`

SetMdeDecisionCode sets MdeDecisionCode field to given value.

### HasMdeDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) HasMdeDecisionCode() bool`

HasMdeDecisionCode returns a boolean if a field has been set.

### GetMdeDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) GetMdeDecisionText() string`

GetMdeDecisionText returns the MdeDecisionText field if non-nil, zero value otherwise.

### GetMdeDecisionTextOk

`func (o *MediaContainerWithDecisionMediaContainer) GetMdeDecisionTextOk() (*string, bool)`

GetMdeDecisionTextOk returns a tuple with the MdeDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMdeDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) SetMdeDecisionText(v string)`

SetMdeDecisionText sets MdeDecisionText field to given value.

### HasMdeDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) HasMdeDecisionText() bool`

HasMdeDecisionText returns a boolean if a field has been set.

### GetTranscodeDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) GetTranscodeDecisionCode() int32`

GetTranscodeDecisionCode returns the TranscodeDecisionCode field if non-nil, zero value otherwise.

### GetTranscodeDecisionCodeOk

`func (o *MediaContainerWithDecisionMediaContainer) GetTranscodeDecisionCodeOk() (*int32, bool)`

GetTranscodeDecisionCodeOk returns a tuple with the TranscodeDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) SetTranscodeDecisionCode(v int32)`

SetTranscodeDecisionCode sets TranscodeDecisionCode field to given value.

### HasTranscodeDecisionCode

`func (o *MediaContainerWithDecisionMediaContainer) HasTranscodeDecisionCode() bool`

HasTranscodeDecisionCode returns a boolean if a field has been set.

### GetTranscodeDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) GetTranscodeDecisionText() string`

GetTranscodeDecisionText returns the TranscodeDecisionText field if non-nil, zero value otherwise.

### GetTranscodeDecisionTextOk

`func (o *MediaContainerWithDecisionMediaContainer) GetTranscodeDecisionTextOk() (*string, bool)`

GetTranscodeDecisionTextOk returns a tuple with the TranscodeDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) SetTranscodeDecisionText(v string)`

SetTranscodeDecisionText sets TranscodeDecisionText field to given value.

### HasTranscodeDecisionText

`func (o *MediaContainerWithDecisionMediaContainer) HasTranscodeDecisionText() bool`

HasTranscodeDecisionText returns a boolean if a field has been set.

### GetAvailableBandwidth

`func (o *MediaContainerWithDecisionMediaContainer) GetAvailableBandwidth() int32`

GetAvailableBandwidth returns the AvailableBandwidth field if non-nil, zero value otherwise.

### GetAvailableBandwidthOk

`func (o *MediaContainerWithDecisionMediaContainer) GetAvailableBandwidthOk() (*int32, bool)`

GetAvailableBandwidthOk returns a tuple with the AvailableBandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableBandwidth

`func (o *MediaContainerWithDecisionMediaContainer) SetAvailableBandwidth(v int32)`

SetAvailableBandwidth sets AvailableBandwidth field to given value.

### HasAvailableBandwidth

`func (o *MediaContainerWithDecisionMediaContainer) HasAvailableBandwidth() bool`

HasAvailableBandwidth returns a boolean if a field has been set.

### GetMetadata

`func (o *MediaContainerWithDecisionMediaContainer) GetMetadata() []DecisionMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MediaContainerWithDecisionMediaContainer) GetMetadataOk() (*[]DecisionMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MediaContainerWithDecisionMediaContainer) SetMetadata(v []DecisionMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MediaContainerWithDecisionMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


