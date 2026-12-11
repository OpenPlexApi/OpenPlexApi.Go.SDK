# GeoIPResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**City** | Pointer to **string** |  | [optional] 
**Coordinates** | Pointer to **string** |  | [optional] 
**Country** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**Subdivisions** | Pointer to **string** |  | [optional] 
**TimeZone** | Pointer to **string** |  | [optional] 
**ContinentCode** | Pointer to **string** |  | [optional] 
**PostalCode** | Pointer to **string** |  | [optional] 
**EuropeanUnionMember** | Pointer to **bool** |  | [optional] 
**InPrivacyRestrictedCountry** | Pointer to **bool** |  | [optional] 
**InPrivacyRestrictedRegion** | Pointer to **bool** |  | [optional] 

## Methods

### NewGeoIPResponse

`func NewGeoIPResponse() *GeoIPResponse`

NewGeoIPResponse instantiates a new GeoIPResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGeoIPResponseWithDefaults

`func NewGeoIPResponseWithDefaults() *GeoIPResponse`

NewGeoIPResponseWithDefaults instantiates a new GeoIPResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCity

`func (o *GeoIPResponse) GetCity() string`

GetCity returns the City field if non-nil, zero value otherwise.

### GetCityOk

`func (o *GeoIPResponse) GetCityOk() (*string, bool)`

GetCityOk returns a tuple with the City field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCity

`func (o *GeoIPResponse) SetCity(v string)`

SetCity sets City field to given value.

### HasCity

`func (o *GeoIPResponse) HasCity() bool`

HasCity returns a boolean if a field has been set.

### GetCoordinates

`func (o *GeoIPResponse) GetCoordinates() string`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *GeoIPResponse) GetCoordinatesOk() (*string, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *GeoIPResponse) SetCoordinates(v string)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *GeoIPResponse) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.

### GetCountry

`func (o *GeoIPResponse) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *GeoIPResponse) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *GeoIPResponse) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *GeoIPResponse) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetCode

`func (o *GeoIPResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GeoIPResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GeoIPResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GeoIPResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetSubdivisions

`func (o *GeoIPResponse) GetSubdivisions() string`

GetSubdivisions returns the Subdivisions field if non-nil, zero value otherwise.

### GetSubdivisionsOk

`func (o *GeoIPResponse) GetSubdivisionsOk() (*string, bool)`

GetSubdivisionsOk returns a tuple with the Subdivisions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubdivisions

`func (o *GeoIPResponse) SetSubdivisions(v string)`

SetSubdivisions sets Subdivisions field to given value.

### HasSubdivisions

`func (o *GeoIPResponse) HasSubdivisions() bool`

HasSubdivisions returns a boolean if a field has been set.

### GetTimeZone

`func (o *GeoIPResponse) GetTimeZone() string`

GetTimeZone returns the TimeZone field if non-nil, zero value otherwise.

### GetTimeZoneOk

`func (o *GeoIPResponse) GetTimeZoneOk() (*string, bool)`

GetTimeZoneOk returns a tuple with the TimeZone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeZone

`func (o *GeoIPResponse) SetTimeZone(v string)`

SetTimeZone sets TimeZone field to given value.

### HasTimeZone

`func (o *GeoIPResponse) HasTimeZone() bool`

HasTimeZone returns a boolean if a field has been set.

### GetContinentCode

`func (o *GeoIPResponse) GetContinentCode() string`

GetContinentCode returns the ContinentCode field if non-nil, zero value otherwise.

### GetContinentCodeOk

`func (o *GeoIPResponse) GetContinentCodeOk() (*string, bool)`

GetContinentCodeOk returns a tuple with the ContinentCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContinentCode

`func (o *GeoIPResponse) SetContinentCode(v string)`

SetContinentCode sets ContinentCode field to given value.

### HasContinentCode

`func (o *GeoIPResponse) HasContinentCode() bool`

HasContinentCode returns a boolean if a field has been set.

### GetPostalCode

`func (o *GeoIPResponse) GetPostalCode() string`

GetPostalCode returns the PostalCode field if non-nil, zero value otherwise.

### GetPostalCodeOk

`func (o *GeoIPResponse) GetPostalCodeOk() (*string, bool)`

GetPostalCodeOk returns a tuple with the PostalCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPostalCode

`func (o *GeoIPResponse) SetPostalCode(v string)`

SetPostalCode sets PostalCode field to given value.

### HasPostalCode

`func (o *GeoIPResponse) HasPostalCode() bool`

HasPostalCode returns a boolean if a field has been set.

### GetEuropeanUnionMember

`func (o *GeoIPResponse) GetEuropeanUnionMember() bool`

GetEuropeanUnionMember returns the EuropeanUnionMember field if non-nil, zero value otherwise.

### GetEuropeanUnionMemberOk

`func (o *GeoIPResponse) GetEuropeanUnionMemberOk() (*bool, bool)`

GetEuropeanUnionMemberOk returns a tuple with the EuropeanUnionMember field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEuropeanUnionMember

`func (o *GeoIPResponse) SetEuropeanUnionMember(v bool)`

SetEuropeanUnionMember sets EuropeanUnionMember field to given value.

### HasEuropeanUnionMember

`func (o *GeoIPResponse) HasEuropeanUnionMember() bool`

HasEuropeanUnionMember returns a boolean if a field has been set.

### GetInPrivacyRestrictedCountry

`func (o *GeoIPResponse) GetInPrivacyRestrictedCountry() bool`

GetInPrivacyRestrictedCountry returns the InPrivacyRestrictedCountry field if non-nil, zero value otherwise.

### GetInPrivacyRestrictedCountryOk

`func (o *GeoIPResponse) GetInPrivacyRestrictedCountryOk() (*bool, bool)`

GetInPrivacyRestrictedCountryOk returns a tuple with the InPrivacyRestrictedCountry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInPrivacyRestrictedCountry

`func (o *GeoIPResponse) SetInPrivacyRestrictedCountry(v bool)`

SetInPrivacyRestrictedCountry sets InPrivacyRestrictedCountry field to given value.

### HasInPrivacyRestrictedCountry

`func (o *GeoIPResponse) HasInPrivacyRestrictedCountry() bool`

HasInPrivacyRestrictedCountry returns a boolean if a field has been set.

### GetInPrivacyRestrictedRegion

`func (o *GeoIPResponse) GetInPrivacyRestrictedRegion() bool`

GetInPrivacyRestrictedRegion returns the InPrivacyRestrictedRegion field if non-nil, zero value otherwise.

### GetInPrivacyRestrictedRegionOk

`func (o *GeoIPResponse) GetInPrivacyRestrictedRegionOk() (*bool, bool)`

GetInPrivacyRestrictedRegionOk returns a tuple with the InPrivacyRestrictedRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInPrivacyRestrictedRegion

`func (o *GeoIPResponse) SetInPrivacyRestrictedRegion(v bool)`

SetInPrivacyRestrictedRegion sets InPrivacyRestrictedRegion field to given value.

### HasInPrivacyRestrictedRegion

`func (o *GeoIPResponse) HasInPrivacyRestrictedRegion() bool`

HasInPrivacyRestrictedRegion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


