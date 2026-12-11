# ManagedHub

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of this hub | [optional] 
**HomeVisibility** | Pointer to [**ManagedHubHomeVisibility**](ManagedHubHomeVisibility.md) | Whether this hub is visible on the home screen   - all: Visible to all users   - none: Visible to no users   - admin: Visible to only admin users   - shared: Visible to shared users | [optional] 
**Identifier** | Pointer to **string** | The identifier for this hub | [optional] 
**PromotedToOwnHome** | Pointer to **bool** | Whether this hub is visible to admin user home | [optional] 
**PromotedToRecommended** | Pointer to **bool** | Whether this hub is promoted to all for recommendations | [optional] 
**PromotedToSharedHome** | Pointer to **bool** | Whether this hub is visible to shared user&#39;s home | [optional] 
**RecommendationsVisibility** | Pointer to [**ManagedHubRecommendationsVisibility**](ManagedHubRecommendationsVisibility.md) | The visibility of this hub in recommendations:   - all: Visible to all users   - none: Visible to no users   - admin: Visible to only admin users   - shared: Visible to shared users | [optional] 

## Methods

### NewManagedHub

`func NewManagedHub() *ManagedHub`

NewManagedHub instantiates a new ManagedHub object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewManagedHubWithDefaults

`func NewManagedHubWithDefaults() *ManagedHub`

NewManagedHubWithDefaults instantiates a new ManagedHub object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ManagedHub) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ManagedHub) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ManagedHub) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ManagedHub) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetHomeVisibility

`func (o *ManagedHub) GetHomeVisibility() ManagedHubHomeVisibility`

GetHomeVisibility returns the HomeVisibility field if non-nil, zero value otherwise.

### GetHomeVisibilityOk

`func (o *ManagedHub) GetHomeVisibilityOk() (*ManagedHubHomeVisibility, bool)`

GetHomeVisibilityOk returns a tuple with the HomeVisibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHomeVisibility

`func (o *ManagedHub) SetHomeVisibility(v ManagedHubHomeVisibility)`

SetHomeVisibility sets HomeVisibility field to given value.

### HasHomeVisibility

`func (o *ManagedHub) HasHomeVisibility() bool`

HasHomeVisibility returns a boolean if a field has been set.

### GetIdentifier

`func (o *ManagedHub) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *ManagedHub) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *ManagedHub) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *ManagedHub) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetPromotedToOwnHome

`func (o *ManagedHub) GetPromotedToOwnHome() bool`

GetPromotedToOwnHome returns the PromotedToOwnHome field if non-nil, zero value otherwise.

### GetPromotedToOwnHomeOk

`func (o *ManagedHub) GetPromotedToOwnHomeOk() (*bool, bool)`

GetPromotedToOwnHomeOk returns a tuple with the PromotedToOwnHome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPromotedToOwnHome

`func (o *ManagedHub) SetPromotedToOwnHome(v bool)`

SetPromotedToOwnHome sets PromotedToOwnHome field to given value.

### HasPromotedToOwnHome

`func (o *ManagedHub) HasPromotedToOwnHome() bool`

HasPromotedToOwnHome returns a boolean if a field has been set.

### GetPromotedToRecommended

`func (o *ManagedHub) GetPromotedToRecommended() bool`

GetPromotedToRecommended returns the PromotedToRecommended field if non-nil, zero value otherwise.

### GetPromotedToRecommendedOk

`func (o *ManagedHub) GetPromotedToRecommendedOk() (*bool, bool)`

GetPromotedToRecommendedOk returns a tuple with the PromotedToRecommended field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPromotedToRecommended

`func (o *ManagedHub) SetPromotedToRecommended(v bool)`

SetPromotedToRecommended sets PromotedToRecommended field to given value.

### HasPromotedToRecommended

`func (o *ManagedHub) HasPromotedToRecommended() bool`

HasPromotedToRecommended returns a boolean if a field has been set.

### GetPromotedToSharedHome

`func (o *ManagedHub) GetPromotedToSharedHome() bool`

GetPromotedToSharedHome returns the PromotedToSharedHome field if non-nil, zero value otherwise.

### GetPromotedToSharedHomeOk

`func (o *ManagedHub) GetPromotedToSharedHomeOk() (*bool, bool)`

GetPromotedToSharedHomeOk returns a tuple with the PromotedToSharedHome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPromotedToSharedHome

`func (o *ManagedHub) SetPromotedToSharedHome(v bool)`

SetPromotedToSharedHome sets PromotedToSharedHome field to given value.

### HasPromotedToSharedHome

`func (o *ManagedHub) HasPromotedToSharedHome() bool`

HasPromotedToSharedHome returns a boolean if a field has been set.

### GetRecommendationsVisibility

`func (o *ManagedHub) GetRecommendationsVisibility() ManagedHubRecommendationsVisibility`

GetRecommendationsVisibility returns the RecommendationsVisibility field if non-nil, zero value otherwise.

### GetRecommendationsVisibilityOk

`func (o *ManagedHub) GetRecommendationsVisibilityOk() (*ManagedHubRecommendationsVisibility, bool)`

GetRecommendationsVisibilityOk returns a tuple with the RecommendationsVisibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecommendationsVisibility

`func (o *ManagedHub) SetRecommendationsVisibility(v ManagedHubRecommendationsVisibility)`

SetRecommendationsVisibility sets RecommendationsVisibility field to given value.

### HasRecommendationsVisibility

`func (o *ManagedHub) HasRecommendationsVisibility() bool`

HasRecommendationsVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


