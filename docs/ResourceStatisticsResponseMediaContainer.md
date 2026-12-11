# ResourceStatisticsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**StatisticsResources** | Pointer to [**[]ResourceSample**](ResourceSample.md) |  | [optional] 

## Methods

### NewResourceStatisticsResponseMediaContainer

`func NewResourceStatisticsResponseMediaContainer() *ResourceStatisticsResponseMediaContainer`

NewResourceStatisticsResponseMediaContainer instantiates a new ResourceStatisticsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceStatisticsResponseMediaContainerWithDefaults

`func NewResourceStatisticsResponseMediaContainerWithDefaults() *ResourceStatisticsResponseMediaContainer`

NewResourceStatisticsResponseMediaContainerWithDefaults instantiates a new ResourceStatisticsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *ResourceStatisticsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *ResourceStatisticsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *ResourceStatisticsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *ResourceStatisticsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *ResourceStatisticsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *ResourceStatisticsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *ResourceStatisticsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *ResourceStatisticsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *ResourceStatisticsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *ResourceStatisticsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *ResourceStatisticsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *ResourceStatisticsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *ResourceStatisticsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *ResourceStatisticsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *ResourceStatisticsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *ResourceStatisticsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetStatisticsResources

`func (o *ResourceStatisticsResponseMediaContainer) GetStatisticsResources() []ResourceSample`

GetStatisticsResources returns the StatisticsResources field if non-nil, zero value otherwise.

### GetStatisticsResourcesOk

`func (o *ResourceStatisticsResponseMediaContainer) GetStatisticsResourcesOk() (*[]ResourceSample, bool)`

GetStatisticsResourcesOk returns a tuple with the StatisticsResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatisticsResources

`func (o *ResourceStatisticsResponseMediaContainer) SetStatisticsResources(v []ResourceSample)`

SetStatisticsResources sets StatisticsResources field to given value.

### HasStatisticsResources

`func (o *ResourceStatisticsResponseMediaContainer) HasStatisticsResources() bool`

HasStatisticsResources returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


