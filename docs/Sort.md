# Sort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of the field. | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**Art** | Pointer to **string** |  | [optional] 
**Content** | Pointer to **bool** |  | [optional] 
**Filter** | Pointer to **string** |  | [optional] 
**HasPrefs** | Pointer to **bool** |  | [optional] 
**HasStoreServices** | Pointer to **bool** |  | [optional] 
**HubKey** | Pointer to **string** |  | [optional] 
**Identifier** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** | The key to use in the sort field to make items sort by this item | [optional] 
**LastAccessedAt** | Pointer to **int32** |  | [optional] 
**Pivot** | Pointer to [**[]DirectoryPivot**](DirectoryPivot.md) |  | [optional] 
**Share** | Pointer to **int32** |  | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 
**TitleBar** | Pointer to **string** |  | [optional] 
**Default** | Pointer to [**SortDefault**](SortDefault.md) | If present, this sort is the default and in this direction | [optional] 
**DefaultDirection** | Pointer to [**SortDefaultDirection**](SortDefaultDirection.md) | This default diction of this sort | [optional] 
**DescKey** | Pointer to **string** | The key for sorting this field in reverse order | [optional] 
**FirstCharacterKey** | Pointer to **string** | The key to use to get items sorted by this field and indexed by the first character | [optional] 

## Methods

### NewSort

`func NewSort() *Sort`

NewSort instantiates a new Sort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSortWithDefaults

`func NewSortWithDefaults() *Sort`

NewSortWithDefaults instantiates a new Sort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Sort) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Sort) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Sort) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Sort) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Sort) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Sort) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Sort) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Sort) HasType() bool`

HasType returns a boolean if a field has been set.

### GetArt

`func (o *Sort) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *Sort) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *Sort) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *Sort) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetContent

`func (o *Sort) GetContent() bool`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *Sort) GetContentOk() (*bool, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *Sort) SetContent(v bool)`

SetContent sets Content field to given value.

### HasContent

`func (o *Sort) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetFilter

`func (o *Sort) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *Sort) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *Sort) SetFilter(v string)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *Sort) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetHasPrefs

`func (o *Sort) GetHasPrefs() bool`

GetHasPrefs returns the HasPrefs field if non-nil, zero value otherwise.

### GetHasPrefsOk

`func (o *Sort) GetHasPrefsOk() (*bool, bool)`

GetHasPrefsOk returns a tuple with the HasPrefs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPrefs

`func (o *Sort) SetHasPrefs(v bool)`

SetHasPrefs sets HasPrefs field to given value.

### HasHasPrefs

`func (o *Sort) HasHasPrefs() bool`

HasHasPrefs returns a boolean if a field has been set.

### GetHasStoreServices

`func (o *Sort) GetHasStoreServices() bool`

GetHasStoreServices returns the HasStoreServices field if non-nil, zero value otherwise.

### GetHasStoreServicesOk

`func (o *Sort) GetHasStoreServicesOk() (*bool, bool)`

GetHasStoreServicesOk returns a tuple with the HasStoreServices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasStoreServices

`func (o *Sort) SetHasStoreServices(v bool)`

SetHasStoreServices sets HasStoreServices field to given value.

### HasHasStoreServices

`func (o *Sort) HasHasStoreServices() bool`

HasHasStoreServices returns a boolean if a field has been set.

### GetHubKey

`func (o *Sort) GetHubKey() string`

GetHubKey returns the HubKey field if non-nil, zero value otherwise.

### GetHubKeyOk

`func (o *Sort) GetHubKeyOk() (*string, bool)`

GetHubKeyOk returns a tuple with the HubKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubKey

`func (o *Sort) SetHubKey(v string)`

SetHubKey sets HubKey field to given value.

### HasHubKey

`func (o *Sort) HasHubKey() bool`

HasHubKey returns a boolean if a field has been set.

### GetIdentifier

`func (o *Sort) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *Sort) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *Sort) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *Sort) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *Sort) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Sort) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Sort) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Sort) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLastAccessedAt

`func (o *Sort) GetLastAccessedAt() int32`

GetLastAccessedAt returns the LastAccessedAt field if non-nil, zero value otherwise.

### GetLastAccessedAtOk

`func (o *Sort) GetLastAccessedAtOk() (*int32, bool)`

GetLastAccessedAtOk returns a tuple with the LastAccessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAccessedAt

