# LibrarySection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Display title of the library section. | [optional] 
**Type** | [**MediaTypeString**](MediaTypeString.md) |  | 
**Agent** | Pointer to **string** |  | [optional] 
**AllowSync** | Pointer to [**AllowSync**](AllowSync.md) |  | [optional] 
**Art** | Pointer to **string** |  | [optional] 
**Composite** | Pointer to **string** |  | [optional] 
**Content** | Pointer to **bool** |  | [optional] 
**ContentChangedAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 
**CreatedAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 
**Directory** | Pointer to **bool** |  | [optional] 
**Filters** | Pointer to **bool** |  | [optional] 
**Hidden** | Pointer to [**BoolIntOrString**](BoolIntOrString.md) |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**Language** | **string** |  | 
**Location** | Pointer to [**[]SectionLocation**](SectionLocation.md) |  | [optional] 
**Refreshing** | Pointer to **bool** | Indicates whether this section is currently scanning | [optional] 
**ScannedAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 
**Scanner** | Pointer to **string** |  | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 
**UpdatedAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 
**Uuid** | **string** | UUID identifying the library section. | 
**MetadataAgentProviderGroupId** | Pointer to **int32** | Unique numeric identifier for a metadata provider group. | [optional] 

## Methods

### NewLibrarySection

`func NewLibrarySection(type_ MediaTypeString, language string, uuid string, ) *LibrarySection`

NewLibrarySection instantiates a new LibrarySection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibrarySectionWithDefaults

`func NewLibrarySectionWithDefaults() *LibrarySection`

NewLibrarySectionWithDefaults instantiates a new LibrarySection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *LibrarySection) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *LibrarySection) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *LibrarySection) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *LibrarySection) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *LibrarySection) GetType() MediaTypeString`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LibrarySection) GetTypeOk() (*MediaTypeString, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LibrarySection) SetType(v MediaTypeString)`

SetType sets Type field to given value.


### GetAgent

`func (o *LibrarySection) GetAgent() string`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *LibrarySection) GetAgentOk() (*string, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *LibrarySection) SetAgent(v string)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *LibrarySection) HasAgent() bool`

HasAgent returns a boolean if a field has been set.

### GetAllowSync

`func (o *LibrarySection) GetAllowSync() AllowSync`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *LibrarySection) GetAllowSyncOk() (*AllowSync, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *LibrarySection) SetAllowSync(v AllowSync)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *LibrarySection) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetArt

`func (o *LibrarySection) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *LibrarySection) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *LibrarySection) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *LibrarySection) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetComposite

`func (o *LibrarySection) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *LibrarySection) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *LibrarySection) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *LibrarySection) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetContent

`func (o *LibrarySection) GetContent() bool`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *LibrarySection) GetContentOk() (*bool, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *LibrarySection) SetContent(v bool)`

SetContent sets Content field to given value.

### HasContent

`func (o *LibrarySection) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetContentChangedAt

`func (o *LibrarySection) GetContentChangedAt() int64`

GetContentChangedAt returns the ContentChangedAt field if non-nil, zero value otherwise.

### GetContentChangedAtOk

`func (o *LibrarySection) GetContentChangedAtOk() (*int64, bool)`

GetContentChangedAtOk returns a tuple with the ContentChangedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentChangedAt

`func (o *LibrarySection) SetContentChangedAt(v int64)`

SetContentChangedAt sets ContentChangedAt field to given value.

### HasContentChangedAt

`func (o *LibrarySection) HasContentChangedAt() bool`

HasContentChangedAt returns a boolean if a field has been set.

### GetCreatedAt

`func (o *LibrarySection) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *LibrarySection) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *LibrarySection) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *LibrarySection) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDirectory

`func (o *LibrarySection) GetDirectory() bool`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibrarySection) GetDirectoryOk() (*bool, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibrarySection) SetDirectory(v bool)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibrarySection) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetFilters

`func (o *LibrarySection) GetFilters() bool`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *LibrarySection) GetFiltersOk() (*bool, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *LibrarySection) SetFilters(v bool)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *LibrarySection) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetHidden

