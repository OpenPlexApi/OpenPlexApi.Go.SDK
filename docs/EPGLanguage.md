# EPGLanguage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** | 3 letter language code | [optional] 

## Methods

### NewEPGLanguage

`func NewEPGLanguage() *EPGLanguage`

NewEPGLanguage instantiates a new EPGLanguage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEPGLanguageWithDefaults

`func NewEPGLanguageWithDefaults() *EPGLanguage`

NewEPGLanguageWithDefaults instantiates a new EPGLanguage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *EPGLanguage) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *EPGLanguage) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *EPGLanguage) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *EPGLanguage) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetCode

`func (o *EPGLanguage) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *EPGLanguage) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *EPGLanguage) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *EPGLanguage) HasCode() bool`

HasCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