`func (o *Sort) SetLastAccessedAt(v int32)`

SetLastAccessedAt sets LastAccessedAt field to given value.

### HasLastAccessedAt

`func (o *Sort) HasLastAccessedAt() bool`

HasLastAccessedAt returns a boolean if a field has been set.

### GetPivot

`func (o *Sort) GetPivot() []DirectoryPivot`

GetPivot returns the Pivot field if non-nil, zero value otherwise.

### GetPivotOk

`func (o *Sort) GetPivotOk() (*[]DirectoryPivot, bool)`

GetPivotOk returns a tuple with the Pivot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPivot

`func (o *Sort) SetPivot(v []DirectoryPivot)`

SetPivot sets Pivot field to given value.

### HasPivot

`func (o *Sort) HasPivot() bool`

HasPivot returns a boolean if a field has been set.

### GetShare

`func (o *Sort) GetShare() int32`

GetShare returns the Share field if non-nil, zero value otherwise.

### GetShareOk

`func (o *Sort) GetShareOk() (*int32, bool)`

GetShareOk returns a tuple with the Share field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShare

`func (o *Sort) SetShare(v int32)`

SetShare sets Share field to given value.

### HasShare

`func (o *Sort) HasShare() bool`

HasShare returns a boolean if a field has been set.

### GetThumb

`func (o *Sort) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *Sort) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *Sort) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *Sort) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetTitleBar

`func (o *Sort) GetTitleBar() string`

GetTitleBar returns the TitleBar field if non-nil, zero value otherwise.

### GetTitleBarOk

`func (o *Sort) GetTitleBarOk() (*string, bool)`

GetTitleBarOk returns a tuple with the TitleBar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleBar

`func (o *Sort) SetTitleBar(v string)`

SetTitleBar sets TitleBar field to given value.

### HasTitleBar

`func (o *Sort) HasTitleBar() bool`

HasTitleBar returns a boolean if a field has been set.

### GetDefault

`func (o *Sort) GetDefault() SortDefault`

GetDefault returns the Default field if non-nil, zero value otherwise.

### GetDefaultOk

`func (o *Sort) GetDefaultOk() (*SortDefault, bool)`

GetDefaultOk returns a tuple with the Default field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefault

`func (o *Sort) SetDefault(v SortDefault)`

SetDefault sets Default field to given value.

### HasDefault

`func (o *Sort) HasDefault() bool`

HasDefault returns a boolean if a field has been set.

### GetDefaultDirection

`func (o *Sort) GetDefaultDirection() SortDefaultDirection`

GetDefaultDirection returns the DefaultDirection field if non-nil, zero value otherwise.

### GetDefaultDirectionOk

`func (o *Sort) GetDefaultDirectionOk() (*SortDefaultDirection, bool)`

GetDefaultDirectionOk returns a tuple with the DefaultDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultDirection

`func (o *Sort) SetDefaultDirection(v SortDefaultDirection)`

SetDefaultDirection sets DefaultDirection field to given value.

### HasDefaultDirection

`func (o *Sort) HasDefaultDirection() bool`

HasDefaultDirection returns a boolean if a field has been set.

### GetDescKey

`func (o *Sort) GetDescKey() string`

GetDescKey returns the DescKey field if non-nil, zero value otherwise.

### GetDescKeyOk

`func (o *Sort) GetDescKeyOk() (*string, bool)`

GetDescKeyOk returns a tuple with the DescKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescKey

`func (o *Sort) SetDescKey(v string)`

SetDescKey sets DescKey field to given value.

### HasDescKey

`func (o *Sort) HasDescKey() bool`

HasDescKey returns a boolean if a field has been set.

### GetFirstCharacterKey

`func (o *Sort) GetFirstCharacterKey() string`

GetFirstCharacterKey returns the FirstCharacterKey field if non-nil, zero value otherwise.

### GetFirstCharacterKeyOk

`func (o *Sort) GetFirstCharacterKeyOk() (*string, bool)`

GetFirstCharacterKeyOk returns a tuple with the FirstCharacterKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstCharacterKey

`func (o *Sort) SetFirstCharacterKey(v string)`

SetFirstCharacterKey sets FirstCharacterKey field to given value.

### HasFirstCharacterKey

`func (o *Sort) HasFirstCharacterKey() bool`

HasFirstCharacterKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


