# ProviderEPGGridResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Size** | Pointer to [**GridSize**](GridSize.md) |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Metadata** | Pointer to [**[]ProviderEPGProgramme**](ProviderEPGProgramme.md) |  | [optional] 

## Methods

### NewProviderEPGGridResponseMediaContainer

`func NewProviderEPGGridResponseMediaContainer() *ProviderEPGGridResponseMediaContainer`

NewProviderEPGGridResponseMediaContainer instantiates a new ProviderEPGGridResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderEPGGridResponseMediaContainerWithDefaults

`func NewProviderEPGGridResponseMediaContainerWithDefaults() *ProviderEPGGridResponseMediaContainer`

NewProviderEPGGridResponseMediaContainerWithDefaults instantiates a new ProviderEPGGridResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *ProviderEPGGridResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *ProviderEPGGridResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *ProviderEPGGridResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *ProviderEPGGridResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetSize

`func (o *ProviderEPGGridResponseMediaContainer) GetSize() GridSize`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *ProviderEPGGridResponseMediaContainer) GetSizeOk() (*GridSize, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *ProviderEPGGridResponseMediaContainer) SetSize(v GridSize)`

SetSize sets Size field to given value.

### HasSize

`func (o *ProviderEPGGridResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetOffset

`func (o *ProviderEPGGridResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *ProviderEPGGridResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *ProviderEPGGridResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *ProviderEPGGridResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetTotalSize

`func (o *ProviderEPGGridResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *ProviderEPGGridResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *ProviderEPGGridResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *ProviderEPGGridResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetMetadata

`func (o *ProviderEPGGridResponseMediaContainer) GetMetadata() []ProviderEPGProgramme`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ProviderEPGGridResponseMediaContainer) GetMetadataOk() (*[]ProviderEPGProgramme, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ProviderEPGGridResponseMediaContainer) SetMetadata(v []ProviderEPGProgramme)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ProviderEPGGridResponseMediaContainer) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


