# Player

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of the client | [optional] 
**Address** | Pointer to **string** | The remote address | [optional] 
**Local** | Pointer to **bool** | Indicating if the client is playing from the local LAN | [optional] 
**MachineIdentifier** | Pointer to **string** | The identifier of the client | [optional] 
**Model** | Pointer to **string** | The model of the client | [optional] 
**Platform** | Pointer to **string** | The platform of the client | [optional] 
**PlatformVersion** | Pointer to **string** | The platformVersion of the client | [optional] 
**Product** | Pointer to **string** | The product name of the client | [optional] 
**Relayed** | Pointer to **bool** | Indicating if the client is playing over a relay connection | [optional] 
**RemotePublicAddress** | Pointer to **string** | The client&#39;s public address | [optional] 
**Secure** | Pointer to **bool** | Indicating if the client is playing over HTTPS | [optional] 
**State** | Pointer to **string** | The client&#39;s last reported state | [optional] 
**UserID** | Pointer to **int32** | The id of the user | [optional] 
**Vendor** | Pointer to **string** | The vendor of the client | [optional] 
**Version** | Pointer to **string** | The version of the client | [optional] 
**Device** | Pointer to **string** | Device reported by the active player. | [optional] 
**Profile** | Pointer to **string** | Playback profile reported by the player. | [optional] 
**PlaybackId** | Pointer to **string** | Playback identifier reported by the player; distinct from playbackSessionId. | [optional] 
**PlaybackSessionId** | Pointer to **string** | Playback session identifier reported by the player; distinct from playbackId. | [optional] 

## Methods

### NewPlayer

`func NewPlayer() *Player`

NewPlayer instantiates a new Player object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlayerWithDefaults

`func NewPlayerWithDefaults() *Player`

NewPlayerWithDefaults instantiates a new Player object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Player) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Player) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Player) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Player) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetAddress

`func (o *Player) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *Player) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *Player) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *Player) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetLocal

`func (o *Player) GetLocal() bool`

GetLocal returns the Local field if non-nil, zero value otherwise.

### GetLocalOk

`func (o *Player) GetLocalOk() (*bool, bool)`

GetLocalOk returns a tuple with the Local field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocal

`func (o *Player) SetLocal(v bool)`

SetLocal sets Local field to given value.

### HasLocal

`func (o *Player) HasLocal() bool`

HasLocal returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *Player) GetMachineIdentifier() string`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *Player) GetMachineIdentifierOk() (*string, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *Player) SetMachineIdentifier(v string)`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *Player) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### GetModel

`func (o *Player) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *Player) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *Player) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *Player) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetPlatform

`func (o *Player) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *Player) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *Player) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *Player) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlatformVersion

`func (o *Player) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *Player) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *Player) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *Player) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### GetProduct

`func (o *Player) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *Player) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *Player) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *Player) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetRelayed

`func (o *Player) GetRelayed() bool`

GetRelayed returns the Relayed field if non-nil, zero value otherwise.

### GetRelayedOk

`func (o *Player) GetRelayedOk() (*bool, bool)`

GetRelayedOk returns a tuple with the Relayed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelayed

`func (o *Player) SetRelayed(v bool)`

SetRelayed sets Relayed field to given value.

### HasRelayed

`func (o *Player) HasRelayed() bool`

HasRelayed returns a boolean if a field has been set.

### GetRemotePublicAddress

`func (o *Player) GetRemotePublicAddress() string`

GetRemotePublicAddress returns the RemotePublicAddress field if non-nil, zero value otherwise.

### GetRemotePublicAddressOk

`func (o *Player) GetRemotePublicAddressOk() (*string, bool)`

GetRemotePublicAddressOk returns a tuple with the RemotePublicAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemotePublicAddress

`func (o *Player) SetRemotePublicAddress(v string)`

SetRemotePublicAddress sets RemotePublicAddress field to given value.

### HasRemotePublicAddress

`func (o *Player) HasRemotePublicAddress() bool`

HasRemotePublicAddress returns a boolean if a field has been set.

### GetSecure

`func (o *Player) GetSecure() bool`

GetSecure returns the Secure field if non-nil, zero value otherwise.

### GetSecureOk

`func (o *Player) GetSecureOk() (*bool, bool)`

GetSecureOk returns a tuple with the Secure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecure

`func (o *Player) SetSecure(v bool)`

SetSecure sets Secure field to given value.

### HasSecure

`func (o *Player) HasSecure() bool`

HasSecure returns a boolean if a field has been set.

### GetState

`func (o *Player) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *Player) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *Player) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *Player) HasState() bool`

HasState returns a boolean if a field has been set.

### GetUserID

`func (o *Player) GetUserID() int32`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *Player) GetUserIDOk() (*int32, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *Player) SetUserID(v int32)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *Player) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetVendor

`func (o *Player) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *Player) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *Player) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *Player) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetVersion

`func (o *Player) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *Player) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *Player) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *Player) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetDevice

`func (o *Player) GetDevice() string`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *Player) GetDeviceOk() (*string, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *Player) SetDevice(v string)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *Player) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetProfile

`func (o *Player) GetProfile() string`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *Player) GetProfileOk() (*string, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *Player) SetProfile(v string)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *Player) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetPlaybackId

`func (o *Player) GetPlaybackId() string`

GetPlaybackId returns the PlaybackId field if non-nil, zero value otherwise.

### GetPlaybackIdOk

`func (o *Player) GetPlaybackIdOk() (*string, bool)`

GetPlaybackIdOk returns a tuple with the PlaybackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaybackId

`func (o *Player) SetPlaybackId(v string)`

SetPlaybackId sets PlaybackId field to given value.

### HasPlaybackId

`func (o *Player) HasPlaybackId() bool`

HasPlaybackId returns a boolean if a field has been set.

### GetPlaybackSessionId

`func (o *Player) GetPlaybackSessionId() string`

GetPlaybackSessionId returns the PlaybackSessionId field if non-nil, zero value otherwise.

### GetPlaybackSessionIdOk

`func (o *Player) GetPlaybackSessionIdOk() (*string, bool)`

GetPlaybackSessionIdOk returns a tuple with the PlaybackSessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaybackSessionId

`func (o *Player) SetPlaybackSessionId(v string)`

SetPlaybackSessionId sets PlaybackSessionId field to given value.

### HasPlaybackSessionId

`func (o *Player) HasPlaybackSessionId() bool`

HasPlaybackSessionId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


