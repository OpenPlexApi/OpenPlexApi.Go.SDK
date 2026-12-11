# MyPlexPin

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Size** | Pointer to **int32** | Size attribute returned with the server-claim PIN. | [optional] 
**Code** | Pointer to **string** | PIN code issued for claiming this server. | [optional] 
**ClientID** | Pointer to **string** | Client identifier associated with the server-claim PIN; the wire name is clientID. | [optional] 

## Methods

### NewMyPlexPin

`func NewMyPlexPin() *MyPlexPin`

NewMyPlexPin instantiates a new MyPlexPin object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMyPlexPinWithDefaults

`func NewMyPlexPinWithDefaults() *MyPlexPin`

NewMyPlexPinWithDefaults instantiates a new MyPlexPin object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSize

`func (o *MyPlexPin) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MyPlexPin) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MyPlexPin) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MyPlexPin) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetCode

`func (o *MyPlexPin) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *MyPlexPin) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *MyPlexPin) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *MyPlexPin) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetClientID

`func (o *MyPlexPin) GetClientID() string`

GetClientID returns the ClientID field if non-nil, zero value otherwise.

### GetClientIDOk

`func (o *MyPlexPin) GetClientIDOk() (*string, bool)`

GetClientIDOk returns a tuple with the ClientID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientID

`func (o *MyPlexPin) SetClientID(v string)`

SetClientID sets ClientID field to given value.

### HasClientID

`func (o *MyPlexPin) HasClientID() bool`

HasClientID returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


