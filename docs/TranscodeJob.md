# TranscodeJob

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to [**TranscodeJobType**](TranscodeJobType.md) |  | [optional] 
**GeneratorID** | Pointer to **int32** |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**Progress** | Pointer to **float32** |  | [optional] 
**RatingKey** | Pointer to **string** |  | [optional] 
**Remaining** | Pointer to **int32** | The number of seconds remaining in this job | [optional] 
**Size** | Pointer to **int32** | The size of the result so far | [optional] 
**Speed** | Pointer to **float32** | The speed of the transcode; 1.0 means real-time | [optional] 
**TargetTagID** | Pointer to **int32** | The tag associated with the job.  This could be the tag containing the optimizer settings. | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 

## Methods

### NewTranscodeJob

`func NewTranscodeJob() *TranscodeJob`

NewTranscodeJob instantiates a new TranscodeJob object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTranscodeJobWithDefaults

`func NewTranscodeJobWithDefaults() *TranscodeJob`

NewTranscodeJobWithDefaults instantiates a new TranscodeJob object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *TranscodeJob) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *TranscodeJob) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *TranscodeJob) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *TranscodeJob) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *TranscodeJob) GetType() TranscodeJobType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TranscodeJob) GetTypeOk() (*TranscodeJobType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TranscodeJob) SetType(v TranscodeJobType)`

SetType sets Type field to given value.

### HasType

`func (o *TranscodeJob) HasType() bool`

HasType returns a boolean if a field has been set.

### GetGeneratorID

`func (o *TranscodeJob) GetGeneratorID() int32`

GetGeneratorID returns the GeneratorID field if non-nil, zero value otherwise.

### GetGeneratorIDOk

`func (o *TranscodeJob) GetGeneratorIDOk() (*int32, bool)`

GetGeneratorIDOk returns a tuple with the GeneratorID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratorID

`func (o *TranscodeJob) SetGeneratorID(v int32)`

SetGeneratorID sets GeneratorID field to given value.

### HasGeneratorID

`func (o *TranscodeJob) HasGeneratorID() bool`

HasGeneratorID returns a boolean if a field has been set.

### GetKey

`func (o *TranscodeJob) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *TranscodeJob) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *TranscodeJob) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *TranscodeJob) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetProgress

`func (o *TranscodeJob) GetProgress() float32`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *TranscodeJob) GetProgressOk() (*float32, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *TranscodeJob) SetProgress(v float32)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *TranscodeJob) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### GetRatingKey

`func (o *TranscodeJob) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *TranscodeJob) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *TranscodeJob) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *TranscodeJob) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetRemaining

`func (o *TranscodeJob) GetRemaining() int32`

GetRemaining returns the Remaining field if non-nil, zero value otherwise.

### GetRemainingOk

`func (o *TranscodeJob) GetRemainingOk() (*int32, bool)`

GetRemainingOk returns a tuple with the Remaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemaining

`func (o *TranscodeJob) SetRemaining(v int32)`

SetRemaining sets Remaining field to given value.

### HasRemaining

`func (o *TranscodeJob) HasRemaining() bool`

HasRemaining returns a boolean if a field has been set.

### GetSize

`func (o *TranscodeJob) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *TranscodeJob) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *TranscodeJob) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *TranscodeJob) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetSpeed

`func (o *TranscodeJob) GetSpeed() float32`

GetSpeed returns the Speed field if non-nil, zero value otherwise.

### GetSpeedOk

`func (o *TranscodeJob) GetSpeedOk() (*float32, bool)`

GetSpeedOk returns a tuple with the Speed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeed

`func (o *TranscodeJob) SetSpeed(v float32)`

SetSpeed sets Speed field to given value.

### HasSpeed

`func (o *TranscodeJob) HasSpeed() bool`

HasSpeed returns a boolean if a field has been set.

### GetTargetTagID

`func (o *TranscodeJob) GetTargetTagID() int32`

GetTargetTagID returns the TargetTagID field if non-nil, zero value otherwise.

### GetTargetTagIDOk

`func (o *TranscodeJob) GetTargetTagIDOk() (*int32, bool)`

GetTargetTagIDOk returns a tuple with the TargetTagID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetTagID

`func (o *TranscodeJob) SetTargetTagID(v int32)`

SetTargetTagID sets TargetTagID field to given value.

### HasTargetTagID

`func (o *TranscodeJob) HasTargetTagID() bool`

HasTargetTagID returns a boolean if a field has been set.

### GetThumb

`func (o *TranscodeJob) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *TranscodeJob) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *TranscodeJob) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *TranscodeJob) HasThumb() bool`

HasThumb returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


