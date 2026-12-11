# LegacyShareRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServerId** | Pointer to **string** | Machine identifier of the Plex Media Server being shared. | [optional] 
**SharedServer** | Pointer to [**LegacyShareSelection**](LegacyShareSelection.md) |  | [optional] 
**SharingSettings** | Pointer to [**LegacySharingSettings**](LegacySharingSettings.md) |  | [optional] 

## Methods

### NewLegacyShareRequest

`func NewLegacyShareRequest() *LegacyShareRequest`

NewLegacyShareRequest instantiates a new LegacyShareRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyShareRequestWithDefaults

`func NewLegacyShareRequestWithDefaults() *LegacyShareRequest`

NewLegacyShareRequestWithDefaults instantiates a new LegacyShareRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServerId

`func (o *LegacyShareRequest) GetServerId() string`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *LegacyShareRequest) GetServerIdOk() (*string, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *LegacyShareRequest) SetServerId(v string)`

SetServerId sets ServerId field to given value.

### HasServerId

`func (o *LegacyShareRequest) HasServerId() bool`

HasServerId returns a boolean if a field has been set.

### GetSharedServer

`func (o *LegacyShareRequest) GetSharedServer() LegacyShareSelection`

GetSharedServer returns the SharedServer field if non-nil, zero value otherwise.

### GetSharedServerOk

`func (o *LegacyShareRequest) GetSharedServerOk() (*LegacyShareSelection, bool)`

GetSharedServerOk returns a tuple with the SharedServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedServer

`func (o *LegacyShareRequest) SetSharedServer(v LegacyShareSelection)`

SetSharedServer sets SharedServer field to given value.

### HasSharedServer

`func (o *LegacyShareRequest) HasSharedServer() bool`

HasSharedServer returns a boolean if a field has been set.

### GetSharingSettings

`func (o *LegacyShareRequest) GetSharingSettings() LegacySharingSettings`

GetSharingSettings returns the SharingSettings field if non-nil, zero value otherwise.

### GetSharingSettingsOk

`func (o *LegacyShareRequest) GetSharingSettingsOk() (*LegacySharingSettings, bool)`

GetSharingSettingsOk returns a tuple with the SharingSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharingSettings

`func (o *LegacyShareRequest) SetSharingSettings(v LegacySharingSettings)`

SetSharingSettings sets SharingSettings field to given value.

### HasSharingSettings

`func (o *LegacyShareRequest) HasSharingSettings() bool`

HasSharingSettings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


