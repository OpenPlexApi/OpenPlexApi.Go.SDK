# ProviderEPGAiring

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int64** |  | [optional] 
**BeginsAt** | Pointer to **int64** | Scheduled airing start, in Unix epoch seconds. | [optional] 
**EndsAt** | Pointer to **int64** | Scheduled airing end, in Unix epoch seconds. | [optional] 
**ChannelID** | Pointer to **int32** | Numeric channel tag identifier associated with the airing, distinct from channelIdentifier. | [optional] 
**ChannelIdentifier** | Pointer to **string** | Provider channel identifier used by the lineup and tuning flow. | [optional] 
**ChannelVcn** | Pointer to **string** | Virtual channel number on the airing. Recorded grid values are strings, including dotted numbers. | [optional] 
**ChannelTitle** | Pointer to **string** | Display title of a television channel. | [optional] 
**ChannelCallSign** | Pointer to **string** |  | [optional] 
**ChannelThumb** | Pointer to **string** |  | [optional] 
**GridKey** | Pointer to **string** | Grid lookup key advertised for the provider channel. | [optional] 
**Protocol** | Pointer to **string** | Protocol advertised for this airing, for example livetv; no exhaustive set is inferred. | [optional] 
**AudioChannels** | Pointer to **int32** |  | [optional] 
**Duration** | Pointer to **int32** |  | [optional] 
**VideoResolution** | Pointer to **string** |  | [optional] 

## Methods

### NewProviderEPGAiring

`func NewProviderEPGAiring() *ProviderEPGAiring`

NewProviderEPGAiring instantiates a new ProviderEPGAiring object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderEPGAiringWithDefaults

`func NewProviderEPGAiringWithDefaults() *ProviderEPGAiring`

