# SettingError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Setting named by the batch; absent for a batch-wide invalidBody error. | [optional] 
**Reason** | [**SettingErrorReason**](SettingErrorReason.md) |  | 

## Methods

### NewSettingError

`func NewSettingError(reason SettingErrorReason, ) *SettingError`

NewSettingError instantiates a new SettingError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSettingErrorWithDefaults

`func NewSettingErrorWithDefaults() *SettingError`

NewSettingErrorWithDefaults instantiates a new SettingError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SettingError) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SettingError) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SettingError) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SettingError) HasId() bool`

HasId returns a boolean if a field has been set.

### GetReason

`func (o *SettingError) GetReason() SettingErrorReason`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *SettingError) GetReasonOk() (*SettingErrorReason, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *SettingError) SetReason(v SettingErrorReason)`

SetReason sets Reason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


