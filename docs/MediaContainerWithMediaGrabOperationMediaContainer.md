# MediaContainerWithMediaGrabOperationMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MediaGrabOperation** | Pointer to [**[]MediaGrabOperation**](MediaGrabOperation.md) |  | [optional] 

## Methods

### NewMediaContainerWithMediaGrabOperationMediaContainer

`func NewMediaContainerWithMediaGrabOperationMediaContainer() *MediaContainerWithMediaGrabOperationMediaContainer`

NewMediaContainerWithMediaGrabOperationMediaContainer instantiates a new MediaContainerWithMediaGrabOperationMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithMediaGrabOperationMediaContainerWithDefaults

`func NewMediaContainerWithMediaGrabOperationMediaContainerWithDefaults() *MediaContainerWithMediaGrabOperationMediaContainer`

NewMediaContainerWithMediaGrabOperationMediaContainerWithDefaults instantiates a new MediaContainerWithMediaGrabOperationMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMediaGrabOperation

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetMediaGrabOperation() []MediaGrabOperation`

GetMediaGrabOperation returns the MediaGrabOperation field if non-nil, zero value otherwise.

### GetMediaGrabOperationOk

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) GetMediaGrabOperationOk() (*[]MediaGrabOperation, bool)`

GetMediaGrabOperationOk returns a tuple with the MediaGrabOperation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaGrabOperation

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) SetMediaGrabOperation(v []MediaGrabOperation)`

SetMediaGrabOperation sets MediaGrabOperation field to given value.

### HasMediaGrabOperation

`func (o *MediaContainerWithMediaGrabOperationMediaContainer) HasMediaGrabOperation() bool`

HasMediaGrabOperation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


