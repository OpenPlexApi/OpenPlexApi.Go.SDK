# PlexDevice

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessToken** | **string** |  | 
**ClientIdentifier** | **string** |  | 
**Connections** | [**[]DeviceConnection**](DeviceConnection.md) |  | 
**CreatedAt** | [**interface{}**](AnyType.md) |  | 
**Device** | Pointer to **NullableString** |  | [optional] 
**DnsRebindingProtection** | **bool** |  | 
**Home** | **bool** |  | 
**HttpsRequired** | **bool** |  | 
**LastSeenAt** | [**interface{}**](AnyType.md) |  | 
**Name** | **string** |  | 
**NatLoopbackSupported** | **bool** |  | 
**Owned** | **bool** |  | 
**OwnerId** | **NullableInt32** | ownerId is null when the device is owned by the token used to send the request | 
**Platform** | Pointer to **NullableString** |  | [optional] 
**PlatformVersion** | Pointer to **NullableString** |  | [optional] 
**Presence** | **bool** |  | 
**Product** | **string** |  | 
**ProductVersion** | **string** |  | 
**Provides** | **string** |  | 
**PublicAddress** | **string** |  | 
**PublicAddressMatches** | **bool** |  | 
**Relay** | **bool** |  | 
**SearchEnabled** | Pointer to **bool** | Whether search is enabled for this resource. Observed in Plex.tv v2 JSON resource discovery on 2026-12-05 for a shared server reporting PMS 1.43.5.11079-b3b13e506. Presence in other resource views is not guaranteed. | [optional] 
**SourceTitle** | **NullableString** |  | 
**Synced** | **bool** |  | 

## Methods

### NewPlexDevice

`func NewPlexDevice(accessToken string, clientIdentifier string, connections []DeviceConnection, createdAt interface{}, dnsRebindingProtection bool, home bool, httpsRequired bool, lastSeenAt interface{}, name string, natLoopbackSupported bool, owned bool, ownerId NullableInt32, presence bool, product string, productVersion string, provides string, publicAddress string, publicAddressMatches bool, relay bool, sourceTitle NullableString, synced bool, ) *PlexDevice`

NewPlexDevice instantiates a new PlexDevice object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlexDeviceWithDefaults

`func NewPlexDeviceWithDefaults() *PlexDevice`

NewPlexDeviceWithDefaults instantiates a new PlexDevice object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessToken

`func (o *PlexDevice) GetAccessToken() string`

GetAccessToken returns the AccessToken field if non-nil, zero value otherwise.

### GetAccessTokenOk

`func (o *PlexDevice) GetAccessTokenOk() (*string, bool)`

GetAccessTokenOk returns a tuple with the AccessToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessToken

`func (o *PlexDevice) SetAccessToken(v string)`

SetAccessToken sets AccessToken field to given value.


### GetClientIdentifier

`func (o *PlexDevice) GetClientIdentifier() string`

GetClientIdentifier returns the ClientIdentifier field if non-nil, zero value otherwise.

### GetClientIdentifierOk

`func (o *PlexDevice) GetClientIdentifierOk() (*string, bool)`

GetClientIdentifierOk returns a tuple with the ClientIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdentifier

`func (o *PlexDevice) SetClientIdentifier(v string)`

SetClientIdentifier sets ClientIdentifier field to given value.


### GetConnections

`func (o *PlexDevice) GetConnections() []DeviceConnection`

GetConnections returns the Connections field if non-nil, zero value otherwise.

### GetConnectionsOk

`func (o *PlexDevice) GetConnectionsOk() (*[]DeviceConnection, bool)`

GetConnectionsOk returns a tuple with the Connections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnections

`func (o *PlexDevice) SetConnections(v []DeviceConnection)`

SetConnections sets Connections field to given value.


### GetCreatedAt

