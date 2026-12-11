# LineupChannelsResponseMediaContainerAllOfLineupInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** | The type of this object (&#x60;lineup&#x60; in this case) | [optional] 
**Identifier** | Pointer to **string** | Lineup identifier. | [optional] 
**Key** | Pointer to **string** | API key for this lineup. | [optional] 
**LineupType** | Pointer to [**ServerLineupLineupType**](ServerLineupLineupType.md) |  | [optional] 
**Location** | Pointer to **string** |  | [optional] 
**Uuid** | Pointer to **string** | The uuid of this lineup | [optional] 
**Channel** | Pointer to [**[]Channel**](Channel.md) |  | [optional] 

## Methods

### NewLineupChannelsResponseMediaContainerAllOfLineupInner

`func NewLineupChannelsResponseMediaContainerAllOfLineupInner() *LineupChannelsResponseMediaContainerAllOfLineupInner`

NewLineupChannelsResponseMediaContainerAllOfLineupInner instantiates a new LineupChannelsResponseMediaContainerAllOfLineupInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLineupChannelsResponseMediaContainerAllOfLineupInnerWithDefaults

`func NewLineupChannelsResponseMediaContainerAllOfLineupInnerWithDefaults() *LineupChannelsResponseMediaContainerAllOfLineupInner`

NewLineupChannelsResponseMediaContainerAllOfLineupInnerWithDefaults instantiates a new LineupChannelsResponseMediaContainerAllOfLineupInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasType() bool`

HasType returns a boolean if a field has been set.

### GetIdentifier

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLineupType

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetLineupType() ServerLineupLineupType`

GetLineupType returns the LineupType field if non-nil, zero value otherwise.

### GetLineupTypeOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetLineupTypeOk() (*ServerLineupLineupType, bool)`

GetLineupTypeOk returns a tuple with the LineupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineupType

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetLineupType(v ServerLineupLineupType)`

SetLineupType sets LineupType field to given value.

### HasLineupType

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasLineupType() bool`

HasLineupType returns a boolean if a field has been set.

### GetLocation

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetUuid

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasUuid() bool`

HasUuid returns a boolean if a field has been set.

### GetChannel

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetChannel() []Channel`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) GetChannelOk() (*[]Channel, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) SetChannel(v []Channel)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *LineupChannelsResponseMediaContainerAllOfLineupInner) HasChannel() bool`

HasChannel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


