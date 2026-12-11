# Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title for the filter. | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**Art** | Pointer to **string** |  | [optional] 
**Content** | Pointer to **bool** |  | [optional] 
**Filter** | Pointer to **string** | This represents the filter name used for the filter, which can be used to construct complex media queries with. | [optional] 
**HasPrefs** | Pointer to **bool** |  | [optional] 
**HasStoreServices** | Pointer to **bool** |  | [optional] 
**HubKey** | Pointer to **string** |  | [optional] 
**Identifier** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** | This provides the endpoint where the possible range of values for the filter can be retrieved. | [optional] 
**LastAccessedAt** | Pointer to **int32** |  | [optional] 
**Pivot** | Pointer to [**[]DirectoryPivot**](DirectoryPivot.md) |  | [optional] 
**Share** | Pointer to **int32** |  | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 
**TitleBar** | Pointer to **string** |  | [optional] 
**FilterType** | Pointer to **string** | This is either &#x60;string&#x60;, &#x60;integer&#x60;, or &#x60;boolean&#x60;, and describes the type of values used for the filter. | [optional] 

## Methods

### NewFilter

`func NewFilter() *Filter`

NewFilter instantiates a new Filter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFilterWithDefaults

`func NewFilterWithDefaults() *Filter`

NewFilterWithDefaults instantiates a new Filter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Filter) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Filter) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Filter) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Filter) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Filter) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Filter) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Filter) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Filter) HasType() bool`

HasType returns a boolean if a field has been set.

### GetArt

`func (o *Filter) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *Filter) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *Filter) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *Filter) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetContent

`func (o *Filter) GetContent() bool`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *Filter) GetContentOk() (*bool, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *Filter) SetContent(v bool)`

SetContent sets Content field to given value.

### HasContent

`func (o *Filter) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetFilter

`func (o *Filter) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *Filter) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *Filter) SetFilter(v string)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *Filter) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetHasPrefs

`func (o *Filter) GetHasPrefs() bool`

GetHasPrefs returns the HasPrefs field if non-nil, zero value otherwise.

### GetHasPrefsOk

`func (o *Filter) GetHasPrefsOk() (*bool, bool)`

GetHasPrefsOk returns a tuple with the HasPrefs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPrefs

`func (o *Filter) SetHasPrefs(v bool)`

SetHasPrefs sets HasPrefs field to given value.

### HasHasPrefs

`func (o *Filter) HasHasPrefs() bool`

HasHasPrefs returns a boolean if a field has been set.

### GetHasStoreServices

`func (o *Filter) GetHasStoreServices() bool`

GetHasStoreServices returns the HasStoreServices field if non-nil, zero value otherwise.

### GetHasStoreServicesOk

`func (o *Filter) GetHasStoreServicesOk() (*bool, bool)`

GetHasStoreServicesOk returns a tuple with the HasStoreServices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasStoreServices

`func (o *Filter) SetHasStoreServices(v bool)`

SetHasStoreServices sets HasStoreServices field to given value.

### HasHasStoreServices

`func (o *Filter) HasHasStoreServices() bool`

HasHasStoreServices returns a boolean if a field has been set.

### GetHubKey

`func (o *Filter) GetHubKey() string`

GetHubKey returns the HubKey field if non-nil, zero value otherwise.

### GetHubKeyOk

`func (o *Filter) GetHubKeyOk() (*string, bool)`

GetHubKeyOk returns a tuple with the HubKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubKey

`func (o *Filter) SetHubKey(v string)`

SetHubKey sets HubKey field to given value.

### HasHubKey

`func (o *Filter) HasHubKey() bool`

HasHubKey returns a boolean if a field has been set.

### GetIdentifier

`func (o *Filter) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *Filter) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *Filter) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *Filter) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *Filter) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Filter) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Filter) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Filter) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLastAccessedAt

`func (o *Filter) GetLastAccessedAt() int32`

GetLastAccessedAt returns the LastAccessedAt field if non-nil, zero value otherwise.

### GetLastAccessedAtOk

`func (o *Filter) GetLastAccessedAtOk() (*int32, bool)`

GetLastAccessedAtOk returns a tuple with the LastAccessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAccessedAt

`func (o *Filter) SetLastAccessedAt(v int32)`

SetLastAccessedAt sets LastAccessedAt field to given value.

### HasLastAccessedAt

`func (o *Filter) HasLastAccessedAt() bool`

HasLastAccessedAt returns a boolean if a field has been set.

### GetPivot

`func (o *Filter) GetPivot() []DirectoryPivot`

GetPivot returns the Pivot field if non-nil, zero value otherwise.

### GetPivotOk

`func (o *Filter) GetPivotOk() (*[]DirectoryPivot, bool)`

GetPivotOk returns a tuple with the Pivot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPivot

`func (o *Filter) SetPivot(v []DirectoryPivot)`

SetPivot sets Pivot field to given value.

### HasPivot

`func (o *Filter) HasPivot() bool`

HasPivot returns a boolean if a field has been set.

### GetShare

`func (o *Filter) GetShare() int32`

GetShare returns the Share field if non-nil, zero value otherwise.

### GetShareOk

`func (o *Filter) GetShareOk() (*int32, bool)`

GetShareOk returns a tuple with the Share field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShare

`func (o *Filter) SetShare(v int32)`

SetShare sets Share field to given value.

### HasShare

`func (o *Filter) HasShare() bool`

HasShare returns a boolean if a field has been set.

### GetThumb

`func (o *Filter) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *Filter) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *Filter) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *Filter) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetTitleBar

`func (o *Filter) GetTitleBar() string`

GetTitleBar returns the TitleBar field if non-nil, zero value otherwise.

### GetTitleBarOk

`func (o *Filter) GetTitleBarOk() (*string, bool)`

GetTitleBarOk returns a tuple with the TitleBar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleBar

`func (o *Filter) SetTitleBar(v string)`

SetTitleBar sets TitleBar field to given value.

### HasTitleBar

`func (o *Filter) HasTitleBar() bool`

HasTitleBar returns a boolean if a field has been set.

### GetFilterType

`func (o *Filter) GetFilterType() string`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *Filter) GetFilterTypeOk() (*string, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *Filter) SetFilterType(v string)`

SetFilterType sets FilterType field to given value.

### HasFilterType

`func (o *Filter) HasFilterType() bool`

HasFilterType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


