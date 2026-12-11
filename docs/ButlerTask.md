# ButlerTask

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | A user-friendly title of the task | [optional] 
**Description** | Pointer to **string** | A user-friendly description of the task | [optional] 
**Enabled** | Pointer to **bool** | Whether this task is enabled or not | [optional] 
**Interval** | Pointer to **int32** | The interval (in days) of when this task is run.  A value of 1 is run every day, 7 is every week, etc. | [optional] 
**Name** | Pointer to **string** | The name of the task | [optional] 
**ScheduleRandomized** | Pointer to **bool** | Indicates whether the timing of the task is randomized within the butler interval | [optional] 

## Methods

### NewButlerTask

`func NewButlerTask() *ButlerTask`

NewButlerTask instantiates a new ButlerTask object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewButlerTaskWithDefaults

`func NewButlerTaskWithDefaults() *ButlerTask`

NewButlerTaskWithDefaults instantiates a new ButlerTask object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ButlerTask) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ButlerTask) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ButlerTask) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ButlerTask) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *ButlerTask) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ButlerTask) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ButlerTask) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ButlerTask) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *ButlerTask) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ButlerTask) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ButlerTask) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ButlerTask) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetInterval

`func (o *ButlerTask) GetInterval() int32`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *ButlerTask) GetIntervalOk() (*int32, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *ButlerTask) SetInterval(v int32)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *ButlerTask) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetName

`func (o *ButlerTask) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ButlerTask) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ButlerTask) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ButlerTask) HasName() bool`

HasName returns a boolean if a field has been set.

### GetScheduleRandomized

`func (o *ButlerTask) GetScheduleRandomized() bool`

GetScheduleRandomized returns the ScheduleRandomized field if non-nil, zero value otherwise.

### GetScheduleRandomizedOk

`func (o *ButlerTask) GetScheduleRandomizedOk() (*bool, bool)`

GetScheduleRandomizedOk returns a tuple with the ScheduleRandomized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleRandomized

`func (o *ButlerTask) SetScheduleRandomized(v bool)`

SetScheduleRandomized sets ScheduleRandomized field to given value.

### HasScheduleRandomized

`func (o *ButlerTask) HasScheduleRandomized() bool`

HasScheduleRandomized returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


