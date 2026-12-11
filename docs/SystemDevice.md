# SystemDevice

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | Unique device ID. | [optional] 
**Name** | Pointer to **string** | Human-readable device name. | [optional] 
**Platform** | Pointer to **string** | Platform reported for the client device recorded by PMS. | [optional] 
**ClientIdentifier** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 

## Methods

### NewSystemDevice

`func NewSystemDevice() *SystemDevice`

NewSystemDevice instantiates a new SystemDevice object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSystemDeviceWithDefaults

`func NewSystemDeviceWithDefaults() *SystemDevice`

NewSystemDeviceWithDefaults instantiates a new SystemDevice object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SystemDevice) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SystemDevice) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SystemDevice) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *SystemDevice) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SystemDevice) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SystemDevice) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SystemDevice) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SystemDevice) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPlatform

`func (o *SystemDevice) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *SystemDevice) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *SystemDevice) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *SystemDevice) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetClientIdentifier

`func (o *SystemDevice) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *SystemDevice) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *SystemDevice) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.

### HasClientIdentifier

`func (o *SystemDevice) HasClientIdentifier() bool`

HasClientIdentifier returns a boolean if a field has been set.

### GetCreatedAt

`func (o *SystemDevice) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SystemDevice) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SystemDevice) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *SystemDevice) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


