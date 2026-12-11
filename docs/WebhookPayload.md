# WebhookPayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Account** | Pointer to [**WebhookAccount**](WebhookAccount.md) |  | [optional] 
**Event** | Pointer to [**WebhookEvent**](WebhookEvent.md) | Event type that triggered the webhook. | [optional] 
**Metadata** | Pointer to **map[string]interface{}** | The media item associated with the event. Shape varies by event type. | [optional] 
**Owner** | Pointer to **bool** |  | [optional] 
**Player** | Pointer to [**WebhookPlayer**](WebhookPlayer.md) |  | [optional] 
**Server** | Pointer to [**WebhookServer**](WebhookServer.md) |  | [optional] 
**User** | Pointer to **bool** |  | [optional] 

## Methods

### NewWebhookPayload

`func NewWebhookPayload() *WebhookPayload`

NewWebhookPayload instantiates a new WebhookPayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookPayloadWithDefaults

`func NewWebhookPayloadWithDefaults() *WebhookPayload`

NewWebhookPayloadWithDefaults instantiates a new WebhookPayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccount

`func (o *WebhookPayload) GetAccount() WebhookAccount`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *WebhookPayload) GetAccountOk() (*WebhookAccount, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *WebhookPayload) SetAccount(v WebhookAccount)`

SetAccount sets Account field to given value.

### HasAccount

`func (o *WebhookPayload) HasAccount() bool`

HasAccount returns a boolean if a field has been set.

### GetEvent

`func (o *WebhookPayload) GetEvent() WebhookEvent`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *WebhookPayload) GetEventOk() (*WebhookEvent, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *WebhookPayload) SetEvent(v WebhookEvent)`

SetEvent sets Event field to given value.

### HasEvent

`func (o *WebhookPayload) HasEvent() bool`

HasEvent returns a boolean if a field has been set.

### GetMetadata

`func (o *WebhookPayload) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *WebhookPayload) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *WebhookPayload) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *WebhookPayload) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetOwner

`func (o *WebhookPayload) GetOwner() bool`

GetOwner returns the Owner field if non-nil, zero value otherwise.

### GetOwnerOk

`func (o *WebhookPayload) GetOwnerOk() (*bool, bool)`

GetOwnerOk returns a tuple with the Owner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwner

`func (o *WebhookPayload) SetOwner(v bool)`

SetOwner sets Owner field to given value.

### HasOwner

`func (o *WebhookPayload) HasOwner() bool`

HasOwner returns a boolean if a field has been set.

### GetPlayer

`func (o *WebhookPayload) GetPlayer() WebhookPlayer`

GetPlayer returns the Player field if non-nil, zero value otherwise.

### GetPlayerOk

`func (o *WebhookPayload) GetPlayerOk() (*WebhookPlayer, bool)`

GetPlayerOk returns a tuple with the Player field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayer

`func (o *WebhookPayload) SetPlayer(v WebhookPlayer)`

SetPlayer sets Player field to given value.

### HasPlayer

`func (o *WebhookPayload) HasPlayer() bool`

HasPlayer returns a boolean if a field has been set.

### GetServer

`func (o *WebhookPayload) GetServer() WebhookServer`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *WebhookPayload) GetServerOk() (*WebhookServer, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *WebhookPayload) SetServer(v WebhookServer)`

SetServer sets Server field to given value.

### HasServer

`func (o *WebhookPayload) HasServer() bool`

HasServer returns a boolean if a field has been set.

### GetUser

`func (o *WebhookPayload) GetUser() bool`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *WebhookPayload) GetUserOk() (*bool, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *WebhookPayload) SetUser(v bool)`

SetUser sets User field to given value.

### HasUser

`func (o *WebhookPayload) HasUser() bool`

HasUser returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


