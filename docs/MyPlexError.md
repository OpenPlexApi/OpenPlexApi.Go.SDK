# MyPlexError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | Pointer to **string** | Error text reported in the server&#39;s MyPlex status. | [optional] 

## Methods

### NewMyPlexError

`func NewMyPlexError() *MyPlexError`

NewMyPlexError instantiates a new MyPlexError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMyPlexErrorWithDefaults

`func NewMyPlexErrorWithDefaults() *MyPlexError`

NewMyPlexErrorWithDefaults instantiates a new MyPlexError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *MyPlexError) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *MyPlexError) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *MyPlexError) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *MyPlexError) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


