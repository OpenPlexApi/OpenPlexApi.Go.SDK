# EPGCountry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**Example** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** | Three letter code | [optional] 
**Flavor** | Pointer to [**ServerEpgCountryFlavor**](ServerEpgCountryFlavor.md) |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**Language** | Pointer to **string** | Three letter language code | [optional] 
**LanguageTitle** | Pointer to **string** | The title of the language | [optional] 

## Methods

### NewEPGCountry

`func NewEPGCountry() *EPGCountry`

NewEPGCountry instantiates a new EPGCountry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEPGCountryWithDefaults

`func NewEPGCountryWithDefaults() *EPGCountry`

NewEPGCountryWithDefaults instantiates a new EPGCountry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *EPGCountry) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *EPGCountry) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *EPGCountry) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *EPGCountry) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *EPGCountry) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EPGCountry) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EPGCountry) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *EPGCountry) HasType() bool`

HasType returns a boolean if a field has been set.

### GetExample

`func (o *EPGCountry) GetExample() string`

GetExample returns the Example field if non-nil, zero value otherwise.

### GetExampleOk

`func (o *EPGCountry) GetExampleOk() (*string, bool)`

GetExampleOk returns a tuple with the Example field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExample

`func (o *EPGCountry) SetExample(v string)`

SetExample sets Example field to given value.

### HasExample

`func (o *EPGCountry) HasExample() bool`

HasExample returns a boolean if a field has been set.

### GetCode

`func (o *EPGCountry) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *EPGCountry) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *EPGCountry) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *EPGCountry) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetFlavor

`func (o *EPGCountry) GetFlavor() ServerEpgCountryFlavor`

GetFlavor returns the Flavor field if non-nil, zero value otherwise.

### GetFlavorOk

`func (o *EPGCountry) GetFlavorOk() (*ServerEpgCountryFlavor, bool)`

GetFlavorOk returns a tuple with the Flavor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlavor

`func (o *EPGCountry) SetFlavor(v ServerEpgCountryFlavor)`

SetFlavor sets Flavor field to given value.

### HasFlavor

`func (o *EPGCountry) HasFlavor() bool`

HasFlavor returns a boolean if a field has been set.

### GetKey

`func (o *EPGCountry) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *EPGCountry) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *EPGCountry) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *EPGCountry) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguage

`func (o *EPGCountry) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *EPGCountry) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *EPGCountry) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *EPGCountry) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetLanguageTitle

`func (o *EPGCountry) GetLanguageTitle() string`

GetLanguageTitle returns the LanguageTitle field if non-nil, zero value otherwise.

### GetLanguageTitleOk

`func (o *EPGCountry) GetLanguageTitleOk() (*string, bool)`

GetLanguageTitleOk returns a tuple with the LanguageTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageTitle

`func (o *EPGCountry) SetLanguageTitle(v string)`

SetLanguageTitle sets LanguageTitle field to given value.

### HasLanguageTitle

`func (o *EPGCountry) HasLanguageTitle() bool`

HasLanguageTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


