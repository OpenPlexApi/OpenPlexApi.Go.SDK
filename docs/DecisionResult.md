# DecisionResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DirectPlayDecisionCode** | Pointer to **int32** |  | [optional] 
**DirectPlayDecisionText** | Pointer to **string** |  | [optional] 
**GeneralDecisionCode** | Pointer to **int32** | Overall playback decision. The 1xxx range indicates playback can succeed; 2xxx indicates a general error, 3xxx a direct-play error, and 4xxx a transcode error. | [optional] 
**GeneralDecisionText** | Pointer to **string** | Text accompanying the overall playback decision. | [optional] 
**MdeDecisionCode** | Pointer to **int32** | The status of the playback evaluation when the client indicates &#x60;hasMDE&#x3D;1&#x60;. | [optional] 
**MdeDecisionText** | Pointer to **string** | Text accompanying the playback evaluation code. | [optional] 
**TranscodeDecisionCode** | Pointer to **int32** |  | [optional] 
**TranscodeDecisionText** | Pointer to **string** |  | [optional] 
**AvailableBandwidth** | Pointer to **int32** | The maximum bitrate set when the item was added to the queue. | [optional] 

## Methods

### NewDecisionResult

`func NewDecisionResult() *DecisionResult`

NewDecisionResult instantiates a new DecisionResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDecisionResultWithDefaults

`func NewDecisionResultWithDefaults() *DecisionResult`

NewDecisionResultWithDefaults instantiates a new DecisionResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDirectPlayDecisionCode

`func (o *DecisionResult) GetDirectPlayDecisionCode() int32`

GetDirectPlayDecisionCode returns the DirectPlayDecisionCode field if non-nil, zero value otherwise.

### GetDirectPlayDecisionCodeOk

`func (o *DecisionResult) GetDirectPlayDecisionCodeOk() (*int32, bool)`

GetDirectPlayDecisionCodeOk returns a tuple with the DirectPlayDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectPlayDecisionCode

`func (o *DecisionResult) SetDirectPlayDecisionCode(v int32)`

SetDirectPlayDecisionCode sets DirectPlayDecisionCode field to given value.

### HasDirectPlayDecisionCode

`func (o *DecisionResult) HasDirectPlayDecisionCode() bool`

HasDirectPlayDecisionCode returns a boolean if a field has been set.

### GetDirectPlayDecisionText

`func (o *DecisionResult) GetDirectPlayDecisionText() string`

GetDirectPlayDecisionText returns the DirectPlayDecisionText field if non-nil, zero value otherwise.

### GetDirectPlayDecisionTextOk

`func (o *DecisionResult) GetDirectPlayDecisionTextOk() (*string, bool)`

GetDirectPlayDecisionTextOk returns a tuple with the DirectPlayDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectPlayDecisionText

`func (o *DecisionResult) SetDirectPlayDecisionText(v string)`

SetDirectPlayDecisionText sets DirectPlayDecisionText field to given value.

### HasDirectPlayDecisionText

`func (o *DecisionResult) HasDirectPlayDecisionText() bool`

HasDirectPlayDecisionText returns a boolean if a field has been set.

### GetGeneralDecisionCode

`func (o *DecisionResult) GetGeneralDecisionCode() int32`

GetGeneralDecisionCode returns the GeneralDecisionCode field if non-nil, zero value otherwise.

### GetGeneralDecisionCodeOk

`func (o *DecisionResult) GetGeneralDecisionCodeOk() (*int32, bool)`

GetGeneralDecisionCodeOk returns a tuple with the GeneralDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneralDecisionCode

`func (o *DecisionResult) SetGeneralDecisionCode(v int32)`

SetGeneralDecisionCode sets GeneralDecisionCode field to given value.

### HasGeneralDecisionCode

`func (o *DecisionResult) HasGeneralDecisionCode() bool`

HasGeneralDecisionCode returns a boolean if a field has been set.

### GetGeneralDecisionText

`func (o *DecisionResult) GetGeneralDecisionText() string`

GetGeneralDecisionText returns the GeneralDecisionText field if non-nil, zero value otherwise.

### GetGeneralDecisionTextOk

