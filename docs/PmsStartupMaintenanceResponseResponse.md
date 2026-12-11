# PmsStartupMaintenanceResponseResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **int32** |  | 
**Title** | **string** |  | 
**Status** | **string** | Localized message for display, not a stable identifier. | 
**State** | **string** | Stable startup state, such as genericStartup or databaseMigration. | 
**Phase** | Pointer to **string** | Work phase when reported, such as migrating or optimizing. | [optional] 
**Step** | Pointer to **int32** | Current step, counting from one, when reported. | [optional] 
**TotalSteps** | Pointer to **int32** |  | [optional] 
**Progress** | Pointer to **int32** |  | [optional] 
**Elapsed** | Pointer to **int32** | Seconds elapsed while the task is reporting progress. | [optional] 

## Methods

### NewPmsStartupMaintenanceResponseResponse

`func NewPmsStartupMaintenanceResponseResponse(code int32, title string, status string, state string, ) *PmsStartupMaintenanceResponseResponse`

NewPmsStartupMaintenanceResponseResponse instantiates a new PmsStartupMaintenanceResponseResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPmsStartupMaintenanceResponseResponseWithDefaults

`func NewPmsStartupMaintenanceResponseResponseWithDefaults() *PmsStartupMaintenanceResponseResponse`

NewPmsStartupMaintenanceResponseResponseWithDefaults instantiates a new PmsStartupMaintenanceResponseResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *PmsStartupMaintenanceResponseResponse) GetCode() int32`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *PmsStartupMaintenanceResponseResponse) GetCodeOk() (*int32, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *PmsStartupMaintenanceResponseResponse) SetCode(v int32)`

SetCode sets Code field to given value.


### GetTitle

`func (o *PmsStartupMaintenanceResponseResponse) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PmsStartupMaintenanceResponseResponse) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PmsStartupMaintenanceResponseResponse) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetStatus

`func (o *PmsStartupMaintenanceResponseResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PmsStartupMaintenanceResponseResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PmsStartupMaintenanceResponseResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetState

`func (o *PmsStartupMaintenanceResponseResponse) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *PmsStartupMaintenanceResponseResponse) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *PmsStartupMaintenanceResponseResponse) SetState(v string)`

SetState sets State field to given value.


### GetPhase

`func (o *PmsStartupMaintenanceResponseResponse) GetPhase() string`

GetPhase returns the Phase field if non-nil, zero value otherwise.

### GetPhaseOk

`func (o *PmsStartupMaintenanceResponseResponse) GetPhaseOk() (*string, bool)`

GetPhaseOk returns a tuple with the Phase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhase

`func (o *PmsStartupMaintenanceResponseResponse) SetPhase(v string)`

SetPhase sets Phase field to given value.

### HasPhase

`func (o *PmsStartupMaintenanceResponseResponse) HasPhase() bool`

HasPhase returns a boolean if a field has been set.

### GetStep

`func (o *PmsStartupMaintenanceResponseResponse) GetStep() int32`

GetStep returns the Step field if non-nil, zero value otherwise.

### GetStepOk

`func (o *PmsStartupMaintenanceResponseResponse) GetStepOk() (*int32, bool)`

GetStepOk returns a tuple with the Step field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStep

`func (o *PmsStartupMaintenanceResponseResponse) SetStep(v int32)`

SetStep sets Step field to given value.

### HasStep

`func (o *PmsStartupMaintenanceResponseResponse) HasStep() bool`

HasStep returns a boolean if a field has been set.

### GetTotalSteps

`func (o *PmsStartupMaintenanceResponseResponse) GetTotalSteps() int32`

GetTotalSteps returns the TotalSteps field if non-nil, zero value otherwise.

### GetTotalStepsOk

`func (o *PmsStartupMaintenanceResponseResponse) GetTotalStepsOk() (*int32, bool)`

GetTotalStepsOk returns a tuple with the TotalSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSteps

`func (o *PmsStartupMaintenanceResponseResponse) SetTotalSteps(v int32)`

SetTotalSteps sets TotalSteps field to given value.

### HasTotalSteps

`func (o *PmsStartupMaintenanceResponseResponse) HasTotalSteps() bool`

HasTotalSteps returns a boolean if a field has been set.

### GetProgress

`func (o *PmsStartupMaintenanceResponseResponse) GetProgress() int32`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *PmsStartupMaintenanceResponseResponse) GetProgressOk() (*int32, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *PmsStartupMaintenanceResponseResponse) SetProgress(v int32)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *PmsStartupMaintenanceResponseResponse) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### GetElapsed

`func (o *PmsStartupMaintenanceResponseResponse) GetElapsed() int32`

GetElapsed returns the Elapsed field if non-nil, zero value otherwise.

### GetElapsedOk

`func (o *PmsStartupMaintenanceResponseResponse) GetElapsedOk() (*int32, bool)`

GetElapsedOk returns a tuple with the Elapsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElapsed

`func (o *PmsStartupMaintenanceResponseResponse) SetElapsed(v int32)`

SetElapsed sets Elapsed field to given value.

### HasElapsed

`func (o *PmsStartupMaintenanceResponseResponse) HasElapsed() bool`

HasElapsed returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


