# SectionLocation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** |  | [optional] 
**Path** | Pointer to **string** | The path of where this directory exists on disk | [optional] 

## Methods

### NewSectionLocation

`func NewSectionLocation() *SectionLocation`

NewSectionLocation instantiates a new SectionLocation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSectionLocationWithDefaults

`func NewSectionLocationWithDefaults() *SectionLocation`

NewSectionLocationWithDefaults instantiates a new SectionLocation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SectionLocation) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SectionLocation) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SectionLocation) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *SectionLocation) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPath

`func (o *SectionLocation) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *SectionLocation) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *SectionLocation) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *SectionLocation) HasPath() bool`

HasPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


