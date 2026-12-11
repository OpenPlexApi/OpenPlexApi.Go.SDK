# Channel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Display title of a television channel. | [optional] 
**CallSign** | Pointer to **string** |  | [optional] 
**ChannelVcn** | Pointer to **string** |  | [optional] 
**Drm** | Pointer to **bool** | Whether the channel requires DRM. | [optional] 
**Favorite** | Pointer to **bool** | Whether the channel is marked as a favorite. | [optional] 
**Hd** | Pointer to **bool** |  | [optional] 
**Identifier** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** | Key identifying a television channel. | [optional] 
**Language** | Pointer to **string** |  | [optional] 
**SignalQuality** | Pointer to **int32** | Signal quality percentage (0-100). | [optional] 
**SignalStrength** | Pointer to **int32** | Signal strength percentage (0-100). | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 

## Methods

### NewChannel

`func NewChannel() *Channel`

NewChannel instantiates a new Channel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChannelWithDefaults

`func NewChannelWithDefaults() *Channel`

NewChannelWithDefaults instantiates a new Channel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Channel) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Channel) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Channel) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Channel) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetCallSign

`func (o *Channel) GetCallSign() string`

GetCallSign returns the CallSign field if non-nil, zero value otherwise.

### GetCallSignOk

`func (o *Channel) GetCallSignOk() (*string, bool)`

GetCallSignOk returns a tuple with the CallSign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallSign

`func (o *Channel) SetCallSign(v string)`

SetCallSign sets CallSign field to given value.

### HasCallSign

`func (o *Channel) HasCallSign() bool`

HasCallSign returns a boolean if a field has been set.

### GetChannelVcn

`func (o *Channel) GetChannelVcn() string`

GetChannelVcn returns the ChannelVcn field if non-nil, zero value otherwise.

### GetChannelVcnOk

`func (o *Channel) GetChannelVcnOk() (*string, bool)`

GetChannelVcnOk returns a tuple with the ChannelVcn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelVcn

`func (o *Channel) SetChannelVcn(v string)`

SetChannelVcn sets ChannelVcn field to given value.

### HasChannelVcn

`func (o *Channel) HasChannelVcn() bool`

HasChannelVcn returns a boolean if a field has been set.

### GetDrm

`func (o *Channel) GetDrm() bool`

GetDrm returns the Drm field if non-nil, zero value otherwise.

### GetDrmOk

`func (o *Channel) GetDrmOk() (*bool, bool)`

GetDrmOk returns a tuple with the Drm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrm

`func (o *Channel) SetDrm(v bool)`

SetDrm sets Drm field to given value.

### HasDrm

`func (o *Channel) HasDrm() bool`

HasDrm returns a boolean if a field has been set.

### GetFavorite

`func (o *Channel) GetFavorite() bool`

GetFavorite returns the Favorite field if non-nil, zero value otherwise.

### GetFavoriteOk

`func (o *Channel) GetFavoriteOk() (*bool, bool)`

GetFavoriteOk returns a tuple with the Favorite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFavorite

`func (o *Channel) SetFavorite(v bool)`

SetFavorite sets Favorite field to given value.

### HasFavorite

`func (o *Channel) HasFavorite() bool`

HasFavorite returns a boolean if a field has been set.

### GetHd

`func (o *Channel) GetHd() bool`

GetHd returns the Hd field if non-nil, zero value otherwise.

### GetHdOk

`func (o *Channel) GetHdOk() (*bool, bool)`

GetHdOk returns a tuple with the Hd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHd

`func (o *Channel) SetHd(v bool)`

SetHd sets Hd field to given value.

### HasHd

`func (o *Channel) HasHd() bool`

HasHd returns a boolean if a field has been set.

### GetIdentifier

`func (o *Channel) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *Channel) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *Channel) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *Channel) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *Channel) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Channel) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Channel) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Channel) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguage

`func (o *Channel) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *Channel) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *Channel) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *Channel) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetSignalQuality

`func (o *Channel) GetSignalQuality() int32`

GetSignalQuality returns the SignalQuality field if non-nil, zero value otherwise.

### GetSignalQualityOk

`func (o *Channel) GetSignalQualityOk() (*int32, bool)`

GetSignalQualityOk returns a tuple with the SignalQuality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalQuality

`func (o *Channel) SetSignalQuality(v int32)`

SetSignalQuality sets SignalQuality field to given value.

### HasSignalQuality

`func (o *Channel) HasSignalQuality() bool`

HasSignalQuality returns a boolean if a field has been set.

### GetSignalStrength

`func (o *Channel) GetSignalStrength() int32`

GetSignalStrength returns the SignalStrength field if non-nil, zero value otherwise.

### GetSignalStrengthOk

`func (o *Channel) GetSignalStrengthOk() (*int32, bool)`

GetSignalStrengthOk returns a tuple with the SignalStrength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalStrength

`func (o *Channel) SetSignalStrength(v int32)`

SetSignalStrength sets SignalStrength field to given value.

### HasSignalStrength

`func (o *Channel) HasSignalStrength() bool`

HasSignalStrength returns a boolean if a field has been set.

### GetThumb

`func (o *Channel) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *Channel) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *Channel) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *Channel) HasThumb() bool`

HasThumb returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


