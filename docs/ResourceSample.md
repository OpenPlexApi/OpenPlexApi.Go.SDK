# ResourceSample

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**At** | Pointer to **int64** | Time bin timestamp in Unix seconds. | [optional] 
**Timespan** | Pointer to **int32** | Statistics bin-size selector associated with the sample. | [optional] 
**HostCpuUtilization** | Pointer to **float32** | Host CPU utilization reported by PMS; no bound is inferred from sample values. | [optional] 
**HostMemoryUtilization** | Pointer to **float32** | Host memory utilization reported by PMS. | [optional] 
**ProcessCpuUtilization** | Pointer to **float32** | PMS process CPU utilization; no bound is inferred from sample values. | [optional] 
**ProcessMemoryUtilization** | Pointer to **float32** | PMS process memory utilization reported by PMS. | [optional] 

## Methods

### NewResourceSample

`func NewResourceSample() *ResourceSample`

NewResourceSample instantiates a new ResourceSample object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceSampleWithDefaults

`func NewResourceSampleWithDefaults() *ResourceSample`

NewResourceSampleWithDefaults instantiates a new ResourceSample object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAt

`func (o *ResourceSample) GetAt() int64`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *ResourceSample) GetAtOk() (*int64, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *ResourceSample) SetAt(v int64)`

SetAt sets At field to given value.

### HasAt

`func (o *ResourceSample) HasAt() bool`

HasAt returns a boolean if a field has been set.

### GetTimespan

`func (o *ResourceSample) GetTimespan() int32`

GetTimespan returns the Timespan field if non-nil, zero value otherwise.

### GetTimespanOk

`func (o *ResourceSample) GetTimespanOk() (*int32, bool)`

GetTimespanOk returns a tuple with the Timespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimespan

`func (o *ResourceSample) SetTimespan(v int32)`

SetTimespan sets Timespan field to given value.

### HasTimespan

`func (o *ResourceSample) HasTimespan() bool`

HasTimespan returns a boolean if a field has been set.

### GetHostCpuUtilization

`func (o *ResourceSample) GetHostCpuUtilization() float32`

GetHostCpuUtilization returns the HostCpuUtilization field if non-nil, zero value otherwise.

### GetHostCpuUtilizationOk

`func (o *ResourceSample) GetHostCpuUtilizationOk() (*float32, bool)`

GetHostCpuUtilizationOk returns a tuple with the HostCpuUtilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostCpuUtilization

`func (o *ResourceSample) SetHostCpuUtilization(v float32)`

SetHostCpuUtilization sets HostCpuUtilization field to given value.

### HasHostCpuUtilization

`func (o *ResourceSample) HasHostCpuUtilization() bool`

HasHostCpuUtilization returns a boolean if a field has been set.

### GetHostMemoryUtilization

`func (o *ResourceSample) GetHostMemoryUtilization() float32`

GetHostMemoryUtilization returns the HostMemoryUtilization field if non-nil, zero value otherwise.

### GetHostMemoryUtilizationOk

`func (o *ResourceSample) GetHostMemoryUtilizationOk() (*float32, bool)`

GetHostMemoryUtilizationOk returns a tuple with the HostMemoryUtilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostMemoryUtilization

`func (o *ResourceSample) SetHostMemoryUtilization(v float32)`

SetHostMemoryUtilization sets HostMemoryUtilization field to given value.

### HasHostMemoryUtilization

`func (o *ResourceSample) HasHostMemoryUtilization() bool`

HasHostMemoryUtilization returns a boolean if a field has been set.

### GetProcessCpuUtilization

`func (o *ResourceSample) GetProcessCpuUtilization() float32`

GetProcessCpuUtilization returns the ProcessCpuUtilization field if non-nil, zero value otherwise.

### GetProcessCpuUtilizationOk

`func (o *ResourceSample) GetProcessCpuUtilizationOk() (*float32, bool)`

GetProcessCpuUtilizationOk returns a tuple with the ProcessCpuUtilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessCpuUtilization

`func (o *ResourceSample) SetProcessCpuUtilization(v float32)`

SetProcessCpuUtilization sets ProcessCpuUtilization field to given value.

### HasProcessCpuUtilization

`func (o *ResourceSample) HasProcessCpuUtilization() bool`

HasProcessCpuUtilization returns a boolean if a field has been set.

### GetProcessMemoryUtilization

`func (o *ResourceSample) GetProcessMemoryUtilization() float32`

GetProcessMemoryUtilization returns the ProcessMemoryUtilization field if non-nil, zero value otherwise.

### GetProcessMemoryUtilizationOk

`func (o *ResourceSample) GetProcessMemoryUtilizationOk() (*float32, bool)`

GetProcessMemoryUtilizationOk returns a tuple with the ProcessMemoryUtilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMemoryUtilization

`func (o *ResourceSample) SetProcessMemoryUtilization(v float32)`

SetProcessMemoryUtilization sets ProcessMemoryUtilization field to given value.

### HasProcessMemoryUtilization

`func (o *ResourceSample) HasProcessMemoryUtilization() bool`

HasProcessMemoryUtilization returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