`func (o *DecisionResult) GetGeneralDecisionTextOk() (*string, bool)`

GetGeneralDecisionTextOk returns a tuple with the GeneralDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneralDecisionText

`func (o *DecisionResult) SetGeneralDecisionText(v string)`

SetGeneralDecisionText sets GeneralDecisionText field to given value.

### HasGeneralDecisionText

`func (o *DecisionResult) HasGeneralDecisionText() bool`

HasGeneralDecisionText returns a boolean if a field has been set.

### GetMdeDecisionCode

`func (o *DecisionResult) GetMdeDecisionCode() int32`

GetMdeDecisionCode returns the MdeDecisionCode field if non-nil, zero value otherwise.

### GetMdeDecisionCodeOk

`func (o *DecisionResult) GetMdeDecisionCodeOk() (*int32, bool)`

GetMdeDecisionCodeOk returns a tuple with the MdeDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMdeDecisionCode

`func (o *DecisionResult) SetMdeDecisionCode(v int32)`

SetMdeDecisionCode sets MdeDecisionCode field to given value.

### HasMdeDecisionCode

`func (o *DecisionResult) HasMdeDecisionCode() bool`

HasMdeDecisionCode returns a boolean if a field has been set.

### GetMdeDecisionText

`func (o *DecisionResult) GetMdeDecisionText() string`

GetMdeDecisionText returns the MdeDecisionText field if non-nil, zero value otherwise.

### GetMdeDecisionTextOk

`func (o *DecisionResult) GetMdeDecisionTextOk() (*string, bool)`

GetMdeDecisionTextOk returns a tuple with the MdeDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMdeDecisionText

`func (o *DecisionResult) SetMdeDecisionText(v string)`

SetMdeDecisionText sets MdeDecisionText field to given value.

### HasMdeDecisionText

`func (o *DecisionResult) HasMdeDecisionText() bool`

HasMdeDecisionText returns a boolean if a field has been set.

### GetTranscodeDecisionCode

`func (o *DecisionResult) GetTranscodeDecisionCode() int32`

GetTranscodeDecisionCode returns the TranscodeDecisionCode field if non-nil, zero value otherwise.

### GetTranscodeDecisionCodeOk

`func (o *DecisionResult) GetTranscodeDecisionCodeOk() (*int32, bool)`

GetTranscodeDecisionCodeOk returns a tuple with the TranscodeDecisionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeDecisionCode

`func (o *DecisionResult) SetTranscodeDecisionCode(v int32)`

SetTranscodeDecisionCode sets TranscodeDecisionCode field to given value.

### HasTranscodeDecisionCode

`func (o *DecisionResult) HasTranscodeDecisionCode() bool`

HasTranscodeDecisionCode returns a boolean if a field has been set.

### GetTranscodeDecisionText

`func (o *DecisionResult) GetTranscodeDecisionText() string`

GetTranscodeDecisionText returns the TranscodeDecisionText field if non-nil, zero value otherwise.

### GetTranscodeDecisionTextOk

`func (o *DecisionResult) GetTranscodeDecisionTextOk() (*string, bool)`

GetTranscodeDecisionTextOk returns a tuple with the TranscodeDecisionText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeDecisionText

`func (o *DecisionResult) SetTranscodeDecisionText(v string)`

SetTranscodeDecisionText sets TranscodeDecisionText field to given value.

### HasTranscodeDecisionText

`func (o *DecisionResult) HasTranscodeDecisionText() bool`

HasTranscodeDecisionText returns a boolean if a field has been set.

### GetAvailableBandwidth

`func (o *DecisionResult) GetAvailableBandwidth() int32`

GetAvailableBandwidth returns the AvailableBandwidth field if non-nil, zero value otherwise.

### GetAvailableBandwidthOk

`func (o *DecisionResult) GetAvailableBandwidthOk() (*int32, bool)`

GetAvailableBandwidthOk returns a tuple with the AvailableBandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableBandwidth

`func (o *DecisionResult) SetAvailableBandwidth(v int32)`

SetAvailableBandwidth sets AvailableBandwidth field to given value.

### HasAvailableBandwidth

`func (o *DecisionResult) HasAvailableBandwidth() bool`

HasAvailableBandwidth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


