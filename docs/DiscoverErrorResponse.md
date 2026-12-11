# DiscoverErrorResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | Pointer to [**DiscoverError**](DiscoverError.md) |  | [optional] 

## Methods

### NewDiscoverErrorResponse

`func NewDiscoverErrorResponse() *DiscoverErrorResponse`

NewDiscoverErrorResponse instantiates a new DiscoverErrorResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDiscoverErrorResponseWithDefaults

`func NewDiscoverErrorResponseWithDefaults() *DiscoverErrorResponse`

NewDiscoverErrorResponseWithDefaults instantiates a new DiscoverErrorResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *DiscoverErrorResponse) GetError() DiscoverError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *DiscoverErrorResponse) GetErrorOk() (*DiscoverError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *DiscoverErrorResponse) SetError(v DiscoverError)`

SetError sets Error field to given value.

### HasError

`func (o *DiscoverErrorResponse) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


