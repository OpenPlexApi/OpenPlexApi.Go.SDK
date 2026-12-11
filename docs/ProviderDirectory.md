# ProviderDirectory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Provider directory identifier, decoded as a JSON string by the pinned consumer. | [optional] 
**Title** | Pointer to **string** | Human-readable provider title. | [optional] 
**Type** | Pointer to **string** | Feature type. | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**DurationTotal** | Pointer to **int64** | Total library duration in milliseconds when requested with includeStorage. | [optional] 
**StorageTotal** | Pointer to **int64** | Total library storage in bytes when requested with includeStorage. | [optional] 
**Agent** | Pointer to **string** |  | [optional] 
**Language** | Pointer to **string** |  | [optional] 
**Refreshing** | Pointer to **bool** | Indicates whether this section is currently scanning | [optional] 
**Scanner** | Pointer to **string** |  | [optional] 
**Uuid** | Pointer to **string** | UUID identifying the library section. | [optional] 
**ScannedAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 
**HubKey** | Pointer to **string** |  | [optional] 
**Icon** | Pointer to **string** | Icon reference advertised for the provider directory. | [optional] 
**Pivot** | Pointer to [**[]DirectoryPivot**](DirectoryPivot.md) |  | [optional] 

## Methods

### NewProviderDirectory

`func NewProviderDirectory() *ProviderDirectory`

NewProviderDirectory instantiates a new ProviderDirectory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderDirectoryWithDefaults

`func NewProviderDirectoryWithDefaults() *ProviderDirectory`

NewProviderDirectoryWithDefaults instantiates a new ProviderDirectory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ProviderDirectory) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProviderDirectory) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProviderDirectory) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ProviderDirectory) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTitle

`func (o *ProviderDirectory) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ProviderDirectory) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ProviderDirectory) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ProviderDirectory) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *ProviderDirectory) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ProviderDirectory) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ProviderDirectory) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ProviderDirectory) HasType() bool`

HasType returns a boolean if a field has been set.

### GetKey

`func (o *ProviderDirectory) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ProviderDirectory) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ProviderDirectory) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ProviderDirectory) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetDurationTotal

`func (o *ProviderDirectory) GetDurationTotal() int64`

GetDurationTotal returns the DurationTotal field if non-nil, zero value otherwise.

### GetDurationTotalOk

`func (o *ProviderDirectory) GetDurationTotalOk() (*int64, bool)`

GetDurationTotalOk returns a tuple with the DurationTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationTotal

`func (o *ProviderDirectory) SetDurationTotal(v int64)`

SetDurationTotal sets DurationTotal field to given value.

### HasDurationTotal

`func (o *ProviderDirectory) HasDurationTotal() bool`

HasDurationTotal returns a boolean if a field has been set.

### GetStorageTotal

`func (o *ProviderDirectory) GetStorageTotal() int64`

GetStorageTotal returns the StorageTotal field if non-nil, zero value otherwise.

### GetStorageTotalOk

`func (o *ProviderDirectory) GetStorageTotalOk() (*int64, bool)`

GetStorageTotalOk returns a tuple with the StorageTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageTotal

`func (o *ProviderDirectory) SetStorageTotal(v int64)`

SetStorageTotal sets StorageTotal field to given value.

### HasStorageTotal

`func (o *ProviderDirectory) HasStorageTotal() bool`

HasStorageTotal returns a boolean if a field has been set.

### GetAgent

`func (o *ProviderDirectory) GetAgent() string`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *ProviderDirectory) GetAgentOk() (*string, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *ProviderDirectory) SetAgent(v string)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *ProviderDirectory) HasAgent() bool`

HasAgent returns a boolean if a field has been set.

### GetLanguage

`func (o *ProviderDirectory) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *ProviderDirectory) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *ProviderDirectory) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *ProviderDirectory) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetRefreshing

`func (o *ProviderDirectory) GetRefreshing() bool`

GetRefreshing returns the Refreshing field if non-nil, zero value otherwise.

### GetRefreshingOk

`func (o *ProviderDirectory) GetRefreshingOk() (*bool, bool)`

GetRefreshingOk returns a tuple with the Refreshing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshing

`func (o *ProviderDirectory) SetRefreshing(v bool)`

SetRefreshing sets Refreshing field to given value.

### HasRefreshing

`func (o *ProviderDirectory) HasRefreshing() bool`

HasRefreshing returns a boolean if a field has been set.

### GetScanner

`func (o *ProviderDirectory) GetScanner() string`

GetScanner returns the Scanner field if non-nil, zero value otherwise.

### GetScannerOk

`func (o *ProviderDirectory) GetScannerOk() (*string, bool)`

GetScannerOk returns a tuple with the Scanner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanner

`func (o *ProviderDirectory) SetScanner(v string)`

SetScanner sets Scanner field to given value.

### HasScanner

`func (o *ProviderDirectory) HasScanner() bool`

HasScanner returns a boolean if a field has been set.

### GetUuid

`func (o *ProviderDirectory) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *ProviderDirectory) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *ProviderDirectory) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *ProviderDirectory) HasUuid() bool`

HasUuid returns a boolean if a field has been set.

### GetScannedAt

`func (o *ProviderDirectory) GetScannedAt() int64`

GetScannedAt returns the ScannedAt field if non-nil, zero value otherwise.

### GetScannedAtOk

`func (o *ProviderDirectory) GetScannedAtOk() (*int64, bool)`

GetScannedAtOk returns a tuple with the ScannedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScannedAt

`func (o *ProviderDirectory) SetScannedAt(v int64)`

SetScannedAt sets ScannedAt field to given value.

### HasScannedAt

`func (o *ProviderDirectory) HasScannedAt() bool`

HasScannedAt returns a boolean if a field has been set.

### GetHubKey

`func (o *ProviderDirectory) GetHubKey() string`

GetHubKey returns the HubKey field if non-nil, zero value otherwise.

### GetHubKeyOk

`func (o *ProviderDirectory) GetHubKeyOk() (*string, bool)`

GetHubKeyOk returns a tuple with the HubKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubKey

`func (o *ProviderDirectory) SetHubKey(v string)`

SetHubKey sets HubKey field to given value.

### HasHubKey

`func (o *ProviderDirectory) HasHubKey() bool`

HasHubKey returns a boolean if a field has been set.

### GetIcon

`func (o *ProviderDirectory) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *ProviderDirectory) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *ProviderDirectory) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *ProviderDirectory) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetPivot

`func (o *ProviderDirectory) GetPivot() []DirectoryPivot`

GetPivot returns the Pivot field if non-nil, zero value otherwise.

### GetPivotOk

`func (o *ProviderDirectory) GetPivotOk() (*[]DirectoryPivot, bool)`

GetPivotOk returns a tuple with the Pivot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPivot

`func (o *ProviderDirectory) SetPivot(v []DirectoryPivot)`

SetPivot sets Pivot field to given value.

### HasPivot

`func (o *ProviderDirectory) HasPivot() bool`

HasPivot returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


