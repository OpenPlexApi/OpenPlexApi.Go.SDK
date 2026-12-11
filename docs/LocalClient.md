# LocalClient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Host** | Pointer to **string** |  | [optional] 
**Address** | Pointer to **string** |  | [optional] 
**Port** | Pointer to **int32** |  | [optional] 
**MachineIdentifier** | Pointer to **string** |  | [optional] 
**Version** | Pointer to **string** |  | [optional] 
**Protocol** | Pointer to **string** |  | [optional] 
**Product** | Pointer to **string** |  | [optional] 
**DeviceClass** | Pointer to **string** |  | [optional] 
**ProtocolVersion** | Pointer to **string** |  | [optional] 
**ProtocolCapabilities** | Pointer to **string** | Comma-separated capabilities reported by the discovered player. | [optional] 

## Methods

### NewLocalClient

`func NewLocalClient() *LocalClient`

NewLocalClient instantiates a new LocalClient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalClientWithDefaults

`func NewLocalClientWithDefaults() *LocalClient`

NewLocalClientWithDefaults instantiates a new LocalClient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *LocalClient) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *LocalClient) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *LocalClient) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *LocalClient) HasName() bool`

HasName returns a boolean if a field has been set.

### GetHost

`func (o *LocalClient) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *LocalClient) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *LocalClient) SetHost(v string)`

SetHost sets Host field to given value.

### HasHost

`func (o *LocalClient) HasHost() bool`

HasHost returns a boolean if a field has been set.

### GetAddress

`func (o *LocalClient) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *LocalClient) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *LocalClient) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *LocalClient) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetPort

`func (o *LocalClient) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *LocalClient) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *LocalClient) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *LocalClient) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *LocalClient) GetMachineIdentifier() string`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *LocalClient) GetMachineIdentifierOk() (*string, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *LocalClient) SetMachineIdentifier(v string)`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *LocalClient) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### GetVersion

`func (o *LocalClient) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *LocalClient) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *LocalClient) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *LocalClient) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetProtocol

`func (o *LocalClient) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *LocalClient) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *LocalClient) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *LocalClient) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetProduct

`func (o *LocalClient) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *LocalClient) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *LocalClient) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *LocalClient) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetDeviceClass

`func (o *LocalClient) GetDeviceClass() string`

GetDeviceClass returns the DeviceClass field if non-nil, zero value otherwise.

### GetDeviceClassOk

`func (o *LocalClient) GetDeviceClassOk() (*string, bool)`

GetDeviceClassOk returns a tuple with the DeviceClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceClass

`func (o *LocalClient) SetDeviceClass(v string)`

SetDeviceClass sets DeviceClass field to given value.

### HasDeviceClass

`func (o *LocalClient) HasDeviceClass() bool`

HasDeviceClass returns a boolean if a field has been set.

### GetProtocolVersion

`func (o *LocalClient) GetProtocolVersion() string`

GetProtocolVersion returns the ProtocolVersion field if non-nil, zero value otherwise.

### GetProtocolVersionOk

`func (o *LocalClient) GetProtocolVersionOk() (*string, bool)`

GetProtocolVersionOk returns a tuple with the ProtocolVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolVersion

`func (o *LocalClient) SetProtocolVersion(v string)`

SetProtocolVersion sets ProtocolVersion field to given value.

### HasProtocolVersion

`func (o *LocalClient) HasProtocolVersion() bool`

HasProtocolVersion returns a boolean if a field has been set.

### GetProtocolCapabilities

`func (o *LocalClient) GetProtocolCapabilities() string`

GetProtocolCapabilities returns the ProtocolCapabilities field if non-nil, zero value otherwise.

### GetProtocolCapabilitiesOk

`func (o *LocalClient) GetProtocolCapabilitiesOk() (*string, bool)`

GetProtocolCapabilitiesOk returns a tuple with the ProtocolCapabilities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolCapabilities

`func (o *LocalClient) SetProtocolCapabilities(v string)`

SetProtocolCapabilities sets ProtocolCapabilities field to given value.

### HasProtocolCapabilities

`func (o *LocalClient) HasProtocolCapabilities() bool`

HasProtocolCapabilities returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


