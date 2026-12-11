# DVRResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MediaContainer** | Pointer to [**ServerDvrResponseMediaContainer**](ServerDvrResponseMediaContainer.md) |  | [optional] 

## Methods

### NewDVRResponse

`func NewDVRResponse() *DVRResponse`

NewDVRResponse instantiates a new DVRResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDVRResponseWithDefaults

`func NewDVRResponseWithDefaults() *DVRResponse`

NewDVRResponseWithDefaults instantiates a new DVRResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMediaContainer

`func (o *DVRResponse) GetMediaContainer() ServerDvrResponseMediaContainer`

GetMediaContainer returns the MediaContainer field if non-nil, zero value otherwise.

### GetMediaContainerOk

`func (o *DVRResponse) GetMediaContainerOk() (*ServerDvrResponseMediaContainer, bool)`

GetMediaContainerOk returns a tuple with the MediaContainer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaContainer

`func (o *DVRResponse) SetMediaContainer(v ServerDvrResponseMediaContainer)`

SetMediaContainer sets MediaContainer field to given value.

### HasMediaContainer

`func (o *DVRResponse) HasMediaContainer() bool`

HasMediaContainer returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


