# MetadataTopUsersResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Account** | Pointer to [**[]TopUserAccount**](TopUserAccount.md) |  | [optional] 

## Methods

### NewMetadataTopUsersResponseMediaContainer

`func NewMetadataTopUsersResponseMediaContainer() *MetadataTopUsersResponseMediaContainer`

NewMetadataTopUsersResponseMediaContainer instantiates a new MetadataTopUsersResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataTopUsersResponseMediaContainerWithDefaults

`func NewMetadataTopUsersResponseMediaContainerWithDefaults() *MetadataTopUsersResponseMediaContainer`

NewMetadataTopUsersResponseMediaContainerWithDefaults instantiates a new MetadataTopUsersResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MetadataTopUsersResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MetadataTopUsersResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MetadataTopUsersResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MetadataTopUsersResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MetadataTopUsersResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MetadataTopUsersResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MetadataTopUsersResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MetadataTopUsersResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MetadataTopUsersResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MetadataTopUsersResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MetadataTopUsersResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MetadataTopUsersResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MetadataTopUsersResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MetadataTopUsersResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MetadataTopUsersResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MetadataTopUsersResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAccount

`func (o *MetadataTopUsersResponseMediaContainer) GetAccount() []TopUserAccount`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *MetadataTopUsersResponseMediaContainer) GetAccountOk() (*[]TopUserAccount, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *MetadataTopUsersResponseMediaContainer) SetAccount(v []TopUserAccount)`

SetAccount sets Account field to given value.

### HasAccount

`func (o *MetadataTopUsersResponseMediaContainer) HasAccount() bool`

HasAccount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


