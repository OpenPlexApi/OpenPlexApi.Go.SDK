# BandwidthStatisticsResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**StatisticsBandwidth** | Pointer to [**[]BandwidthSample**](BandwidthSample.md) |  | [optional] 

## Methods

### NewBandwidthStatisticsResponseMediaContainer

`func NewBandwidthStatisticsResponseMediaContainer() *BandwidthStatisticsResponseMediaContainer`

NewBandwidthStatisticsResponseMediaContainer instantiates a new BandwidthStatisticsResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBandwidthStatisticsResponseMediaContainerWithDefaults

`func NewBandwidthStatisticsResponseMediaContainerWithDefaults() *BandwidthStatisticsResponseMediaContainer`

NewBandwidthStatisticsResponseMediaContainerWithDefaults instantiates a new BandwidthStatisticsResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *BandwidthStatisticsResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *BandwidthStatisticsResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *BandwidthStatisticsResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *BandwidthStatisticsResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *BandwidthStatisticsResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *BandwidthStatisticsResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *BandwidthStatisticsResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *BandwidthStatisticsResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *BandwidthStatisticsResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *BandwidthStatisticsResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *BandwidthStatisticsResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *BandwidthStatisticsResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *BandwidthStatisticsResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *BandwidthStatisticsResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *BandwidthStatisticsResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *BandwidthStatisticsResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetStatisticsBandwidth

`func (o *BandwidthStatisticsResponseMediaContainer) GetStatisticsBandwidth() []BandwidthSample`

GetStatisticsBandwidth returns the StatisticsBandwidth field if non-nil, zero value otherwise.

### GetStatisticsBandwidthOk

`func (o *BandwidthStatisticsResponseMediaContainer) GetStatisticsBandwidthOk() (*[]BandwidthSample, bool)`

GetStatisticsBandwidthOk returns a tuple with the StatisticsBandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatisticsBandwidth

`func (o *BandwidthStatisticsResponseMediaContainer) SetStatisticsBandwidth(v []BandwidthSample)`

SetStatisticsBandwidth sets StatisticsBandwidth field to given value.

### HasStatisticsBandwidth

`func (o *BandwidthStatisticsResponseMediaContainer) HasStatisticsBandwidth() bool`

HasStatisticsBandwidth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


