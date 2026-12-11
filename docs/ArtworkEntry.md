# ArtworkEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of the metadata item. | [optional] 
**Type** | Pointer to [**ArtworkType**](ArtworkType.md) |  | [optional] 
**Key** | Pointer to **string** | The path to the artwork. | [optional] 

## Methods

### NewArtworkEntry

`func NewArtworkEntry() *ArtworkEntry`

NewArtworkEntry instantiates a new ArtworkEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewArtworkEntryWithDefaults

`func NewArtworkEntryWithDefaults() *ArtworkEntry`

NewArtworkEntryWithDefaults instantiates a new ArtworkEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ArtworkEntry) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ArtworkEntry) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ArtworkEntry) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ArtworkEntry) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *ArtworkEntry) GetType() ArtworkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ArtworkEntry) GetTypeOk() (*ArtworkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ArtworkEntry) SetType(v ArtworkType)`

SetType sets Type field to given value.

### HasType

`func (o *ArtworkEntry) HasType() bool`

HasType returns a boolean if a field has been set.

### GetKey

`func (o *ArtworkEntry) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ArtworkEntry) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ArtworkEntry) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ArtworkEntry) HasKey() bool`

HasKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