`func (o *PlexDevice) GetCreatedAt() interface{}`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PlexDevice) GetCreatedAtOk() (*interface{}, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PlexDevice) SetCreatedAt(v interface{})`

SetCreatedAt sets CreatedAt field to given value.


### GetDevice

`func (o *PlexDevice) GetDevice() string`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *PlexDevice) GetDeviceOk() (*string, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *PlexDevice) SetDevice(v string)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *PlexDevice) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### SetDeviceNil

`func (o *PlexDevice) SetDeviceNil(b bool)`

 SetDeviceNil sets the value for Device to be an explicit nil

### UnsetDevice
`func (o *PlexDevice) UnsetDevice()`

UnsetDevice ensures that no value is present for Device, not even an explicit nil
### GetDnsRebindingProtection

`func (o *PlexDevice) GetDnsRebindingProtection() bool`

GetDnsRebindingProtection returns the DnsRebindingProtection field if non-nil, zero value otherwise.

### GetDnsRebindingProtectionOk

`func (o *PlexDevice) GetDnsRebindingProtectionOk() (*bool, bool)`

GetDnsRebindingProtectionOk returns a tuple with the DnsRebindingProtection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsRebindingProtection

`func (o *PlexDevice) SetDnsRebindingProtection(v bool)`

SetDnsRebindingProtection sets DnsRebindingProtection field to given value.


### GetHome

`func (o *PlexDevice) GetHome() bool`

GetHome returns the Home field if non-nil, zero value otherwise.

### GetHomeOk

`func (o *PlexDevice) GetHomeOk() (*bool, bool)`

GetHomeOk returns a tuple with the Home field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHome

`func (o *PlexDevice) SetHome(v bool)`

SetHome sets Home field to given value.


### GetHttpsRequired

`func (o *PlexDevice) GetHttpsRequired() bool`

GetHttpsRequired returns the HttpsRequired field if non-nil, zero value otherwise.

### GetHttpsRequiredOk

`func (o *PlexDevice) GetHttpsRequiredOk() (*bool, bool)`

GetHttpsRequiredOk returns a tuple with the HttpsRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpsRequired

`func (o *PlexDevice) SetHttpsRequired(v bool)`

SetHttpsRequired sets HttpsRequired field to given value.


### GetLastSeenAt

`func (o *PlexDevice) GetLastSeenAt() interface{}`

GetLastSeenAt returns the LastSeenAt field if non-nil, zero value otherwise.

### GetLastSeenAtOk

`func (o *PlexDevice) GetLastSeenAtOk() (*interface{}, bool)`

GetLastSeenAtOk returns a tuple with the LastSeenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeenAt

`func (o *PlexDevice) SetLastSeenAt(v interface{})`

SetLastSeenAt sets LastSeenAt field to given value.


### GetName

`func (o *PlexDevice) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PlexDevice) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PlexDevice) SetName(v string)`

SetName sets Name field to given value.


### GetNatLoopbackSupported

`func (o *PlexDevice) GetNatLoopbackSupported() bool`

GetNatLoopbackSupported returns the NatLoopbackSupported field if non-nil, zero value otherwise.

### GetNatLoopbackSupportedOk

`func (o *PlexDevice) GetNatLoopbackSupportedOk() (*bool, bool)`

GetNatLoopbackSupportedOk returns a tuple with the NatLoopbackSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNatLoopbackSupported

`func (o *PlexDevice) SetNatLoopbackSupported(v bool)`

SetNatLoopbackSupported sets NatLoopbackSupported field to given value.


### GetOwned

`func (o *PlexDevice) GetOwned() bool`

GetOwned returns the Owned field if non-nil, zero value otherwise.

### GetOwnedOk

`func (o *PlexDevice) GetOwnedOk() (*bool, bool)`

GetOwnedOk returns a tuple with the Owned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwned

`func (o *PlexDevice) SetOwned(v bool)`

SetOwned sets Owned field to given value.


### GetOwnerId

`func (o *PlexDevice) GetOwnerId() int32`

GetOwnerId returns the OwnerId field if non-nil, zero value otherwise.

### GetOwnerIdOk

`func (o *PlexDevice) GetOwnerIdOk() (*int32, bool)`

GetOwnerIdOk returns a tuple with the OwnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerId

`func (o *PlexDevice) SetOwnerId(v int32)`

SetOwnerId sets OwnerId field to given value.


### SetOwnerIdNil

`func (o *PlexDevice) SetOwnerIdNil(b bool)`

 SetOwnerIdNil sets the value for OwnerId to be an explicit nil

### UnsetOwnerId
`func (o *PlexDevice) UnsetOwnerId()`

UnsetOwnerId ensures that no value is present for OwnerId, not even an explicit nil
### GetPlatform

`func (o *PlexDevice) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PlexDevice) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PlexDevice) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *PlexDevice) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### SetPlatformNil

`func (o *PlexDevice) SetPlatformNil(b bool)`

 SetPlatformNil sets the value for Platform to be an explicit nil

### UnsetPlatform
`func (o *PlexDevice) UnsetPlatform()`

UnsetPlatform ensures that no value is present for Platform, not even an explicit nil
### GetPlatformVersion

