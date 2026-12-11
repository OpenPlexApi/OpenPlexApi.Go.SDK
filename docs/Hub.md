# Hub

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | A title for this grouping of content | [optional] 
**Type** | Pointer to **string** | The type of the items contained in this hub, or possibly &#x60;mixed&#x60; if there are multiple types | [optional] 
**Context** | Pointer to **string** |  | [optional] 
**HubIdentifier** | Pointer to **string** | A unique identifier for the hub | [optional] 
**HubKey** | Pointer to **string** | A key at which the exact content currently displayed can be fetched again. This is particularly important when a hub is marked as random and requesting the &#x60;key&#x60; may get different results. It&#39;s otherwise optional. | [optional] 
**Key** | Pointer to **string** | The key at which all of the content for this hub can be retrieved | [optional] 
**Metadata** | Pointer to [**[]Metadata**](Metadata.md) |  | [optional] 
**More** | Pointer to **bool** | \&quot;A boolean indicating that the hub contains more than what&#39;s included in the current response.\&quot; | [optional] 
**Promoted** | Pointer to **bool** | Indicating if the hub should be promoted to the user&#39;s homescreen | [optional] 
**Random** | Pointer to **bool** | Indicating that the contents of the hub may change on each request | [optional] 
**Reason** | Pointer to **string** | Reason for hub inclusion (e.g. \&quot;because you watched\&quot;). | [optional] 
**ReasonID** | Pointer to **int32** | ID of the item that triggered the reason. | [optional] 
**ReasonTitle** | Pointer to **string** | Human-readable reason title. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**Style** | Pointer to **string** | A suggestion on how this hub&#39;s contents might be displayed by a client. Some examples include &#x60;hero&#x60;, &#x60;list&#x60;, &#x60;spotlight&#x60;, and &#x60;upsell&#x60; | [optional] 
**Subtype** | Pointer to **string** | The subtype of the items contained in this hub, or possibly &#x60;mixed&#x60; if there are multiple types | [optional] 
**TotalSize** | Pointer to **int32** |  | [optional] 

## Methods

### NewHub

`func NewHub() *Hub`

NewHub instantiates a new Hub object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHubWithDefaults

`func NewHubWithDefaults() *Hub`

NewHubWithDefaults instantiates a new Hub object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Hub) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Hub) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Hub) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Hub) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Hub) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Hub) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Hub) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Hub) HasType() bool`

HasType returns a boolean if a field has been set.

### GetContext

`func (o *Hub) GetContext() string`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *Hub) GetContextOk() (*string, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *Hub) SetContext(v string)`

SetContext sets Context field to given value.

### HasContext

`func (o *Hub) HasContext() bool`

HasContext returns a boolean if a field has been set.

### GetHubIdentifier

`func (o *Hub) GetHubIdentifier() string`

GetHubIdentifier returns the HubIdentifier field if non-nil, zero value otherwise.

### GetHubIdentifierOk

`func (o *Hub) GetHubIdentifierOk() (*string, bool)`

GetHubIdentifierOk returns a tuple with the HubIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubIdentifier

`func (o *Hub) SetHubIdentifier(v string)`

SetHubIdentifier sets HubIdentifier field to given value.

### HasHubIdentifier

`func (o *Hub) HasHubIdentifier() bool`

HasHubIdentifier returns a boolean if a field has been set.

### GetHubKey

`func (o *Hub) GetHubKey() string`

GetHubKey returns the HubKey field if non-nil, zero value otherwise.

### GetHubKeyOk

`func (o *Hub) GetHubKeyOk() (*string, bool)`

GetHubKeyOk returns a tuple with the HubKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubKey

`func (o *Hub) SetHubKey(v string)`

SetHubKey sets HubKey field to given value.

### HasHubKey

`func (o *Hub) HasHubKey() bool`

HasHubKey returns a boolean if a field has been set.

### GetKey

`func (o *Hub) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Hub) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Hub) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Hub) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetMetadata

`func (o *Hub) GetMetadata() []Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *Hub) GetMetadataOk() (*[]Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *Hub) SetMetadata(v []Metadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *Hub) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetMore

`func (o *Hub) GetMore() bool`

GetMore returns the More field if non-nil, zero value otherwise.

### GetMoreOk

`func (o *Hub) GetMoreOk() (*bool, bool)`

GetMoreOk returns a tuple with the More field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMore

`func (o *Hub) SetMore(v bool)`

SetMore sets More field to given value.

### HasMore

`func (o *Hub) HasMore() bool`

HasMore returns a boolean if a field has been set.

### GetPromoted

`func (o *Hub) GetPromoted() bool`

GetPromoted returns the Promoted field if non-nil, zero value otherwise.

### GetPromotedOk

`func (o *Hub) GetPromotedOk() (*bool, bool)`

GetPromotedOk returns a tuple with the Promoted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPromoted

`func (o *Hub) SetPromoted(v bool)`

SetPromoted sets Promoted field to given value.

### HasPromoted

`func (o *Hub) HasPromoted() bool`

HasPromoted returns a boolean if a field has been set.

### GetRandom

`func (o *Hub) GetRandom() bool`

GetRandom returns the Random field if non-nil, zero value otherwise.

### GetRandomOk

`func (o *Hub) GetRandomOk() (*bool, bool)`

GetRandomOk returns a tuple with the Random field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandom

`func (o *Hub) SetRandom(v bool)`

SetRandom sets Random field to given value.

### HasRandom

`func (o *Hub) HasRandom() bool`

HasRandom returns a boolean if a field has been set.

### GetReason

`func (o *Hub) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *Hub) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *Hub) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *Hub) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetReasonID

`func (o *Hub) GetReasonID() int32`

GetReasonID returns the ReasonID field if non-nil, zero value otherwise.

### GetReasonIDOk

`func (o *Hub) GetReasonIDOk() (*int32, bool)`

GetReasonIDOk returns a tuple with the ReasonID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonID

`func (o *Hub) SetReasonID(v int32)`

SetReasonID sets ReasonID field to given value.

### HasReasonID

`func (o *Hub) HasReasonID() bool`

HasReasonID returns a boolean if a field has been set.

### GetReasonTitle

`func (o *Hub) GetReasonTitle() string`

GetReasonTitle returns the ReasonTitle field if non-nil, zero value otherwise.

### GetReasonTitleOk

`func (o *Hub) GetReasonTitleOk() (*string, bool)`

GetReasonTitleOk returns a tuple with the ReasonTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonTitle

`func (o *Hub) SetReasonTitle(v string)`

SetReasonTitle sets ReasonTitle field to given value.

### HasReasonTitle

`func (o *Hub) HasReasonTitle() bool`

HasReasonTitle returns a boolean if a field has been set.

### GetSize

`func (o *Hub) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *Hub) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *Hub) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *Hub) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetStyle

`func (o *Hub) GetStyle() string`

GetStyle returns the Style field if non-nil, zero value otherwise.

### GetStyleOk

`func (o *Hub) GetStyleOk() (*string, bool)`

GetStyleOk returns a tuple with the Style field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStyle

`func (o *Hub) SetStyle(v string)`

SetStyle sets Style field to given value.

### HasStyle

`func (o *Hub) HasStyle() bool`

HasStyle returns a boolean if a field has been set.

### GetSubtype

`func (o *Hub) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *Hub) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *Hub) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *Hub) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetTotalSize

`func (o *Hub) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *Hub) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *Hub) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *Hub) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


