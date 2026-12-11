# Directory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The display title of this navigation entry. | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**Art** | Pointer to **string** |  | [optional] 
**Content** | Pointer to **bool** |  | [optional] 
**Filter** | Pointer to **string** |  | [optional] 
**HasPrefs** | Pointer to **bool** |  | [optional] 
**HasStoreServices** | Pointer to **bool** |  | [optional] 
**HubKey** | Pointer to **string** |  | [optional] 
**Identifier** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** | The key for this navigation entry. | [optional] 
**LastAccessedAt** | Pointer to **int32** |  | [optional] 
**Pivot** | Pointer to [**[]DirectoryPivot**](DirectoryPivot.md) |  | [optional] 
**Share** | Pointer to **int32** |  | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 
**TitleBar** | Pointer to **string** |  | [optional] 

## Methods

### NewDirectory

`func NewDirectory() *Directory`

NewDirectory instantiates a new Directory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDirectoryWithDefaults

`func NewDirectoryWithDefaults() *Directory`

NewDirectoryWithDefaults instantiates a new Directory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Directory) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Directory) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Directory) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Directory) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Directory) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Directory) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Directory) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Directory) HasType() bool`

HasType returns a boolean if a field has been set.

### GetArt

`func (o *Directory) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *Directory) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *Directory) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *Directory) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetContent

`func (o *Directory) GetContent() bool`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *Directory) GetContentOk() (*bool, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *Directory) SetContent(v bool)`

SetContent sets Content field to given value.

### HasContent

`func (o *Directory) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetFilter

`func (o *Directory) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *Directory) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *Directory) SetFilter(v string)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *Directory) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetHasPrefs

`func (o *Directory) GetHasPrefs() bool`

GetHasPrefs returns the HasPrefs field if non-nil, zero value otherwise.

### GetHasPrefsOk

`func (o *Directory) GetHasPrefsOk() (*bool, bool)`

GetHasPrefsOk returns a tuple with the HasPrefs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPrefs

`func (o *Directory) SetHasPrefs(v bool)`

SetHasPrefs sets HasPrefs field to given value.

### HasHasPrefs

`func (o *Directory) HasHasPrefs() bool`

HasHasPrefs returns a boolean if a field has been set.

### GetHasStoreServices

`func (o *Directory) GetHasStoreServices() bool`

GetHasStoreServices returns the HasStoreServices field if non-nil, zero value otherwise.

### GetHasStoreServicesOk

`func (o *Directory) GetHasStoreServicesOk() (*bool, bool)`

GetHasStoreServicesOk returns a tuple with the HasStoreServices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasStoreServices

`func (o *Directory) SetHasStoreServices(v bool)`

SetHasStoreServices sets HasStoreServices field to given value.

### HasHasStoreServices

`func (o *Directory) HasHasStoreServices() bool`

HasHasStoreServices returns a boolean if a field has been set.

### GetHubKey

`func (o *Directory) GetHubKey() string`

GetHubKey returns the HubKey field if non-nil, zero value otherwise.

### GetHubKeyOk

`func (o *Directory) GetHubKeyOk() (*string, bool)`

GetHubKeyOk returns a tuple with the HubKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubKey

`func (o *Directory) SetHubKey(v string)`

SetHubKey sets HubKey field to given value.

### HasHubKey

`func (o *Directory) HasHubKey() bool`

HasHubKey returns a boolean if a field has been set.

### GetIdentifier

`func (o *Directory) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *Directory) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *Directory) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *Directory) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *Directory) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Directory) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Directory) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Directory) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLastAccessedAt

`func (o *Directory) GetLastAccessedAt() int32`

GetLastAccessedAt returns the LastAccessedAt field if non-nil, zero value otherwise.

### GetLastAccessedAtOk

`func (o *Directory) GetLastAccessedAtOk() (*int32, bool)`

GetLastAccessedAtOk returns a tuple with the LastAccessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAccessedAt

`func (o *Directory) SetLastAccessedAt(v int32)`

SetLastAccessedAt sets LastAccessedAt field to given value.

### HasLastAccessedAt

`func (o *Directory) HasLastAccessedAt() bool`

HasLastAccessedAt returns a boolean if a field has been set.

### GetPivot

`func (o *Directory) GetPivot() []DirectoryPivot`

GetPivot returns the Pivot field if non-nil, zero value otherwise.

### GetPivotOk

`func (o *Directory) GetPivotOk() (*[]DirectoryPivot, bool)`

GetPivotOk returns a tuple with the Pivot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPivot

`func (o *Directory) SetPivot(v []DirectoryPivot)`

SetPivot sets Pivot field to given value.

### HasPivot

`func (o *Directory) HasPivot() bool`

HasPivot returns a boolean if a field has been set.

### GetShare

`func (o *Directory) GetShare() int32`

GetShare returns the Share field if non-nil, zero value otherwise.

### GetShareOk

`func (o *Directory) GetShareOk() (*int32, bool)`

GetShareOk returns a tuple with the Share field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShare

`func (o *Directory) SetShare(v int32)`

SetShare sets Share field to given value.

### HasShare

`func (o *Directory) HasShare() bool`

HasShare returns a boolean if a field has been set.

### GetThumb

`func (o *Directory) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *Directory) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *Directory) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *Directory) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetTitleBar

`func (o *Directory) GetTitleBar() string`

GetTitleBar returns the TitleBar field if non-nil, zero value otherwise.

### GetTitleBarOk

`func (o *Directory) GetTitleBarOk() (*string, bool)`

GetTitleBarOk returns a tuple with the TitleBar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleBar

`func (o *Directory) SetTitleBar(v string)`

SetTitleBar sets TitleBar field to given value.

### HasTitleBar

`func (o *Directory) HasTitleBar() bool`

HasTitleBar returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


