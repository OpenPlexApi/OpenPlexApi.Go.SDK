# MediaContainerWithHubsMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Hub** | Pointer to [**[]Hub**](Hub.md) |  | [optional] 

## Methods

### NewMediaContainerWithHubsMediaContainer

`func NewMediaContainerWithHubsMediaContainer() *MediaContainerWithHubsMediaContainer`

NewMediaContainerWithHubsMediaContainer instantiates a new MediaContainerWithHubsMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaContainerWithHubsMediaContainerWithDefaults

`func NewMediaContainerWithHubsMediaContainerWithDefaults() *MediaContainerWithHubsMediaContainer`

NewMediaContainerWithHubsMediaContainerWithDefaults instantiates a new MediaContainerWithHubsMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MediaContainerWithHubsMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MediaContainerWithHubsMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MediaContainerWithHubsMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MediaContainerWithHubsMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MediaContainerWithHubsMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MediaContainerWithHubsMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MediaContainerWithHubsMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MediaContainerWithHubsMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MediaContainerWithHubsMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MediaContainerWithHubsMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MediaContainerWithHubsMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MediaContainerWithHubsMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MediaContainerWithHubsMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MediaContainerWithHubsMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MediaContainerWithHubsMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MediaContainerWithHubsMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetHub

`func (o *MediaContainerWithHubsMediaContainer) GetHub() []Hub`

GetHub returns the Hub field if non-nil, zero value otherwise.

### GetHubOk

`func (o *MediaContainerWithHubsMediaContainer) GetHubOk() (*[]Hub, bool)`

GetHubOk returns a tuple with the Hub field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHub

`func (o *MediaContainerWithHubsMediaContainer) SetHub(v []Hub)`

SetHub sets Hub field to given value.

### HasHub

`func (o *MediaContainerWithHubsMediaContainer) HasHub() bool`

HasHub returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


