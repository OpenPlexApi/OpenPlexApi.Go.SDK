# MediaGrabbersResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MediaGrabber** | Pointer to [**[]MediaGrabber**](MediaGrabber.md) |  | [optional] 

## Methods

### NewMediaGrabbersResponseMediaContainer

`func NewMediaGrabbersResponseMediaContainer() *MediaGrabbersResponseMediaContainer`

NewMediaGrabbersResponseMediaContainer instantiates a new MediaGrabbersResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaGrabbersResponseMediaContainerWithDefaults

`func NewMediaGrabbersResponseMediaContainerWithDefaults() *MediaGrabbersResponseMediaContainer`

NewMediaGrabbersResponseMediaContainerWithDefaults instantiates a new MediaGrabbersResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaGrabbersResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaGrabbersResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaGrabbersResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaGrabbersResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaGrabbersResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaGrabbersResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaGrabbersResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaGrabbersResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaGrabbersResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaGrabbersResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaGrabbersResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaGrabbersResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaGrabbersResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaGrabbersResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaGrabbersResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaGrabbersResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMediaGrabber

`func (o *MediaGrabbersResponseMediaContainer) GetMediaGrabber() []MediaGrabber`

GetMediaGrabber returns the MediaGrabber field if non-nil, zero value otherwise.

### GetMediaGrabberOk

`func (o *MediaGrabbersResponseMediaContainer) GetMediaGrabberOk() (*[]MediaGrabber, bool)`

GetMediaGrabberOk returns a tuple with the MediaGrabber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaGrabber

`func (o *MediaGrabbersResponseMediaContainer) SetMediaGrabber(v []MediaGrabber)`

SetMediaGrabber sets MediaGrabber field to given value.

### HasMediaGrabber

`func (o *MediaGrabbersResponseMediaContainer) HasMediaGrabber() bool`

HasMediaGrabber returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


