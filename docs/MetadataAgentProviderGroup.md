# MetadataAgentProviderGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | Unique numeric identifier for a metadata provider group. | [optional] 
**Title** | Pointer to **string** | Display title of a metadata provider or provider group. | [optional] 
**PrimaryIdentifier** | Pointer to **string** | Identifier assigned to a metadata provider. | [optional] 
**MetadataAgentGroupItem** | Pointer to [**[]MetadataAgentProviderGroupItem**](MetadataAgentProviderGroupItem.md) | Provider group items associated with a metadata provider group. | [optional] 

## Methods

### NewMetadataAgentProviderGroup

`func NewMetadataAgentProviderGroup() *MetadataAgentProviderGroup`

NewMetadataAgentProviderGroup instantiates a new MetadataAgentProviderGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataAgentProviderGroupWithDefaults

`func NewMetadataAgentProviderGroupWithDefaults() *MetadataAgentProviderGroup`

NewMetadataAgentProviderGroupWithDefaults instantiates a new MetadataAgentProviderGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MetadataAgentProviderGroup) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetadataAgentProviderGroup) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetadataAgentProviderGroup) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *MetadataAgentProviderGroup) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTitle

`func (o *MetadataAgentProviderGroup) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MetadataAgentProviderGroup) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MetadataAgentProviderGroup) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MetadataAgentProviderGroup) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetPrimaryIdentifier

`func (o *MetadataAgentProviderGroup) GetPrimaryIdentifier() string`

GetPrimaryIdentifier returns the PrimaryIdentifier field if non-nil, zero value otherwise.

### GetPrimaryIdentifierOk

`func (o *MetadataAgentProviderGroup) GetPrimaryIdentifierOk() (*string, bool)`

GetPrimaryIdentifierOk returns a tuple with the PrimaryIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryIdentifier

`func (o *MetadataAgentProviderGroup) SetPrimaryIdentifier(v string)`

SetPrimaryIdentifier sets PrimaryIdentifier field to given value.

### HasPrimaryIdentifier

`func (o *MetadataAgentProviderGroup) HasPrimaryIdentifier() bool`

HasPrimaryIdentifier returns a boolean if a field has been set.

### GetMetadataAgentGroupItem

`func (o *MetadataAgentProviderGroup) GetMetadataAgentGroupItem() []MetadataAgentProviderGroupItem`

GetMetadataAgentGroupItem returns the MetadataAgentGroupItem field if non-nil, zero value otherwise.

### GetMetadataAgentGroupItemOk

`func (o *MetadataAgentProviderGroup) GetMetadataAgentGroupItemOk() (*[]MetadataAgentProviderGroupItem, bool)`

GetMetadataAgentGroupItemOk returns a tuple with the MetadataAgentGroupItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataAgentGroupItem

`func (o *MetadataAgentProviderGroup) SetMetadataAgentGroupItem(v []MetadataAgentProviderGroupItem)`

SetMetadataAgentGroupItem sets MetadataAgentGroupItem field to given value.

### HasMetadataAgentGroupItem

`func (o *MetadataAgentProviderGroup) HasMetadataAgentGroupItem() bool`

HasMetadataAgentGroupItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


