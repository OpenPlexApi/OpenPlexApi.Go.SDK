# ProviderEPGChannel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Provider channel identifier used by the lineup and tuning flow. | [optional] 
**GridKey** | Pointer to **string** | Grid lookup key advertised for the provider channel. | [optional] 
**Vcn** | Pointer to [**EpgChannelVcn**](EpgChannelVcn.md) |  | [optional] 
**Hd** | Pointer to **bool** |  | [optional] 
**IsHd** | Pointer to [**EpgChannelIsHd**](EpgChannelIsHd.md) |  | [optional] 
**Thumb** | Pointer to **NullableString** | Channel thumbnail reference, or null when the recorded provider supplies no image. | [optional] 
**Title** | Pointer to **string** | Display title of a television channel. | [optional] 
**CallSign** | Pointer to **string** |  | [optional] 
**Language** | Pointer to **string** |  | [optional] 

## Methods

### NewProviderEPGChannel

`func NewProviderEPGChannel() *ProviderEPGChannel`

NewProviderEPGChannel instantiates a new ProviderEPGChannel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderEPGChannelWithDefaults

`func NewProviderEPGChannelWithDefaults() *ProviderEPGChannel`

NewProviderEPGChannelWithDefaults instantiates a new ProviderEPGChannel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ProviderEPGChannel) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProviderEPGChannel) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProviderEPGChannel) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ProviderEPGChannel) HasId() bool`

HasId returns a boolean if a field has been set.

### GetGridKey

`func (o *ProviderEPGChannel) GetGridKey() string`

GetGridKey returns the GridKey field if non-nil, zero value otherwise.

### GetGridKeyOk

`func (o *ProviderEPGChannel) GetGridKeyOk() (*string, bool)`

GetGridKeyOk returns a tuple with the GridKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGridKey

`func (o *ProviderEPGChannel) SetGridKey(v string)`

SetGridKey sets GridKey field to given value.

### HasGridKey

`func (o *ProviderEPGChannel) HasGridKey() bool`

HasGridKey returns a boolean if a field has been set.

### GetVcn

`func (o *ProviderEPGChannel) GetVcn() EpgChannelVcn`

GetVcn returns the Vcn field if non-nil, zero value otherwise.

### GetVcnOk

`func (o *ProviderEPGChannel) GetVcnOk() (*EpgChannelVcn, bool)`

GetVcnOk returns a tuple with the Vcn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVcn

`func (o *ProviderEPGChannel) SetVcn(v EpgChannelVcn)`

SetVcn sets Vcn field to given value.

### HasVcn

`func (o *ProviderEPGChannel) HasVcn() bool`

HasVcn returns a boolean if a field has been set.

### GetHd

`func (o *ProviderEPGChannel) GetHd() bool`

GetHd returns the Hd field if non-nil, zero value otherwise.

### GetHdOk

`func (o *ProviderEPGChannel) GetHdOk() (*bool, bool)`

GetHdOk returns a tuple with the Hd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHd

`func (o *ProviderEPGChannel) SetHd(v bool)`

SetHd sets Hd field to given value.

### HasHd

`func (o *ProviderEPGChannel) HasHd() bool`

HasHd returns a boolean if a field has been set.

### GetIsHd

`func (o *ProviderEPGChannel) GetIsHd() EpgChannelIsHd`

GetIsHd returns the IsHd field if non-nil, zero value otherwise.

### GetIsHdOk

`func (o *ProviderEPGChannel) GetIsHdOk() (*EpgChannelIsHd, bool)`

GetIsHdOk returns a tuple with the IsHd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsHd

`func (o *ProviderEPGChannel) SetIsHd(v EpgChannelIsHd)`

SetIsHd sets IsHd field to given value.

### HasIsHd

`func (o *ProviderEPGChannel) HasIsHd() bool`

HasIsHd returns a boolean if a field has been set.

### GetThumb

`func (o *ProviderEPGChannel) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *ProviderEPGChannel) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *ProviderEPGChannel) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *ProviderEPGChannel) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### SetThumbNil

`func (o *ProviderEPGChannel) SetThumbNil(b bool)`

 SetThumbNil sets the value for Thumb to be an explicit nil

### UnsetThumb
`func (o *ProviderEPGChannel) UnsetThumb()`

UnsetThumb ensures that no value is present for Thumb, not even an explicit nil
### GetTitle

`func (o *ProviderEPGChannel) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ProviderEPGChannel) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ProviderEPGChannel) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ProviderEPGChannel) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetCallSign

`func (o *ProviderEPGChannel) GetCallSign() string`

GetCallSign returns the CallSign field if non-nil, zero value otherwise.

### GetCallSignOk

`func (o *ProviderEPGChannel) GetCallSignOk() (*string, bool)`

GetCallSignOk returns a tuple with the CallSign field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallSign

`func (o *ProviderEPGChannel) SetCallSign(v string)`

SetCallSign sets CallSign field to given value.

### HasCallSign

`func (o *ProviderEPGChannel) HasCallSign() bool`

HasCallSign returns a boolean if a field has been set.

### GetLanguage

`func (o *ProviderEPGChannel) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *ProviderEPGChannel) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *ProviderEPGChannel) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *ProviderEPGChannel) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


