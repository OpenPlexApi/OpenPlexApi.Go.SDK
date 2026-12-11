# PingResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pong** | Pointer to **bool** | Ping acknowledgement observed in Plex.tv v2 JSON on 2026-12-05. | [optional] 

## Methods

### NewPingResponse

`func NewPingResponse() *PingResponse`

NewPingResponse instantiates a new PingResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPingResponseWithDefaults

`func NewPingResponseWithDefaults() *PingResponse`

NewPingResponseWithDefaults instantiates a new PingResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPong

`func (o *PingResponse) GetPong() bool`

GetPong returns the Pong field if non-nil, zero value otherwise.

### GetPongOk

`func (o *PingResponse) GetPongOk() (*bool, bool)`

GetPongOk returns a tuple with the Pong field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPong

`func (o *PingResponse) SetPong(v bool)`

SetPong sets Pong field to given value.

### HasPong

`func (o *PingResponse) HasPong() bool`

HasPong returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


