# ProgressResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Size** | Pointer to **int32** |  | [optional] 
**Video** | Pointer to [**[]Metadata**](Metadata.md) |  | [optional] 

## Methods

### NewProgressResponseMediaContainer

`func NewProgressResponseMediaContainer() *ProgressResponseMediaContainer`

NewProgressResponseMediaContainer instantiates a new ProgressResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressResponseMediaContainerWithDefaults

`func NewProgressResponseMediaContainerWithDefaults() *ProgressResponseMediaContainer`

NewProgressResponseMediaContainerWithDefaults instantiates a new ProgressResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSize

`func (o *ProgressResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *ProgressResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *ProgressResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *ProgressResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetVideo

`func (o *ProgressResponseMediaContainer) GetVideo() []Metadata`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *ProgressResponseMediaContainer) GetVideoOk() (*[]Metadata, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *ProgressResponseMediaContainer) SetVideo(v []Metadata)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *ProgressResponseMediaContainer) HasVideo() bool`

HasVideo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


