# MediaGrabOperation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentSize** | Pointer to **int32** |  | [optional] 
**GrabberIdentifier** | Pointer to **string** |  | [optional] 
**GrabberProtocol** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** |  | [optional] 
**MediaIndex** | Pointer to **int32** |  | [optional] 
**MediaSubscriptionID** | Pointer to **int32** |  | [optional] 
**Metadata** | Pointer to [**Metadata**](Metadata.md) |  | [optional] 
**Percent** | Pointer to **float32** |  | [optional] 
**Provider** | Pointer to **string** |  | [optional] 
**Status** | Pointer to [**MediaGrabOperationStatus**](MediaGrabOperationStatus.md) |  | [optional] 

## Methods

### NewMediaGrabOperation

`func NewMediaGrabOperation() *MediaGrabOperation`

NewMediaGrabOperation instantiates a new MediaGrabOperation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMediaGrabOperationWithDefaults

`func NewMediaGrabOperationWithDefaults() *MediaGrabOperation`

NewMediaGrabOperationWithDefaults instantiates a new MediaGrabOperation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentSize

`func (o *MediaGrabOperation) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *MediaGrabOperation) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *MediaGrabOperation) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *MediaGrabOperation) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetGrabberIdentifier

`func (o *MediaGrabOperation) GetGrabberIdentifier() string`

GetGrabberIdentifier returns the GrabberIdentifier field if non-nil, zero value otherwise.

### GetGrabberIdentifierOk

`func (o *MediaGrabOperation) GetGrabberIdentifierOk() (*string, bool)`

GetGrabberIdentifierOk returns a tuple with the GrabberIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrabberIdentifier

`func (o *MediaGrabOperation) SetGrabberIdentifier(v string)`

SetGrabberIdentifier sets GrabberIdentifier field to given value.

### HasGrabberIdentifier

`func (o *MediaGrabOperation) HasGrabberIdentifier() bool`

HasGrabberIdentifier returns a boolean if a field has been set.

### GetGrabberProtocol

`func (o *MediaGrabOperation) GetGrabberProtocol() string`

GetGrabberProtocol returns the GrabberProtocol field if non-nil, zero value otherwise.

### GetGrabberProtocolOk

`func (o *MediaGrabOperation) GetGrabberProtocolOk() (*string, bool)`

GetGrabberProtocolOk returns a tuple with the GrabberProtocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrabberProtocol

`func (o *MediaGrabOperation) SetGrabberProtocol(v string)`

SetGrabberProtocol sets GrabberProtocol field to given value.

### HasGrabberProtocol

`func (o *MediaGrabOperation) HasGrabberProtocol() bool`

HasGrabberProtocol returns a boolean if a field has been set.

### GetId

`func (o *MediaGrabOperation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MediaGrabOperation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MediaGrabOperation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MediaGrabOperation) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKey

`func (o *MediaGrabOperation) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *MediaGrabOperation) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *MediaGrabOperation) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *MediaGrabOperation) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetMediaIndex

`func (o *MediaGrabOperation) GetMediaIndex() int32`

GetMediaIndex returns the MediaIndex field if non-nil, zero value otherwise.

### GetMediaIndexOk

`func (o *MediaGrabOperation) GetMediaIndexOk() (*int32, bool)`

GetMediaIndexOk returns a tuple with the MediaIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaIndex

`func (o *MediaGrabOperation) SetMediaIndex(v int32)`

SetMediaIndex sets MediaIndex field to given value.

### HasMediaIndex

`func (o *MediaGrabOperation) HasMediaIndex() bool`

HasMediaIndex returns a boolean if a field has been set.

### GetMediaSubscriptionID

`func (o *MediaGrabOperation) GetMediaSubscriptionID() int32`

GetMediaSubscriptionID returns the MediaSubscriptionID field if non-nil, zero value otherwise.

### GetMediaSubscriptionIDOk

`func (o *MediaGrabOperation) GetMediaSubscriptionIDOk() (*int32, bool)`

GetMediaSubscriptionIDOk returns a tuple with the MediaSubscriptionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaSubscriptionID

`func (o *MediaGrabOperation) SetMediaSubscriptionID(v int32)`

SetMediaSubscriptionID sets MediaSubscriptionID field to given value.

### HasMediaSubscriptionID

`func (o *MediaGrabOperation) HasMediaSubscriptionID() bool`

HasMediaSubscriptionID returns a boolean if a field has been set.

### GetMetadata

`func (o *MediaGrabOperation) GetMetadata() Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MediaGrabOperation) GetMetadataOk() (*Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MediaGrabOperation) SetMetadata(v Metadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MediaGrabOperation) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetPercent

`func (o *MediaGrabOperation) GetPercent() float32`

GetPercent returns the Percent field if non-nil, zero value otherwise.

### GetPercentOk

`func (o *MediaGrabOperation) GetPercentOk() (*float32, bool)`

GetPercentOk returns a tuple with the Percent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercent

`func (o *MediaGrabOperation) SetPercent(v float32)`

SetPercent sets Percent field to given value.

### HasPercent

`func (o *MediaGrabOperation) HasPercent() bool`

HasPercent returns a boolean if a field has been set.

### GetProvider

`func (o *MediaGrabOperation) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *MediaGrabOperation) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *MediaGrabOperation) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *MediaGrabOperation) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetStatus

`func (o *MediaGrabOperation) GetStatus() MediaGrabOperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MediaGrabOperation) GetStatusOk() (*MediaGrabOperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MediaGrabOperation) SetStatus(v MediaGrabOperationStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *MediaGrabOperation) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


