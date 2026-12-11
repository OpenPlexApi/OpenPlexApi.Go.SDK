# ConnectionInfoWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Device** | Pointer to [**ConnectionInfo**](ConnectionInfo.md) |  | [optional] 

## Methods

### NewConnectionInfoWrapper

`func NewConnectionInfoWrapper() *ConnectionInfoWrapper`

NewConnectionInfoWrapper instantiates a new ConnectionInfoWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConnectionInfoWrapperWithDefaults

`func NewConnectionInfoWrapperWithDefaults() *ConnectionInfoWrapper`

NewConnectionInfoWrapperWithDefaults instantiates a new ConnectionInfoWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDevice

`func (o *ConnectionInfoWrapper) GetDevice() ConnectionInfo`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *ConnectionInfoWrapper) GetDeviceOk() (*ConnectionInfo, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *ConnectionInfoWrapper) SetDevice(v ConnectionInfo)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *ConnectionInfoWrapper) HasDevice() bool`

HasDevice returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


