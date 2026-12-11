# Bandwidth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bandwidth** | Pointer to **int32** | The bandwidth at this time in kbps | [optional] 
**Resolution** | Pointer to **string** | The user-friendly resolution at this time | [optional] 
**Time** | Pointer to **int32** | Media playback time where this bandwidth started | [optional] 

## Methods

### NewBandwidth

`func NewBandwidth() *Bandwidth`

NewBandwidth instantiates a new Bandwidth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBandwidthWithDefaults

`func NewBandwidthWithDefaults() *Bandwidth`

NewBandwidthWithDefaults instantiates a new Bandwidth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBandwidth

`func (o *Bandwidth) GetBandwidth() int32`

GetBandwidth returns the Bandwidth field if non-nil, zero value otherwise.

### GetBandwidthOk

`func (o *Bandwidth) GetBandwidthOk() (*int32, bool)`

GetBandwidthOk returns a tuple with the Bandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidth

`func (o *Bandwidth) SetBandwidth(v int32)`

SetBandwidth sets Bandwidth field to given value.

### HasBandwidth

`func (o *Bandwidth) HasBandwidth() bool`

HasBandwidth returns a boolean if a field has been set.

### GetResolution

`func (o *Bandwidth) GetResolution() string`

GetResolution returns the Resolution field if non-nil, zero value otherwise.

### GetResolutionOk

`func (o *Bandwidth) GetResolutionOk() (*string, bool)`

GetResolutionOk returns a tuple with the Resolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolution

`func (o *Bandwidth) SetResolution(v string)`

SetResolution sets Resolution field to given value.

### HasResolution

`func (o *Bandwidth) HasResolution() bool`

HasResolution returns a boolean if a field has been set.

### GetTime

`func (o *Bandwidth) GetTime() int32`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *Bandwidth) GetTimeOk() (*int32, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *Bandwidth) SetTime(v int32)`

SetTime sets Time field to given value.

### HasTime

`func (o *Bandwidth) HasTime() bool`

HasTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


