# ServerDvrResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Status** | Pointer to **int32** | A status indicator. If present and non-zero, indicates an error. | [optional] 
**Message** | Pointer to **string** | Message associated with the container status, typically describing an error. | [optional] 
**DVR** | Pointer to [**[]DVR**](DVR.md) |  | [optional] 

## Methods

### NewServerDvrResponseMediaContainer

`func NewServerDvrResponseMediaContainer() *ServerDvrResponseMediaContainer`

NewServerDvrResponseMediaContainer instantiates a new ServerDvrResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServerDvrResponseMediaContainerWithDefaults

`func NewServerDvrResponseMediaContainerWithDefaults() *ServerDvrResponseMediaContainer`

NewServerDvrResponseMediaContainerWithDefaults instantiates a new ServerDvrResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *ServerDvrResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *ServerDvrResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *ServerDvrResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *ServerDvrResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *ServerDvrResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *ServerDvrResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *ServerDvrResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *ServerDvrResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *ServerDvrResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *ServerDvrResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *ServerDvrResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *ServerDvrResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *ServerDvrResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *ServerDvrResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *ServerDvrResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *ServerDvrResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetStatus

`func (o *ServerDvrResponseMediaContainer) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ServerDvrResponseMediaContainer) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ServerDvrResponseMediaContainer) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ServerDvrResponseMediaContainer) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *ServerDvrResponseMediaContainer) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ServerDvrResponseMediaContainer) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ServerDvrResponseMediaContainer) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ServerDvrResponseMediaContainer) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetDVR

`func (o *ServerDvrResponseMediaContainer) GetDVR() []DVR`

GetDVR returns the DVR field if non-nil, zero value otherwise.

### GetDVROk

`func (o *ServerDvrResponseMediaContainer) GetDVROk() (*[]DVR, bool)`

GetDVROk returns a tuple with the DVR field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDVR

`func (o *ServerDvrResponseMediaContainer) SetDVR(v []DVR)`

SetDVR sets DVR field to given value.

### HasDVR

`func (o *ServerDvrResponseMediaContainer) HasDVR() bool`

HasDVR returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


