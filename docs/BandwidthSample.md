# BandwidthSample

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountID** | Pointer to **int32** | Server-local account identifier associated with the traffic. | [optional] 
**DeviceID** | Pointer to **int32** | Device identifier associated with the traffic. | [optional] 
**At** | Pointer to **int64** | Time bin timestamp in Unix seconds. | [optional] 
**Bytes** | Pointer to **int64** | Bytes transferred in this statistics record. | [optional] 
**Lan** | Pointer to **bool** | Whether traffic was local. JSON response encoding is boolean, distinct from the integer query filter. | [optional] 
**Timespan** | Pointer to **int32** | Statistics bin-size selector associated with the sample. | [optional] 

## Methods

### NewBandwidthSample

`func NewBandwidthSample() *BandwidthSample`

NewBandwidthSample instantiates a new BandwidthSample object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBandwidthSampleWithDefaults

`func NewBandwidthSampleWithDefaults() *BandwidthSample`

NewBandwidthSampleWithDefaults instantiates a new BandwidthSample object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountID

`func (o *BandwidthSample) GetAccountID() int32`

GetAccountID returns the AccountID field if non-nil, zero value otherwise.

### GetAccountIDOk

`func (o *BandwidthSample) GetAccountIDOk() (*int32, bool)`

GetAccountIDOk returns a tuple with the AccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountID

`func (o *BandwidthSample) SetAccountID(v int32)`

SetAccountID sets AccountID field to given value.

### HasAccountID

`func (o *BandwidthSample) HasAccountID() bool`

HasAccountID returns a boolean if a field has been set.

### GetDeviceID

`func (o *BandwidthSample) GetDeviceID() int32`

GetDeviceID returns the DeviceID field if non-nil, zero value otherwise.

### GetDeviceIDOk

`func (o *BandwidthSample) GetDeviceIDOk() (*int32, bool)`

GetDeviceIDOk returns a tuple with the DeviceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceID

`func (o *BandwidthSample) SetDeviceID(v int32)`

SetDeviceID sets DeviceID field to given value.

### HasDeviceID

`func (o *BandwidthSample) HasDeviceID() bool`

HasDeviceID returns a boolean if a field has been set.

### GetAt

`func (o *BandwidthSample) GetAt() int64`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *BandwidthSample) GetAtOk() (*int64, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *BandwidthSample) SetAt(v int64)`

SetAt sets At field to given value.

### HasAt

`func (o *BandwidthSample) HasAt() bool`

HasAt returns a boolean if a field has been set.

### GetBytes

`func (o *BandwidthSample) GetBytes() int64`

GetBytes returns the Bytes field if non-nil, zero value otherwise.

### GetBytesOk

`func (o *BandwidthSample) GetBytesOk() (*int64, bool)`

GetBytesOk returns a tuple with the Bytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBytes

`func (o *BandwidthSample) SetBytes(v int64)`

SetBytes sets Bytes field to given value.

### HasBytes

`func (o *BandwidthSample) HasBytes() bool`

HasBytes returns a boolean if a field has been set.

### GetLan

`func (o *BandwidthSample) GetLan() bool`

GetLan returns the Lan field if non-nil, zero value otherwise.

### GetLanOk

`func (o *BandwidthSample) GetLanOk() (*bool, bool)`

GetLanOk returns a tuple with the Lan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLan

`func (o *BandwidthSample) SetLan(v bool)`

SetLan sets Lan field to given value.

### HasLan

`func (o *BandwidthSample) HasLan() bool`

HasLan returns a boolean if a field has been set.

### GetTimespan

`func (o *BandwidthSample) GetTimespan() int32`

GetTimespan returns the Timespan field if non-nil, zero value otherwise.

### GetTimespanOk

`func (o *BandwidthSample) GetTimespanOk() (*int32, bool)`

GetTimespanOk returns a tuple with the Timespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimespan

`func (o *BandwidthSample) SetTimespan(v int32)`

SetTimespan sets Timespan field to given value.

### HasTimespan

`func (o *BandwidthSample) HasTimespan() bool`

HasTimespan returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