`func (o *PlexDevice) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *PlexDevice) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *PlexDevice) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *PlexDevice) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### SetPlatformVersionNil

`func (o *PlexDevice) SetPlatformVersionNil(b bool)`

 SetPlatformVersionNil sets the value for PlatformVersion to be an explicit nil

### UnsetPlatformVersion
`func (o *PlexDevice) UnsetPlatformVersion()`

UnsetPlatformVersion ensures that no value is present for PlatformVersion, not even an explicit nil
### GetPresence

`func (o *PlexDevice) GetPresence() bool`

GetPresence returns the Presence field if non-nil, zero value otherwise.

### GetPresenceOk

`func (o *PlexDevice) GetPresenceOk() (*bool, bool)`

GetPresenceOk returns a tuple with the Presence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPresence

`func (o *PlexDevice) SetPresence(v bool)`

SetPresence sets Presence field to given value.


### GetProduct

`func (o *PlexDevice) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *PlexDevice) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *PlexDevice) SetProduct(v string)`

SetProduct sets Product field to given value.


### GetProductVersion

`func (o *PlexDevice) GetProductVersion() string`

GetProductVersion returns the ProductVersion field if non-nil, zero value otherwise.

### GetProductVersionOk

`func (o *PlexDevice) GetProductVersionOk() (*string, bool)`

GetProductVersionOk returns a tuple with the ProductVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductVersion

`func (o *PlexDevice) SetProductVersion(v string)`

SetProductVersion sets ProductVersion field to given value.


### GetProvides

`func (o *PlexDevice) GetProvides() string`

GetProvides returns the Provides field if non-nil, zero value otherwise.

### GetProvidesOk

`func (o *PlexDevice) GetProvidesOk() (*string, bool)`

GetProvidesOk returns a tuple with the Provides field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvides

`func (o *PlexDevice) SetProvides(v string)`

SetProvides sets Provides field to given value.


### GetPublicAddress

`func (o *PlexDevice) GetPublicAddress() string`

GetPublicAddress returns the PublicAddress field if non-nil, zero value otherwise.

### GetPublicAddressOk

`func (o *PlexDevice) GetPublicAddressOk() (*string, bool)`

GetPublicAddressOk returns a tuple with the PublicAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicAddress

`func (o *PlexDevice) SetPublicAddress(v string)`

SetPublicAddress sets PublicAddress field to given value.


### GetPublicAddressMatches

`func (o *PlexDevice) GetPublicAddressMatches() bool`

GetPublicAddressMatches returns the PublicAddressMatches field if non-nil, zero value otherwise.

### GetPublicAddressMatchesOk

`func (o *PlexDevice) GetPublicAddressMatchesOk() (*bool, bool)`

GetPublicAddressMatchesOk returns a tuple with the PublicAddressMatches field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicAddressMatches

`func (o *PlexDevice) SetPublicAddressMatches(v bool)`

SetPublicAddressMatches sets PublicAddressMatches field to given value.


### GetRelay

`func (o *PlexDevice) GetRelay() bool`

GetRelay returns the Relay field if non-nil, zero value otherwise.

### GetRelayOk

`func (o *PlexDevice) GetRelayOk() (*bool, bool)`

GetRelayOk returns a tuple with the Relay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelay

`func (o *PlexDevice) SetRelay(v bool)`

SetRelay sets Relay field to given value.


### GetSearchEnabled

`func (o *PlexDevice) GetSearchEnabled() bool`

GetSearchEnabled returns the SearchEnabled field if non-nil, zero value otherwise.

### GetSearchEnabledOk

`func (o *PlexDevice) GetSearchEnabledOk() (*bool, bool)`

GetSearchEnabledOk returns a tuple with the SearchEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchEnabled

`func (o *PlexDevice) SetSearchEnabled(v bool)`

SetSearchEnabled sets SearchEnabled field to given value.

### HasSearchEnabled

`func (o *PlexDevice) HasSearchEnabled() bool`

HasSearchEnabled returns a boolean if a field has been set.

### GetSourceTitle

`func (o *PlexDevice) GetSourceTitle() string`

GetSourceTitle returns the SourceTitle field if non-nil, zero value otherwise.

### GetSourceTitleOk

`func (o *PlexDevice) GetSourceTitleOk() (*string, bool)`

GetSourceTitleOk returns a tuple with the SourceTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTitle

`func (o *PlexDevice) SetSourceTitle(v string)`

SetSourceTitle sets SourceTitle field to given value.


### SetSourceTitleNil

`func (o *PlexDevice) SetSourceTitleNil(b bool)`

 SetSourceTitleNil sets the value for SourceTitle to be an explicit nil

### UnsetSourceTitle
`func (o *PlexDevice) UnsetSourceTitle()`

UnsetSourceTitle ensures that no value is present for SourceTitle, not even an explicit nil
### GetSynced

`func (o *PlexDevice) GetSynced() bool`

GetSynced returns the Synced field if non-nil, zero value otherwise.

### GetSyncedOk

`func (o *PlexDevice) GetSyncedOk() (*bool, bool)`

GetSyncedOk returns a tuple with the Synced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSynced

`func (o *PlexDevice) SetSynced(v bool)`

SetSynced sets Synced field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


