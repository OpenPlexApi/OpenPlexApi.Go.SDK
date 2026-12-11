# DVRListResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Status** | Pointer to **int32** | A status indicator. If present and non-zero, indicates an error. | [optional] 
**Message** | Pointer to **string** | Message associated with the container status, typically describing an error. | [optional] 
**Dvr** | Pointer to [**[]DVR**](DVR.md) |  | [optional] 

## Methods

### NewDVRListResponseMediaContainer

`func NewDVRListResponseMediaContainer() *DVRListResponseMediaContainer`

NewDVRListResponseMediaContainer instantiates a new DVRListResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDVRListResponseMediaContainerWithDefaults

`func NewDVRListResponseMediaContainerWithDefaults() *DVRListResponseMediaContainer`

NewDVRListResponseMediaContainerWithDefaults instantiates a new DVRListResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *DVRListResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *DVRListResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *DVRListResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *DVRListResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *DVRListResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *DVRListResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *DVRListResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *DVRListResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *DVRListResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *DVRListResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *DVRListResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *DVRListResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *DVRListResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *DVRListResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *DVRListResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *DVRListResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetStatus

`func (o *DVRListResponseMediaContainer) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DVRListResponseMediaContainer) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DVRListResponseMediaContainer) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DVRListResponseMediaContainer) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *DVRListResponseMediaContainer) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DVRListResponseMediaContainer) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DVRListResponseMediaContainer) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DVRListResponseMediaContainer) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetDvr

`func (o *DVRListResponseMediaContainer) GetDvr() []DVR`

GetDvr returns the Dvr field if non-nil, zero value otherwise.

### GetDvrOk

`func (o *DVRListResponseMediaContainer) GetDvrOk() (*[]DVR, bool)`

GetDvrOk returns a tuple with the Dvr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDvr

`func (o *DVRListResponseMediaContainer) SetDvr(v []DVR)`

SetDvr sets Dvr field to given value.

### HasDvr

`func (o *DVRListResponseMediaContainer) HasDvr() bool`

HasDvr returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


