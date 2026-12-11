# Connection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to **string** |  | [optional] 
**Local** | Pointer to **bool** | Indicates if the connection is the server&#39;s LAN address | [optional] 
**Port** | Pointer to **int32** |  | [optional] 
**Protocol** | Pointer to **string** |  | [optional] 
**Relay** | Pointer to **bool** | Indicates the connection is over a relayed connection | [optional] 
**Uri** | Pointer to **string** |  | [optional] 

## Methods

### NewConnection

`func NewConnection() *Connection`

NewConnection instantiates a new Connection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConnectionWithDefaults

`func NewConnectionWithDefaults() *Connection`

NewConnectionWithDefaults instantiates a new Connection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *Connection) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *Connection) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *Connection) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *Connection) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetLocal

`func (o *Connection) GetLocal() bool`

GetLocal returns the Local field if non-nil, zero value otherwise.

### GetLocalOk

`func (o *Connection) GetLocalOk() (*bool, bool)`

GetLocalOk returns a tuple with the Local field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocal

`func (o *Connection) SetLocal(v bool)`

SetLocal sets Local field to given value.

### HasLocal

`func (o *Connection) HasLocal() bool`

HasLocal returns a boolean if a field has been set.

### GetPort

`func (o *Connection) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *Connection) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *Connection) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *Connection) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetProtocol

`func (o *Connection) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *Connection) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *Connection) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *Connection) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetRelay

`func (o *Connection) GetRelay() bool`

GetRelay returns the Relay field if non-nil, zero value otherwise.

### GetRelayOk

`func (o *Connection) GetRelayOk() (*bool, bool)`

GetRelayOk returns a tuple with the Relay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelay

`func (o *Connection) SetRelay(v bool)`

SetRelay sets Relay field to given value.

### HasRelay

`func (o *Connection) HasRelay() bool`

HasRelay returns a boolean if a field has been set.

### GetUri

`func (o *Connection) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *Connection) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *Connection) SetUri(v string)`

SetUri sets Uri field to given value.

### HasUri

`func (o *Connection) HasUri() bool`

HasUri returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


