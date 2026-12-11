# StatusNotification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 

## Methods

### NewStatusNotification

`func NewStatusNotification() *StatusNotification`

NewStatusNotification instantiates a new StatusNotification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStatusNotificationWithDefaults

`func NewStatusNotificationWithDefaults() *StatusNotification`

NewStatusNotificationWithDefaults instantiates a new StatusNotification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *StatusNotification) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *StatusNotification) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *StatusNotification) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *StatusNotification) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *StatusNotification) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *StatusNotification) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *StatusNotification) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *StatusNotification) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetType

`func (o *StatusNotification) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StatusNotification) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StatusNotification) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *StatusNotification) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


