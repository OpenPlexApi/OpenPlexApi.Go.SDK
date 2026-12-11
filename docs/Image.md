# Image

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **string** | Purpose and intended presentation of the image. Known roles include background, backgroundSquare, banner, clearLogo, clearLogoWide, coverArt, coverPoster, coverSquare, and snapshot. Other roles may be returned. | [optional] 
**Alt** | Pointer to **string** | Title to use for accessibility. | [optional] 
**Url** | Pointer to **string** | The relative path or absolute url for the image. | [optional] 

## Methods

### NewImage

`func NewImage() *Image`

NewImage instantiates a new Image object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewImageWithDefaults

`func NewImageWithDefaults() *Image`

NewImageWithDefaults instantiates a new Image object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *Image) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Image) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Image) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Image) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAlt

`func (o *Image) GetAlt() string`

GetAlt returns the Alt field if non-nil, zero value otherwise.

### GetAltOk

`func (o *Image) GetAltOk() (*string, bool)`

GetAltOk returns a tuple with the Alt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlt

`func (o *Image) SetAlt(v string)`

SetAlt sets Alt field to given value.

### HasAlt

`func (o *Image) HasAlt() bool`

HasAlt returns a boolean if a field has been set.

### GetUrl

`func (o *Image) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Image) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Image) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *Image) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


