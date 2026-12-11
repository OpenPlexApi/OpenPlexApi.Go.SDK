# MetadataAgentProviderResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**MetadataAgentProvider** | Pointer to [**[]MetadataAgentProvider**](MetadataAgentProvider.md) |  | [optional] 

## Methods

### NewMetadataAgentProviderResponseMediaContainer

`func NewMetadataAgentProviderResponseMediaContainer() *MetadataAgentProviderResponseMediaContainer`

NewMetadataAgentProviderResponseMediaContainer instantiates a new MetadataAgentProviderResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataAgentProviderResponseMediaContainerWithDefaults

`func NewMetadataAgentProviderResponseMediaContainerWithDefaults() *MetadataAgentProviderResponseMediaContainer`

NewMetadataAgentProviderResponseMediaContainerWithDefaults instantiates a new MetadataAgentProviderResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MetadataAgentProviderResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MetadataAgentProviderResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MetadataAgentProviderResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MetadataAgentProviderResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MetadataAgentProviderResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MetadataAgentProviderResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MetadataAgentProviderResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MetadataAgentProviderResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MetadataAgentProviderResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MetadataAgentProviderResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MetadataAgentProviderResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MetadataAgentProviderResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MetadataAgentProviderResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MetadataAgentProviderResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MetadataAgentProviderResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MetadataAgentProviderResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadataAgentProvider

`func (o *MetadataAgentProviderResponseMediaContainer) GetMetadataAgentProvider() []MetadataAgentProvider`

GetMetadataAgentProvider returns the MetadataAgentProvider field if non-nil, zero value otherwise.

### GetMetadataAgentProviderOk

`func (o *MetadataAgentProviderResponseMediaContainer) GetMetadataAgentProviderOk() (*[]MetadataAgentProvider, bool)`

GetMetadataAgentProviderOk returns a tuple with the MetadataAgentProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataAgentProvider

`func (o *MetadataAgentProviderResponseMediaContainer) SetMetadataAgentProvider(v []MetadataAgentProvider)`

SetMetadataAgentProvider sets MetadataAgentProvider field to given value.

### HasMetadataAgentProvider

`func (o *MetadataAgentProviderResponseMediaContainer) HasMetadataAgentProvider() bool`

HasMetadataAgentProvider returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


