# GetCollectionImageCompositeParameter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **int32** | Limit composite to specified metadata types | [optional] 
**Format** | Pointer to **string** | The image type | [optional] 
**BackgroundColor** | Pointer to **string** | 6 character hex RGB value for background color for image | [optional] 
**Border** | Pointer to **int32** | The width of the intra-image border | [optional] 
**Cols** | Pointer to **int32** | Number of columns to construct in the composite image | [optional] 
**Crop** | Pointer to **string** | Where to crop source images to fit into composite image proportions | [optional] 
**Height** | Pointer to **int32** | The height of the image | [optional] 
**Media** | Pointer to **string** | The default image type to use as the sources | [optional] 
**Repeat** | Pointer to **bool** | Allow repetion of images if there are not enough source images to fill grid | [optional] 
**Rows** | Pointer to **int32** | Number of rows to construct in the composite image | [optional] 
**Width** | Pointer to **int32** | The width of the image | [optional] 

## Methods

### NewGetCollectionImageCompositeParameter

`func NewGetCollectionImageCompositeParameter() *GetCollectionImageCompositeParameter`

NewGetCollectionImageCompositeParameter instantiates a new GetCollectionImageCompositeParameter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCollectionImageCompositeParameterWithDefaults

`func NewGetCollectionImageCompositeParameterWithDefaults() *GetCollectionImageCompositeParameter`

NewGetCollectionImageCompositeParameterWithDefaults instantiates a new GetCollectionImageCompositeParameter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *GetCollectionImageCompositeParameter) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GetCollectionImageCompositeParameter) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GetCollectionImageCompositeParameter) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *GetCollectionImageCompositeParameter) HasType() bool`

HasType returns a boolean if a field has been set.

### GetFormat

`func (o *GetCollectionImageCompositeParameter) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *GetCollectionImageCompositeParameter) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *GetCollectionImageCompositeParameter) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *GetCollectionImageCompositeParameter) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetBackgroundColor

`func (o *GetCollectionImageCompositeParameter) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *GetCollectionImageCompositeParameter) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *GetCollectionImageCompositeParameter) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *GetCollectionImageCompositeParameter) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### GetBorder

`func (o *GetCollectionImageCompositeParameter) GetBorder() int32`

GetBorder returns the Border field if non-nil, zero value otherwise.

### GetBorderOk

`func (o *GetCollectionImageCompositeParameter) GetBorderOk() (*int32, bool)`

GetBorderOk returns a tuple with the Border field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorder

`func (o *GetCollectionImageCompositeParameter) SetBorder(v int32)`

SetBorder sets Border field to given value.

### HasBorder

`func (o *GetCollectionImageCompositeParameter) HasBorder() bool`

HasBorder returns a boolean if a field has been set.

### GetCols

`func (o *GetCollectionImageCompositeParameter) GetCols() int32`

GetCols returns the Cols field if non-nil, zero value otherwise.

### GetColsOk

`func (o *GetCollectionImageCompositeParameter) GetColsOk() (*int32, bool)`

GetColsOk returns a tuple with the Cols field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCols

`func (o *GetCollectionImageCompositeParameter) SetCols(v int32)`

SetCols sets Cols field to given value.

### HasCols

`func (o *GetCollectionImageCompositeParameter) HasCols() bool`

HasCols returns a boolean if a field has been set.

### GetCrop

`func (o *GetCollectionImageCompositeParameter) GetCrop() string`

GetCrop returns the Crop field if non-nil, zero value otherwise.

### GetCropOk

`func (o *GetCollectionImageCompositeParameter) GetCropOk() (*string, bool)`

GetCropOk returns a tuple with the Crop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrop

`func (o *GetCollectionImageCompositeParameter) SetCrop(v string)`

SetCrop sets Crop field to given value.

### HasCrop

`func (o *GetCollectionImageCompositeParameter) HasCrop() bool`

HasCrop returns a boolean if a field has been set.

### GetHeight

`func (o *GetCollectionImageCompositeParameter) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *GetCollectionImageCompositeParameter) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *GetCollectionImageCompositeParameter) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *GetCollectionImageCompositeParameter) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetMedia

`func (o *GetCollectionImageCompositeParameter) GetMedia() string`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *GetCollectionImageCompositeParameter) GetMediaOk() (*string, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *GetCollectionImageCompositeParameter) SetMedia(v string)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *GetCollectionImageCompositeParameter) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetRepeat

`func (o *GetCollectionImageCompositeParameter) GetRepeat() bool`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *GetCollectionImageCompositeParameter) GetRepeatOk() (*bool, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *GetCollectionImageCompositeParameter) SetRepeat(v bool)`

SetRepeat sets Repeat field to given value.

### HasRepeat

`func (o *GetCollectionImageCompositeParameter) HasRepeat() bool`

HasRepeat returns a boolean if a field has been set.

### GetRows

`func (o *GetCollectionImageCompositeParameter) GetRows() int32`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *GetCollectionImageCompositeParameter) GetRowsOk() (*int32, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *GetCollectionImageCompositeParameter) SetRows(v int32)`

SetRows sets Rows field to given value.

### HasRows

`func (o *GetCollectionImageCompositeParameter) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetWidth

`func (o *GetCollectionImageCompositeParameter) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *GetCollectionImageCompositeParameter) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *GetCollectionImageCompositeParameter) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *GetCollectionImageCompositeParameter) HasWidth() bool`

HasWidth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