NewProviderEPGAiringWithDefaults instantiates a new ProviderEPGAiring object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ProviderEPGAiring) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProviderEPGAiring) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProviderEPGAiring) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *ProviderEPGAiring) HasId() bool`

HasId returns a boolean if a field has been set.

### GetBeginsAt

`func (o *ProviderEPGAiring) GetBeginsAt() int64`

GetBeginsAt returns the BeginsAt field if non-nil, zero value otherwise.

### GetBeginsAtOk

`func (o *ProviderEPGAiring) GetBeginsAtOk() (*int64, bool)`

GetBeginsAtOk returns a tuple with the BeginsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBeginsAt

`func (o *ProviderEPGAiring) SetBeginsAt(v int64)`

SetBeginsAt sets BeginsAt field to given value.

### HasBeginsAt

`func (o *ProviderEPGAiring) HasBeginsAt() bool`

HasBeginsAt returns a boolean if a field has been set.

### GetEndsAt

`func (o *ProviderEPGAiring) GetEndsAt() int64`

GetEndsAt returns the EndsAt field if non-nil, zero value otherwise.

### GetEndsAtOk

`func (o *ProviderEPGAiring) GetEndsAtOk() (*int64, bool)`

GetEndsAtOk returns a tuple with the EndsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndsAt

`func (o *ProviderEPGAiring) SetEndsAt(v int64)`

SetEndsAt sets EndsAt field to given value.

### HasEndsAt

`func (o *ProviderEPGAiring) HasEndsAt() bool`

HasEndsAt returns a boolean if a field has been set.

### GetChannelID

`func (o *ProviderEPGAiring) GetChannelID() int32`

GetChannelID returns the ChannelID field if non-nil, zero value otherwise.

### GetChannelIDOk

`func (o *ProviderEPGAiring) GetChannelIDOk() (*int32, bool)`

GetChannelIDOk returns a tuple with the ChannelID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelID

`func (o *ProviderEPGAiring) SetChannelID(v int32)`

SetChannelID sets ChannelID field to given value.

### HasChannelID

`func (o *ProviderEPGAiring) HasChannelID() bool`

HasChannelID returns a boolean if a field has been set.

### GetChannelIdentifier

`func (o *ProviderEPGAiring) GetChannelIdentifier() string`

GetChannelIdentifier returns the ChannelIdentifier field if non-nil, zero value otherwise.

### GetChannelIdentifierOk

`func (o *ProviderEPGAiring) GetChannelIdentifierOk() (*string, bool)`

GetChannelIdentifierOk returns a tuple with the ChannelIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelIdentifier

`func (o *ProviderEPGAiring) SetChannelIdentifier(v string)`

SetChannelIdentifier sets ChannelIdentifier field to given value.

### HasChannelIdentifier

`func (o *ProviderEPGAiring) HasChannelIdentifier() bool`

HasChannelIdentifier returns a boolean if a field has been set.

### GetChannelVcn

`func (o *ProviderEPGAiring) GetChannelVcn() string`

GetChannelVcn returns the ChannelVcn field if non-nil, zero value otherwise.

### GetChannelVcnOk

`func (o *ProviderEPGAiring) GetChannelVcnOk() (*string, bool)`

GetChannelVcnOk returns a tuple with the ChannelVcn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelVcn

`func (o *ProviderEPGAiring) SetChannelVcn(v string)`

SetChannelVcn sets ChannelVcn field to given value.

### HasChannelVcn

`func (o *ProviderEPGAiring) HasChannelVcn() bool`

HasChannelVcn returns a boolean if a field has been set.

### GetChannelTitle

`func (o *ProviderEPGAiring) GetChannelTitle() string`

GetChannelTitle returns the ChannelTitle field if non-nil, zero value otherwise.

### GetChannelTitleOk

`func (o *ProviderEPGAiring) GetChannelTitleOk() (*string, bool)`

GetChannelTitleOk returns a tuple with the ChannelTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelTitle

`func (o *ProviderEPGAiring) SetChannelTitle(v string)`

SetChannelTitle sets ChannelTitle field to given value.

### HasChannelTitle

`func (o *ProviderEPGAiring) HasChannelTitle() bool`

HasChannelTitle returns a boolean if a field has been set.

### GetChannelCallSign

`func (o *ProviderEPGAiring) GetChannelCallSign() string`

GetChannelCallSign returns the ChannelCallSign field if non-nil, zero value otherwise.

### GetChannelCallSignOk

`func (o *ProviderEPGAiring) GetChannelCallSignOk() (*string, bool)`

GetChannelCallSignOk returns a tuple with the ChannelCallSign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelCallSign

`func (o *ProviderEPGAiring) SetChannelCallSign(v string)`

SetChannelCallSign sets ChannelCallSign field to given value.

### HasChannelCallSign

`func (o *ProviderEPGAiring) HasChannelCallSign() bool`

HasChannelCallSign returns a boolean if a field has been set.

### GetChannelThumb

`func (o *ProviderEPGAiring) GetChannelThumb() string`

GetChannelThumb returns the ChannelThumb field if non-nil, zero value otherwise.

### GetChannelThumbOk

`func (o *ProviderEPGAiring) GetChannelThumbOk() (*string, bool)`

GetChannelThumbOk returns a tuple with the ChannelThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelThumb

`func (o *ProviderEPGAiring) SetChannelThumb(v string)`

SetChannelThumb sets ChannelThumb field to given value.

### HasChannelThumb

`func (o *ProviderEPGAiring) HasChannelThumb() bool`

HasChannelThumb returns a boolean if a field has been set.

### GetGridKey

`func (o *ProviderEPGAiring) GetGridKey() string`

GetGridKey returns the GridKey field if non-nil, zero value otherwise.

### GetGridKeyOk

`func (o *ProviderEPGAiring) GetGridKeyOk() (*string, bool)`

GetGridKeyOk returns a tuple with the GridKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGridKey

`func (o *ProviderEPGAiring) SetGridKey(v string)`

SetGridKey sets GridKey field to given value.

### HasGridKey

`func (o *ProviderEPGAiring) HasGridKey() bool`

HasGridKey returns a boolean if a field has been set.

### GetProtocol

`func (o *ProviderEPGAiring) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *ProviderEPGAiring) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *ProviderEPGAiring) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *ProviderEPGAiring) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetAudioChannels

`func (o *ProviderEPGAiring) GetAudioChannels() int32`

GetAudioChannels returns the AudioChannels field if non-nil, zero value otherwise.

### GetAudioChannelsOk

`func (o *ProviderEPGAiring) GetAudioChannelsOk() (*int32, bool)`

GetAudioChannelsOk returns a tuple with the AudioChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioChannels

`func (o *ProviderEPGAiring) SetAudioChannels(v int32)`

SetAudioChannels sets AudioChannels field to given value.

### HasAudioChannels

`func (o *ProviderEPGAiring) HasAudioChannels() bool`

HasAudioChannels returns a boolean if a field has been set.

### GetDuration

`func (o *ProviderEPGAiring) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ProviderEPGAiring) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ProviderEPGAiring) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ProviderEPGAiring) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetVideoResolution

`func (o *ProviderEPGAiring) GetVideoResolution() string`

GetVideoResolution returns the VideoResolution field if non-nil, zero value otherwise.

### GetVideoResolutionOk

`func (o *ProviderEPGAiring) GetVideoResolutionOk() (*string, bool)`

GetVideoResolutionOk returns a tuple with the VideoResolution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoResolution

`func (o *ProviderEPGAiring) SetVideoResolution(v string)`

SetVideoResolution sets VideoResolution field to given value.

### HasVideoResolution

`func (o *ProviderEPGAiring) HasVideoResolution() bool`

HasVideoResolution returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


