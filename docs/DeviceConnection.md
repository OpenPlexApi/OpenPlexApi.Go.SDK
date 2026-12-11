# DeviceConnection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | **string** |  | 
**IPv6** | **bool** | If the connection is using IPv6 | 
**Local** | **bool** |  | 
**Port** | **int32** | The port used for the connection. | 
**Protocol** | [**PlexDeviceConnectionProtocol**](PlexDeviceConnectionProtocol.md) |  | 
**Relay** | **bool** |  | 
**Uri** | **string** |  | 

## Methods

### NewDeviceConnection

`func NewDeviceConnection(address string, iPv6 bool, local bool, port int32, protocol PlexDeviceConnectionProtocol, relay bool, uri string, ) *DeviceConnection`

NewDeviceConnection instantiates a new DeviceConnection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceConnectionWithDefaults

`func NewDeviceConnectionWithDefaults() *DeviceConnection`

NewDeviceConnectionWithDefaults instantiates a new DeviceConnection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *DeviceConnection) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *DeviceConnection) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *DeviceConnection) SetAddress(v string)`

SetAddress sets Address field to given value.


### GetIPv6

`func (o *DeviceConnection) GetIPv6() bool`

GetIPv6 returns the IPv6 field if non-nil, zero value otherwise.

### GetIPv6Ok

`func (o *DeviceConnection) GetIPv6Ok() (*bool, bool)`

GetIPv6Ok returns a tuple with the IPv6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIPv6

`func (o *DeviceConnection) SetIPv6(v bool)`

SetIPv6 sets IPv6 field to given value.


### GetLocal

`func (o *DeviceConnection) GetLocal() bool`

GetLocal returns the Local field if non-nil, zero value otherwise.

### GetLocalOk

`func (o *DeviceConnection) GetLocalOk() (*bool, bool)`

GetLocalOk returns a tuple with the Local field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocal

`func (o *DeviceConnection) SetLocal(v bool)`

SetLocal sets Local field to given value.


### GetPort

`func (o *DeviceConnection) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *DeviceConnection) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *DeviceConnection) SetPort(v int32)`

SetPort sets Port field to given value.


### GetProtocol

`func (o *DeviceConnection) GetProtocol() PlexDeviceConnectionProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *DeviceConnection) GetProtocolOk() (*PlexDeviceConnectionProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *DeviceConnection) SetProtocol(v PlexDeviceConnectionProtocol)`

SetProtocol sets Protocol field to given value.


### GetRelay

`func (o *DeviceConnection) GetRelay() bool`

GetRelay returns the Relay field if non-nil, zero value otherwise.

### GetRelayOk

`func (o *DeviceConnection) GetRelayOk() (*bool, bool)`

GetRelayOk returns a tuple with the Relay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelay

`func (o *DeviceConnection) SetRelay(v bool)`

SetRelay sets Relay field to given value.


### GetUri

`func (o *DeviceConnection) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *DeviceConnection) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *DeviceConnection) SetUri(v string)`

SetUri sets Uri field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


