# MarkerResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to [**MarkerType**](MarkerType.md) |  | [optional] 
**Color** | Pointer to **string** |  | [optional] 
**EndTimeOffset** | Pointer to **int32** |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**StartTimeOffset** | Pointer to **int32** |  | [optional] 
**Final** | Pointer to **bool** | Whether the credits marker runs to the end of the item, when reported. | [optional] 

## Methods

### NewMarkerResponseMediaContainer

`func NewMarkerResponseMediaContainer() *MarkerResponseMediaContainer`

NewMarkerResponseMediaContainer instantiates a new MarkerResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMarkerResponseMediaContainerWithDefaults

`func NewMarkerResponseMediaContainerWithDefaults() *MarkerResponseMediaContainer`

NewMarkerResponseMediaContainerWithDefaults instantiates a new MarkerResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *MarkerResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MarkerResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MarkerResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *MarkerResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *MarkerResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *MarkerResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *MarkerResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *MarkerResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *MarkerResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *MarkerResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *MarkerResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *MarkerResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *MarkerResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *MarkerResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *MarkerResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *MarkerResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetTitle

`func (o *MarkerResponseMediaContainer) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MarkerResponseMediaContainer) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MarkerResponseMediaContainer) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MarkerResponseMediaContainer) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *MarkerResponseMediaContainer) GetType() MarkerType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MarkerResponseMediaContainer) GetTypeOk() (*MarkerType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MarkerResponseMediaContainer) SetType(v MarkerType)`

SetType sets Type field to given value.

### HasType

`func (o *MarkerResponseMediaContainer) HasType() bool`

HasType returns a boolean if a field has been set.

### GetColor

`func (o *MarkerResponseMediaContainer) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *MarkerResponseMediaContainer) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *MarkerResponseMediaContainer) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *MarkerResponseMediaContainer) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetEndTimeOffset

`func (o *MarkerResponseMediaContainer) GetEndTimeOffset() int32`

GetEndTimeOffset returns the EndTimeOffset field if non-nil, zero value otherwise.

### GetEndTimeOffsetOk

`func (o *MarkerResponseMediaContainer) GetEndTimeOffsetOk() (*int32, bool)`

GetEndTimeOffsetOk returns a tuple with the EndTimeOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeOffset

`func (o *MarkerResponseMediaContainer) SetEndTimeOffset(v int32)`

SetEndTimeOffset sets EndTimeOffset field to given value.

### HasEndTimeOffset

`func (o *MarkerResponseMediaContainer) HasEndTimeOffset() bool`

HasEndTimeOffset returns a boolean if a field has been set.

### GetId

`func (o *MarkerResponseMediaContainer) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MarkerResponseMediaContainer) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MarkerResponseMediaContainer) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *MarkerResponseMediaContainer) HasId() bool`

HasId returns a boolean if a field has been set.

### GetStartTimeOffset

`func (o *MarkerResponseMediaContainer) GetStartTimeOffset() int32`

GetStartTimeOffset returns the StartTimeOffset field if non-nil, zero value otherwise.

### GetStartTimeOffsetOk

`func (o *MarkerResponseMediaContainer) GetStartTimeOffsetOk() (*int32, bool)`

GetStartTimeOffsetOk returns a tuple with the StartTimeOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeOffset

`func (o *MarkerResponseMediaContainer) SetStartTimeOffset(v int32)`

SetStartTimeOffset sets StartTimeOffset field to given value.

### HasStartTimeOffset

`func (o *MarkerResponseMediaContainer) HasStartTimeOffset() bool`

HasStartTimeOffset returns a boolean if a field has been set.

### GetFinal

`func (o *MarkerResponseMediaContainer) GetFinal() bool`

GetFinal returns the Final field if non-nil, zero value otherwise.

### GetFinalOk

`func (o *MarkerResponseMediaContainer) GetFinalOk() (*bool, bool)`

GetFinalOk returns a tuple with the Final field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinal

`func (o *MarkerResponseMediaContainer) SetFinal(v bool)`

SetFinal sets Final field to given value.

### HasFinal

`func (o *MarkerResponseMediaContainer) HasFinal() bool`

HasFinal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


