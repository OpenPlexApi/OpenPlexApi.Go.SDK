# Marker

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to [**MarkerType**](MarkerType.md) |  | [optional] 
**Color** | Pointer to **string** |  | [optional] 
**EndTimeOffset** | Pointer to **int32** |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**StartTimeOffset** | Pointer to **int32** |  | [optional] 
**Final** | Pointer to **bool** | Whether the credits marker runs to the end of the item, when reported. | [optional] 

## Methods

### NewMarker

`func NewMarker() *Marker`

NewMarker instantiates a new Marker object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMarkerWithDefaults

`func NewMarkerWithDefaults() *Marker`

NewMarkerWithDefaults instantiates a new Marker object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Marker) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Marker) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Marker) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Marker) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Marker) GetType() MarkerType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Marker) GetTypeOk() (*MarkerType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Marker) SetType(v MarkerType)`

SetType sets Type field to given value.

### HasType

`func (o *Marker) HasType() bool`

HasType returns a boolean if a field has been set.

### GetColor

`func (o *Marker) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *Marker) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *Marker) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *Marker) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetEndTimeOffset

`func (o *Marker) GetEndTimeOffset() int32`

GetEndTimeOffset returns the EndTimeOffset field if non-nil, zero value otherwise.

### GetEndTimeOffsetOk

`func (o *Marker) GetEndTimeOffsetOk() (*int32, bool)`

GetEndTimeOffsetOk returns a tuple with the EndTimeOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeOffset

`func (o *Marker) SetEndTimeOffset(v int32)`

SetEndTimeOffset sets EndTimeOffset field to given value.

### HasEndTimeOffset

`func (o *Marker) HasEndTimeOffset() bool`

HasEndTimeOffset returns a boolean if a field has been set.

### GetId

`func (o *Marker) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Marker) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Marker) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *Marker) HasId() bool`

HasId returns a boolean if a field has been set.

### GetStartTimeOffset

`func (o *Marker) GetStartTimeOffset() int32`

GetStartTimeOffset returns the StartTimeOffset field if non-nil, zero value otherwise.

### GetStartTimeOffsetOk

`func (o *Marker) GetStartTimeOffsetOk() (*int32, bool)`

GetStartTimeOffsetOk returns a tuple with the StartTimeOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeOffset

`func (o *Marker) SetStartTimeOffset(v int32)`

SetStartTimeOffset sets StartTimeOffset field to given value.

### HasStartTimeOffset

`func (o *Marker) HasStartTimeOffset() bool`

HasStartTimeOffset returns a boolean if a field has been set.

### GetFinal

`func (o *Marker) GetFinal() bool`

GetFinal returns the Final field if non-nil, zero value otherwise.

### GetFinalOk

`func (o *Marker) GetFinalOk() (*bool, bool)`

GetFinalOk returns a tuple with the Final field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinal

`func (o *Marker) SetFinal(v bool)`

SetFinal sets Final field to given value.

### HasFinal

`func (o *Marker) HasFinal() bool`

HasFinal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


