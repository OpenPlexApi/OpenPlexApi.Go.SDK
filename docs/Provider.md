# Provider

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Human-readable provider title. | [optional] 
**Identifier** | Pointer to **string** | Unique provider identifier. | [optional] 
**Protocols** | Pointer to **string** | Provider protocols value, observed as a string in the official PMS API 1.2.5 example. | [optional] 
**Types** | Pointer to **string** | Content types provided. | [optional] 
**Feature** | Pointer to [**[]ProviderFeature**](ProviderFeature.md) |  | [optional] 
**Id** | Pointer to **int32** | Numeric identifier of a media provider in discovery, when supplied. Distinct from metadata-agent provider management IDs. | [optional] 
**ParentID** | Pointer to **int32** | Parent identifier reported by the discovered media provider. | [optional] 
**ProviderIdentifier** | Pointer to **string** | Provider identifier reported alongside the discovery record&#39;s identifier. | [optional] 
**EpgSource** | Pointer to **string** | EPG source advertised by the discovered media provider. | [optional] 
**FriendlyName** | Pointer to **string** | Friendly name advertised by the discovered media provider. | [optional] 

## Methods

### NewProvider

`func NewProvider() *Provider`

NewProvider instantiates a new Provider object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderWithDefaults

`func NewProviderWithDefaults() *Provider`

NewProviderWithDefaults instantiates a new Provider object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Provider) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Provider) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Provider) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Provider) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetIdentifier

`func (o *Provider) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *Provider) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *Provider) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *Provider) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetProtocols

`func (o *Provider) GetProtocols() string`

GetProtocols returns the Protocols field if non-nil, zero value otherwise.

### GetProtocolsOk

`func (o *Provider) GetProtocolsOk() (*string, bool)`

GetProtocolsOk returns a tuple with the Protocols field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocols

`func (o *Provider) SetProtocols(v string)`

SetProtocols sets Protocols field to given value.

### HasProtocols

`func (o *Provider) HasProtocols() bool`

HasProtocols returns a boolean if a field has been set.

### GetTypes

`func (o *Provider) GetTypes() string`

GetTypes returns the Types field if non-nil, zero value otherwise.

### GetTypesOk

`func (o *Provider) GetTypesOk() (*string, bool)`

GetTypesOk returns a tuple with the Types field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTypes

`func (o *Provider) SetTypes(v string)`

SetTypes sets Types field to given value.

### HasTypes

`func (o *Provider) HasTypes() bool`

HasTypes returns a boolean if a field has been set.

### GetFeature

`func (o *Provider) GetFeature() []ProviderFeature`

GetFeature returns the Feature field if non-nil, zero value otherwise.

### GetFeatureOk

`func (o *Provider) GetFeatureOk() (*[]ProviderFeature, bool)`

GetFeatureOk returns a tuple with the Feature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeature

`func (o *Provider) SetFeature(v []ProviderFeature)`

SetFeature sets Feature field to given value.

### HasFeature

`func (o *Provider) HasFeature() bool`

HasFeature returns a boolean if a field has been set.

### GetId

`func (o *Provider) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Provider) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Provider) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *Provider) HasId() bool`

HasId returns a boolean if a field has been set.

### GetParentID

`func (o *Provider) GetParentID() int32`

GetParentID returns the ParentID field if non-nil, zero value otherwise.

### GetParentIDOk

`func (o *Provider) GetParentIDOk() (*int32, bool)`

GetParentIDOk returns a tuple with the ParentID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentID

`func (o *Provider) SetParentID(v int32)`

SetParentID sets ParentID field to given value.

### HasParentID

`func (o *Provider) HasParentID() bool`

HasParentID returns a boolean if a field has been set.

### GetProviderIdentifier

`func (o *Provider) GetProviderIdentifier() string`

GetProviderIdentifier returns the ProviderIdentifier field if non-nil, zero value otherwise.

### GetProviderIdentifierOk

`func (o *Provider) GetProviderIdentifierOk() (*string, bool)`

GetProviderIdentifierOk returns a tuple with the ProviderIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderIdentifier

`func (o *Provider) SetProviderIdentifier(v string)`

SetProviderIdentifier sets ProviderIdentifier field to given value.

### HasProviderIdentifier

`func (o *Provider) HasProviderIdentifier() bool`

HasProviderIdentifier returns a boolean if a field has been set.

### GetEpgSource

`func (o *Provider) GetEpgSource() string`

GetEpgSource returns the EpgSource field if non-nil, zero value otherwise.

### GetEpgSourceOk

`func (o *Provider) GetEpgSourceOk() (*string, bool)`

GetEpgSourceOk returns a tuple with the EpgSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEpgSource

`func (o *Provider) SetEpgSource(v string)`

SetEpgSource sets EpgSource field to given value.

### HasEpgSource

`func (o *Provider) HasEpgSource() bool`

HasEpgSource returns a boolean if a field has been set.

### GetFriendlyName

`func (o *Provider) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *Provider) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *Provider) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.

### HasFriendlyName

`func (o *Provider) HasFriendlyName() bool`

HasFriendlyName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


