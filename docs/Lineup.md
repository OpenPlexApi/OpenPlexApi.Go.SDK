# Lineup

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

## Methods

### NewLineup

`func NewLineup() *Lineup`

NewLineup instantiates a new Lineup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLineupWithDefaults

`func NewLineupWithDefaults() *Lineup`

NewLineupWithDefaults instantiates a new Lineup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Lineup) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Lineup) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Lineup) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Lineup) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Lineup) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Lineup) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Lineup) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Lineup) HasType() bool`

HasType returns a boolean if a field has been set.

### GetIdentifier

`func (o *Lineup) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *Lineup) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *Lineup) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *Lineup) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetKey

`func (o *Lineup) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Lineup) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Lineup) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Lineup) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLineupType

`func (o *Lineup) GetLineupType() ServerLineupLineupType`

GetLineupType returns the LineupType field if non-nil, zero value otherwise.

### GetLineupTypeOk

`func (o *Lineup) GetLineupTypeOk() (*ServerLineupLineupType, bool)`

GetLineupTypeOk returns a tuple with the LineupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineupType

`func (o *Lineup) SetLineupType(v ServerLineupLineupType)`

SetLineupType sets LineupType field to given value.

### HasLineupType

`func (o *Lineup) HasLineupType() bool`

HasLineupType returns a boolean if a field has been set.

### GetLocation

`func (o *Lineup) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *Lineup) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *Lineup) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *Lineup) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetUuid

`func (o *Lineup) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *Lineup) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *Lineup) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *Lineup) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