`func (o *LibrarySection) GetHidden() BoolIntOrString`

GetHidden returns the Hidden field if non-nil, zero value otherwise.

### GetHiddenOk

`func (o *LibrarySection) GetHiddenOk() (*BoolIntOrString, bool)`

GetHiddenOk returns a tuple with the Hidden field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidden

`func (o *LibrarySection) SetHidden(v BoolIntOrString)`

SetHidden sets Hidden field to given value.

### HasHidden

`func (o *LibrarySection) HasHidden() bool`

HasHidden returns a boolean if a field has been set.

### GetKey

`func (o *LibrarySection) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *LibrarySection) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *LibrarySection) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *LibrarySection) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguage

`func (o *LibrarySection) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *LibrarySection) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *LibrarySection) SetLanguage(v string)`

SetLanguage sets Language field to given value.


### GetLocation

`func (o *LibrarySection) GetLocation() []SectionLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *LibrarySection) GetLocationOk() (*[]SectionLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *LibrarySection) SetLocation(v []SectionLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *LibrarySection) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetRefreshing

`func (o *LibrarySection) GetRefreshing() bool`

GetRefreshing returns the Refreshing field if non-nil, zero value otherwise.

### GetRefreshingOk

`func (o *LibrarySection) GetRefreshingOk() (*bool, bool)`

GetRefreshingOk returns a tuple with the Refreshing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshing

`func (o *LibrarySection) SetRefreshing(v bool)`

SetRefreshing sets Refreshing field to given value.

### HasRefreshing

`func (o *LibrarySection) HasRefreshing() bool`

HasRefreshing returns a boolean if a field has been set.

### GetScannedAt

`func (o *LibrarySection) GetScannedAt() int64`

GetScannedAt returns the ScannedAt field if non-nil, zero value otherwise.

### GetScannedAtOk

`func (o *LibrarySection) GetScannedAtOk() (*int64, bool)`

GetScannedAtOk returns a tuple with the ScannedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScannedAt

`func (o *LibrarySection) SetScannedAt(v int64)`

SetScannedAt sets ScannedAt field to given value.

### HasScannedAt

`func (o *LibrarySection) HasScannedAt() bool`

HasScannedAt returns a boolean if a field has been set.

### GetScanner

`func (o *LibrarySection) GetScanner() string`

GetScanner returns the Scanner field if non-nil, zero value otherwise.

### GetScannerOk

`func (o *LibrarySection) GetScannerOk() (*string, bool)`

GetScannerOk returns a tuple with the Scanner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanner

`func (o *LibrarySection) SetScanner(v string)`

SetScanner sets Scanner field to given value.

### HasScanner

`func (o *LibrarySection) HasScanner() bool`

HasScanner returns a boolean if a field has been set.

### GetThumb

`func (o *LibrarySection) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *LibrarySection) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *LibrarySection) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *LibrarySection) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *LibrarySection) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *LibrarySection) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *LibrarySection) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *LibrarySection) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUuid

`func (o *LibrarySection) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *LibrarySection) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *LibrarySection) SetUuid(v string)`

SetUuid sets Uuid field to given value.


### GetMetadataAgentProviderGroupId

`func (o *LibrarySection) GetMetadataAgentProviderGroupId() int32`

GetMetadataAgentProviderGroupId returns the MetadataAgentProviderGroupId field if non-nil, zero value otherwise.

### GetMetadataAgentProviderGroupIdOk

`func (o *LibrarySection) GetMetadataAgentProviderGroupIdOk() (*int32, bool)`

GetMetadataAgentProviderGroupIdOk returns a tuple with the MetadataAgentProviderGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadataAgentProviderGroupId

`func (o *LibrarySection) SetMetadataAgentProviderGroupId(v int32)`

SetMetadataAgentProviderGroupId sets MetadataAgentProviderGroupId field to given value.

### HasMetadataAgentProviderGroupId

`func (o *LibrarySection) HasMetadataAgentProviderGroupId() bool`

HasMetadataAgentProviderGroupId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


