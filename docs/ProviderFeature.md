# ProviderFeature

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Human-readable feature title. | [optional] 
**Type** | Pointer to **string** | Feature type. | [optional] 
**Key** | Pointer to **string** | Request path for the feature, such as /library/sections or /hubs/search (PMS API 1.2.5). This is not the feature type discriminator. | [optional] 
**Directory** | Pointer to [**[]ProviderDirectory**](ProviderDirectory.md) |  | [optional] 
**Flavor** | Pointer to **string** | Variant advertised by a provider feature, such as universal, download or record. These examples are not an exhaustive set. | [optional] 
**ScrobbleKey** | Pointer to **string** |  | [optional] 
**UnscrobbleKey** | Pointer to **string** |  | [optional] 
**Action** | Pointer to [**[]ProviderAction**](ProviderAction.md) |  | [optional] 
**GridChannelFilter** | Pointer to [**[]ProviderGridChannelFilter**](ProviderGridChannelFilter.md) |  | [optional] 

## Methods

### NewProviderFeature

`func NewProviderFeature() *ProviderFeature`

NewProviderFeature instantiates a new ProviderFeature object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderFeatureWithDefaults

`func NewProviderFeatureWithDefaults() *ProviderFeature`

NewProviderFeatureWithDefaults instantiates a new ProviderFeature object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ProviderFeature) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ProviderFeature) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ProviderFeature) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ProviderFeature) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *ProviderFeature) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ProviderFeature) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ProviderFeature) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ProviderFeature) HasType() bool`

HasType returns a boolean if a field has been set.

### GetKey

`func (o *ProviderFeature) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ProviderFeature) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ProviderFeature) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ProviderFeature) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetDirectory

`func (o *ProviderFeature) GetDirectory() []ProviderDirectory`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *ProviderFeature) GetDirectoryOk() (*[]ProviderDirectory, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *ProviderFeature) SetDirectory(v []ProviderDirectory)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *ProviderFeature) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetFlavor

`func (o *ProviderFeature) GetFlavor() string`

GetFlavor returns the Flavor field if non-nil, zero value otherwise.

### GetFlavorOk

`func (o *ProviderFeature) GetFlavorOk() (*string, bool)`

GetFlavorOk returns a tuple with the Flavor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlavor

`func (o *ProviderFeature) SetFlavor(v string)`

SetFlavor sets Flavor field to given value.

### HasFlavor

`func (o *ProviderFeature) HasFlavor() bool`

HasFlavor returns a boolean if a field has been set.

### GetScrobbleKey

`func (o *ProviderFeature) GetScrobbleKey() string`

GetScrobbleKey returns the ScrobbleKey field if non-nil, zero value otherwise.

### GetScrobbleKeyOk

`func (o *ProviderFeature) GetScrobbleKeyOk() (*string, bool)`

GetScrobbleKeyOk returns a tuple with the ScrobbleKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrobbleKey

`func (o *ProviderFeature) SetScrobbleKey(v string)`

SetScrobbleKey sets ScrobbleKey field to given value.

### HasScrobbleKey

`func (o *ProviderFeature) HasScrobbleKey() bool`

HasScrobbleKey returns a boolean if a field has been set.

### GetUnscrobbleKey

`func (o *ProviderFeature) GetUnscrobbleKey() string`

GetUnscrobbleKey returns the UnscrobbleKey field if non-nil, zero value otherwise.

### GetUnscrobbleKeyOk

`func (o *ProviderFeature) GetUnscrobbleKeyOk() (*string, bool)`

GetUnscrobbleKeyOk returns a tuple with the UnscrobbleKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnscrobbleKey

`func (o *ProviderFeature) SetUnscrobbleKey(v string)`

SetUnscrobbleKey sets UnscrobbleKey field to given value.

### HasUnscrobbleKey

`func (o *ProviderFeature) HasUnscrobbleKey() bool`

HasUnscrobbleKey returns a boolean if a field has been set.

### GetAction

`func (o *ProviderFeature) GetAction() []ProviderAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ProviderFeature) GetActionOk() (*[]ProviderAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ProviderFeature) SetAction(v []ProviderAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *ProviderFeature) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetGridChannelFilter

`func (o *ProviderFeature) GetGridChannelFilter() []ProviderGridChannelFilter`

GetGridChannelFilter returns the GridChannelFilter field if non-nil, zero value otherwise.

### GetGridChannelFilterOk

`func (o *ProviderFeature) GetGridChannelFilterOk() (*[]ProviderGridChannelFilter, bool)`

GetGridChannelFilterOk returns a tuple with the GridChannelFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGridChannelFilter

`func (o *ProviderFeature) SetGridChannelFilter(v []ProviderGridChannelFilter)`

SetGridChannelFilter sets GridChannelFilter field to given value.

### HasGridChannelFilter

`func (o *ProviderFeature) HasGridChannelFilter() bool`

HasGridChannelFilter returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


