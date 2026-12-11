# MetadataAgentProvider

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | Unique numeric identifier for a metadata provider. | [optional] 
**Identifier** | Pointer to **string** | Identifier assigned to a metadata provider. | [optional] 
**Title** | Pointer to **string** | Display title of a metadata provider or provider group. | [optional] 
**Uri** | Pointer to **string** | URI associated with a metadata provider. | [optional] 
**AgentType** | Pointer to [**MetadataAgentProviderAgentType**](MetadataAgentProviderAgentType.md) |  | [optional] 
**MetadataType** | Pointer to [**[]MetadataAgentType**](MetadataAgentType.md) | Metadata types supported by a provider. | [optional] 
**Online** | Pointer to **bool** | Whether the metadata provider is online. | [optional] 

## Methods

### NewMetadataAgentProvider

`func NewMetadataAgentProvider() *MetadataAgentProvider`

NewMetadataAgentProvider instantiates a new MetadataAgentProvider object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataAgentProviderWithDefaults

`func NewMetadataAgentProviderWithDefaults() *MetadataAgentProvider`

NewMetadataAgentProviderWithDefaults instantiates a new MetadataAgentProvider object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MetadataAgentProvider) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetadataAgentProvider) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetadataAgentProvider) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *MetadataAgentProvider) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIdentifier

`func (o *MetadataAgentProvider) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MetadataAgentProvider) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MetadataAgentProvider) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MetadataAgentProvider) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetTitle

`func (o *MetadataAgentProvider) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MetadataAgentProvider) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MetadataAgentProvider) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MetadataAgentProvider) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUri

`func (o *MetadataAgentProvider) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *MetadataAgentProvider) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *MetadataAgentProvider) SetUri(v string)`

SetUri sets Uri field to given value.

### HasUri

`func (o *MetadataAgentProvider) HasUri() bool`

HasUri returns a boolean if a field has been set.

### GetAgentType

`func (o *MetadataAgentProvider) GetAgentType() MetadataAgentProviderAgentType`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *MetadataAgentProvider) GetAgentTypeOk() (*MetadataAgentProviderAgentType, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *MetadataAgentProvider) SetAgentType(v MetadataAgentProviderAgentType)`

SetAgentType sets AgentType field to given value.

### HasAgentType

`func (o *MetadataAgentProvider) HasAgentType() bool`

HasAgentType returns a boolean if a field has been set.

### GetMetadataType

`func (o *MetadataAgentProvider) GetMetadataType() []MetadataAgentType`

GetMetadataType returns the MetadataType field if non-nil, zero value otherwise.

### GetMetadataTypeOk

`func (o *MetadataAgentProvider) GetMetadataTypeOk() (*[]MetadataAgentType, bool)`

GetMetadataTypeOk returns a tuple with the MetadataType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataType

`func (o *MetadataAgentProvider) SetMetadataType(v []MetadataAgentType)`

SetMetadataType sets MetadataType field to given value.

### HasMetadataType

`func (o *MetadataAgentProvider) HasMetadataType() bool`

HasMetadataType returns a boolean if a field has been set.

### GetOnline

`func (o *MetadataAgentProvider) GetOnline() bool`

GetOnline returns the Online field if non-nil, zero value otherwise.

### GetOnlineOk

`func (o *MetadataAgentProvider) GetOnlineOk() (*bool, bool)`

GetOnlineOk returns a tuple with the Online field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnline

`func (o *MetadataAgentProvider) SetOnline(v bool)`

SetOnline sets Online field to given value.

### HasOnline

`func (o *MetadataAgentProvider) HasOnline() bool`

HasOnline returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


