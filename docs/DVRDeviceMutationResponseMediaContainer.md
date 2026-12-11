# DVRDeviceMutationResponseMediaContainer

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

### NewDVRDeviceMutationResponseMediaContainer

`func NewDVRDeviceMutationResponseMediaContainer() *DVRDeviceMutationResponseMediaContainer`

NewDVRDeviceMutationResponseMediaContainer instantiates a new DVRDeviceMutationResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDVRDeviceMutationResponseMediaContainerWithDefaults

`func NewDVRDeviceMutationResponseMediaContainerWithDefaults() *DVRDeviceMutationResponseMediaContainer`

NewDVRDeviceMutationResponseMediaContainerWithDefaults instantiates a new DVRDeviceMutationResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *DVRDeviceMutationResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *DVRDeviceMutationResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *DVRDeviceMutationResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *DVRDeviceMutationResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *DVRDeviceMutationResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *DVRDeviceMutationResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *DVRDeviceMutationResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *DVRDeviceMutationResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *DVRDeviceMutationResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DVRDeviceMutationResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DVRDeviceMutationResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *DVRDeviceMutationResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *DVRDeviceMutationResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *DVRDeviceMutationResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *DVRDeviceMutationResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *DVRDeviceMutationResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetStatus

`func (o *DVRDeviceMutationResponseMediaContainer) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DVRDeviceMutationResponseMediaContainer) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DVRDeviceMutationResponseMediaContainer) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DVRDeviceMutationResponseMediaContainer) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *DVRDeviceMutationResponseMediaContainer) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DVRDeviceMutationResponseMediaContainer) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DVRDeviceMutationResponseMediaContainer) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DVRDeviceMutationResponseMediaContainer) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetDVR

`func (o *DVRDeviceMutationResponseMediaContainer) GetDVR() []DVR`

GetDVR returns the DVR field if non-nil, zero value otherwise.

### GetDVROk

`func (o *DVRDeviceMutationResponseMediaContainer) GetDVROk() (*[]DVR, bool)`

GetDVROk returns a tuple with the DVR field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDVR

`func (o *DVRDeviceMutationResponseMediaContainer) SetDVR(v []DVR)`

SetDVR sets DVR field to given value.

### HasDVR

`func (o *DVRDeviceMutationResponseMediaContainer) HasDVR() bool`

HasDVR returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


