# ProvidersResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**AllowCameraUpload** | Pointer to **bool** |  | [optional] 
**AllowChannelAccess** | Pointer to **bool** |  | [optional] 
**AllowMediaDeletion** | Pointer to **bool** |  | [optional] 
**AllowSharing** | Pointer to **bool** |  | [optional] 
**AllowSync** | Pointer to **bool** |  | [optional] 
**AllowTuners** | Pointer to **bool** |  | [optional] 
**BackgroundProcessing** | Pointer to **bool** |  | [optional] 
**Certificate** | Pointer to **bool** |  | [optional] 
**CompanionProxy** | Pointer to **bool** |  | [optional] 
**CountryCode** | Pointer to **string** |  | [optional] 
**Diagnostics** | Pointer to **string** | Comma-separated diagnostic modules, as documented by PMS API 1.2.5. | [optional] 
**EventStream** | Pointer to **bool** |  | [optional] 
**FriendlyName** | Pointer to **string** |  | [optional] 
**HubSearch** | Pointer to **bool** |  | [optional] 
**ItemClusters** | Pointer to **bool** |  | [optional] 
**Livetv** | Pointer to **int32** |  | [optional] 
**MachineIdentifier** | Pointer to **interface{}** |  | [optional] 
**MediaProviders** | Pointer to **bool** |  | [optional] 
**Multiuser** | Pointer to **bool** |  | [optional] 
**MusicAnalysis** | Pointer to **int32** |  | [optional] 
**MyPlex** | Pointer to **bool** |  | [optional] 
**MyPlexMappingState** | Pointer to **interface{}** |  | [optional] 
**MyPlexSigninState** | Pointer to **interface{}** |  | [optional] 
**MyPlexSubscription** | Pointer to **bool** |  | [optional] 
**MyPlexUsername** | Pointer to **string** |  | [optional] 
**OfflineTranscode** | Pointer to **int32** | Whether offline transcoding is enabled. | [optional] 
**OwnerFeatures** | Pointer to **string** | Comma-separated features enabled for the server owner, as documented by PMS API 1.2.5. | [optional] 
**Platform** | Pointer to **string** |  | [optional] 
**PlatformVersion** | Pointer to **string** |  | [optional] 
**PluginHost** | Pointer to **bool** |  | [optional] 
**PushNotifications** | Pointer to **bool** |  | [optional] 
**ReadOnlyLibraries** | Pointer to **bool** |  | [optional] 
**StreamDisplayTitleIncludesFormat** | Pointer to **bool** | Whether stream displayTitle includes its format. Varies with X-Plex-Product and is omitted rather than false when inapplicable (PMS API 1.2.4, PM-5906). | [optional] 
**StreamingBrainABRVersion** | Pointer to **int32** |  | [optional] 
**StreamingBrainVersion** | Pointer to **int32** |  | [optional] 
**Sync** | Pointer to **bool** |  | [optional] 
**TranscoderActiveVideoSessions** | Pointer to **int32** |  | [optional] 
**TranscoderAudio** | Pointer to **bool** |  | [optional] 
**TranscoderLyrics** | Pointer to **bool** |  | [optional] 
**TranscoderPhoto** | Pointer to **bool** |  | [optional] 
**TranscoderSubtitles** | Pointer to **bool** |  | [optional] 
**TranscoderVideo** | Pointer to **bool** |  | [optional] 
**TranscoderVideoBitrates** | Pointer to **string** | Comma-separated suggested transcoder bitrates in the official PMS API 1.2.5 JSON example. | [optional] 
**TranscoderVideoQualities** | Pointer to **string** | Comma-separated transcoder video quality choices, as documented by PMS API 1.2.5. | [optional] 
**TranscoderVideoResolutions** | Pointer to **string** | Comma-separated suggested resolutions corresponding to bitrate choices in the official PMS API 1.2.5 JSON example. | [optional] 
**UpdatedAt** | Pointer to **int32** |  | [optional] 
**Updater** | Pointer to **bool** |  | [optional] 
**Version** | Pointer to **string** |  | [optional] 
**VoiceSearch** | Pointer to **bool** |  | [optional] 
**MediaProvider** | Pointer to [**[]Provider**](Provider.md) |  | [optional] 

## Methods

### NewProvidersResponseMediaContainer

`func NewProvidersResponseMediaContainer() *ProvidersResponseMediaContainer`

NewProvidersResponseMediaContainer instantiates a new ProvidersResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProvidersResponseMediaContainerWithDefaults

`func NewProvidersResponseMediaContainerWithDefaults() *ProvidersResponseMediaContainer`

NewProvidersResponseMediaContainerWithDefaults instantiates a new ProvidersResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *ProvidersResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *ProvidersResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *ProvidersResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *ProvidersResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *ProvidersResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *ProvidersResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *ProvidersResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *ProvidersResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *ProvidersResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *ProvidersResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *ProvidersResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *ProvidersResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *ProvidersResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *ProvidersResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *ProvidersResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *ProvidersResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowCameraUpload

`func (o *ProvidersResponseMediaContainer) GetAllowCameraUpload() bool`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *ProvidersResponseMediaContainer) GetAllowCameraUploadOk() (*bool, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *ProvidersResponseMediaContainer) SetAllowCameraUpload(v bool)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.

### HasAllowCameraUpload

`func (o *ProvidersResponseMediaContainer) HasAllowCameraUpload() bool`

HasAllowCameraUpload returns a boolean if a field has been set.

### GetAllowChannelAccess

`func (o *ProvidersResponseMediaContainer) GetAllowChannelAccess() bool`

GetAllowChannelAccess returns the AllowChannelAccess field if non-nil, zero value otherwise.

### GetAllowChannelAccessOk

`func (o *ProvidersResponseMediaContainer) GetAllowChannelAccessOk() (*bool, bool)`

GetAllowChannelAccessOk returns a tuple with the AllowChannelAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannelAccess

`func (o *ProvidersResponseMediaContainer) SetAllowChannelAccess(v bool)`

SetAllowChannelAccess sets AllowChannelAccess field to given value.

### HasAllowChannelAccess

`func (o *ProvidersResponseMediaContainer) HasAllowChannelAccess() bool`

HasAllowChannelAccess returns a boolean if a field has been set.

### GetAllowMediaDeletion

`func (o *ProvidersResponseMediaContainer) GetAllowMediaDeletion() bool`

GetAllowMediaDeletion returns the AllowMediaDeletion field if non-nil, zero value otherwise.

### GetAllowMediaDeletionOk

`func (o *ProvidersResponseMediaContainer) GetAllowMediaDeletionOk() (*bool, bool)`

GetAllowMediaDeletionOk returns a tuple with the AllowMediaDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMediaDeletion

`func (o *ProvidersResponseMediaContainer) SetAllowMediaDeletion(v bool)`

SetAllowMediaDeletion sets AllowMediaDeletion field to given value.

### HasAllowMediaDeletion

`func (o *ProvidersResponseMediaContainer) HasAllowMediaDeletion() bool`

HasAllowMediaDeletion returns a boolean if a field has been set.

### GetAllowSharing

`func (o *ProvidersResponseMediaContainer) GetAllowSharing() bool`

GetAllowSharing returns the AllowSharing field if non-nil, zero value otherwise.

### GetAllowSharingOk

`func (o *ProvidersResponseMediaContainer) GetAllowSharingOk() (*bool, bool)`

GetAllowSharingOk returns a tuple with the AllowSharing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSharing

`func (o *ProvidersResponseMediaContainer) SetAllowSharing(v bool)`

SetAllowSharing sets AllowSharing field to given value.

### HasAllowSharing

`func (o *ProvidersResponseMediaContainer) HasAllowSharing() bool`

HasAllowSharing returns a boolean if a field has been set.

### GetAllowSync

`func (o *ProvidersResponseMediaContainer) GetAllowSync() bool`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *ProvidersResponseMediaContainer) GetAllowSyncOk() (*bool, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *ProvidersResponseMediaContainer) SetAllowSync(v bool)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *ProvidersResponseMediaContainer) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetAllowTuners

`func (o *ProvidersResponseMediaContainer) GetAllowTuners() bool`

GetAllowTuners returns the AllowTuners field if non-nil, zero value otherwise.

### GetAllowTunersOk

`func (o *ProvidersResponseMediaContainer) GetAllowTunersOk() (*bool, bool)`

GetAllowTunersOk returns a tuple with the AllowTuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowTuners

`func (o *ProvidersResponseMediaContainer) SetAllowTuners(v bool)`

SetAllowTuners sets AllowTuners field to given value.

### HasAllowTuners

`func (o *ProvidersResponseMediaContainer) HasAllowTuners() bool`

HasAllowTuners returns a boolean if a field has been set.

### GetBackgroundProcessing

`func (o *ProvidersResponseMediaContainer) GetBackgroundProcessing() bool`

GetBackgroundProcessing returns the BackgroundProcessing field if non-nil, zero value otherwise.

### GetBackgroundProcessingOk

`func (o *ProvidersResponseMediaContainer) GetBackgroundProcessingOk() (*bool, bool)`

GetBackgroundProcessingOk returns a tuple with the BackgroundProcessing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundProcessing

`func (o *ProvidersResponseMediaContainer) SetBackgroundProcessing(v bool)`

SetBackgroundProcessing sets BackgroundProcessing field to given value.

### HasBackgroundProcessing

`func (o *ProvidersResponseMediaContainer) HasBackgroundProcessing() bool`

HasBackgroundProcessing returns a boolean if a field has been set.

### GetCertificate

`func (o *ProvidersResponseMediaContainer) GetCertificate() bool`

GetCertificate returns the Certificate field if non-nil, zero value otherwise.

### GetCertificateOk

`func (o *ProvidersResponseMediaContainer) GetCertificateOk() (*bool, bool)`

GetCertificateOk returns a tuple with the Certificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificate

`func (o *ProvidersResponseMediaContainer) SetCertificate(v bool)`

SetCertificate sets Certificate field to given value.

### HasCertificate

`func (o *ProvidersResponseMediaContainer) HasCertificate() bool`

HasCertificate returns a boolean if a field has been set.

### GetCompanionProxy

`func (o *ProvidersResponseMediaContainer) GetCompanionProxy() bool`

GetCompanionProxy returns the CompanionProxy field if non-nil, zero value otherwise.

### GetCompanionProxyOk

`func (o *ProvidersResponseMediaContainer) GetCompanionProxyOk() (*bool, bool)`

GetCompanionProxyOk returns a tuple with the CompanionProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanionProxy

`func (o *ProvidersResponseMediaContainer) SetCompanionProxy(v bool)`

SetCompanionProxy sets CompanionProxy field to given value.

### HasCompanionProxy

`func (o *ProvidersResponseMediaContainer) HasCompanionProxy() bool`

HasCompanionProxy returns a boolean if a field has been set.

### GetCountryCode

`func (o *ProvidersResponseMediaContainer) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *ProvidersResponseMediaContainer) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *ProvidersResponseMediaContainer) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *ProvidersResponseMediaContainer) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetDiagnostics

`func (o *ProvidersResponseMediaContainer) GetDiagnostics() string`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *ProvidersResponseMediaContainer) GetDiagnosticsOk() (*string, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *ProvidersResponseMediaContainer) SetDiagnostics(v string)`

SetDiagnostics sets Diagnostics field to given value.

### HasDiagnostics

`func (o *ProvidersResponseMediaContainer) HasDiagnostics() bool`

HasDiagnostics returns a boolean if a field has been set.

### GetEventStream

`func (o *ProvidersResponseMediaContainer) GetEventStream() bool`

GetEventStream returns the EventStream field if non-nil, zero value otherwise.

### GetEventStreamOk

`func (o *ProvidersResponseMediaContainer) GetEventStreamOk() (*bool, bool)`

GetEventStreamOk returns a tuple with the EventStream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventStream

`func (o *ProvidersResponseMediaContainer) SetEventStream(v bool)`

SetEventStream sets EventStream field to given value.

### HasEventStream

`func (o *ProvidersResponseMediaContainer) HasEventStream() bool`

HasEventStream returns a boolean if a field has been set.

### GetFriendlyName

`func (o *ProvidersResponseMediaContainer) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *ProvidersResponseMediaContainer) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *ProvidersResponseMediaContainer) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.

### HasFriendlyName

`func (o *ProvidersResponseMediaContainer) HasFriendlyName() bool`

HasFriendlyName returns a boolean if a field has been set.

### GetHubSearch

`func (o *ProvidersResponseMediaContainer) GetHubSearch() bool`

GetHubSearch returns the HubSearch field if non-nil, zero value otherwise.

### GetHubSearchOk

`func (o *ProvidersResponseMediaContainer) GetHubSearchOk() (*bool, bool)`

GetHubSearchOk returns a tuple with the HubSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubSearch

`func (o *ProvidersResponseMediaContainer) SetHubSearch(v bool)`

SetHubSearch sets HubSearch field to given value.

### HasHubSearch

`func (o *ProvidersResponseMediaContainer) HasHubSearch() bool`

HasHubSearch returns a boolean if a field has been set.

### GetItemClusters

`func (o *ProvidersResponseMediaContainer) GetItemClusters() bool`

GetItemClusters returns the ItemClusters field if non-nil, zero value otherwise.

### GetItemClustersOk

`func (o *ProvidersResponseMediaContainer) GetItemClustersOk() (*bool, bool)`

GetItemClustersOk returns a tuple with the ItemClusters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemClusters

`func (o *ProvidersResponseMediaContainer) SetItemClusters(v bool)`

SetItemClusters sets ItemClusters field to given value.

### HasItemClusters

`func (o *ProvidersResponseMediaContainer) HasItemClusters() bool`

HasItemClusters returns a boolean if a field has been set.

### GetLivetv

`func (o *ProvidersResponseMediaContainer) GetLivetv() int32`

GetLivetv returns the Livetv field if non-nil, zero value otherwise.

### GetLivetvOk

`func (o *ProvidersResponseMediaContainer) GetLivetvOk() (*int32, bool)`

GetLivetvOk returns a tuple with the Livetv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLivetv

`func (o *ProvidersResponseMediaContainer) SetLivetv(v int32)`

SetLivetv sets Livetv field to given value.

### HasLivetv

`func (o *ProvidersResponseMediaContainer) HasLivetv() bool`

HasLivetv returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *ProvidersResponseMediaContainer) GetMachineIdentifier() interface{}`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *ProvidersResponseMediaContainer) GetMachineIdentifierOk() (*interface{}, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *ProvidersResponseMediaContainer) SetMachineIdentifier(v interface{})`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *ProvidersResponseMediaContainer) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### SetMachineIdentifierNil

`func (o *ProvidersResponseMediaContainer) SetMachineIdentifierNil(b bool)`

 SetMachineIdentifierNil sets the value for MachineIdentifier to be an explicit nil

### UnsetMachineIdentifier
`func (o *ProvidersResponseMediaContainer) UnsetMachineIdentifier()`

UnsetMachineIdentifier ensures that no value is present for MachineIdentifier, not even an explicit nil
### GetMediaProviders

`func (o *ProvidersResponseMediaContainer) GetMediaProviders() bool`

GetMediaProviders returns the MediaProviders field if non-nil, zero value otherwise.

### GetMediaProvidersOk

`func (o *ProvidersResponseMediaContainer) GetMediaProvidersOk() (*bool, bool)`

GetMediaProvidersOk returns a tuple with the MediaProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaProviders

`func (o *ProvidersResponseMediaContainer) SetMediaProviders(v bool)`

SetMediaProviders sets MediaProviders field to given value.

### HasMediaProviders

`func (o *ProvidersResponseMediaContainer) HasMediaProviders() bool`

HasMediaProviders returns a boolean if a field has been set.

### GetMultiuser

`func (o *ProvidersResponseMediaContainer) GetMultiuser() bool`

GetMultiuser returns the Multiuser field if non-nil, zero value otherwise.

### GetMultiuserOk

`func (o *ProvidersResponseMediaContainer) GetMultiuserOk() (*bool, bool)`

GetMultiuserOk returns a tuple with the Multiuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiuser

`func (o *ProvidersResponseMediaContainer) SetMultiuser(v bool)`

SetMultiuser sets Multiuser field to given value.

### HasMultiuser

`func (o *ProvidersResponseMediaContainer) HasMultiuser() bool`

HasMultiuser returns a boolean if a field has been set.

### GetMusicAnalysis

`func (o *ProvidersResponseMediaContainer) GetMusicAnalysis() int32`

GetMusicAnalysis returns the MusicAnalysis field if non-nil, zero value otherwise.

### GetMusicAnalysisOk

`func (o *ProvidersResponseMediaContainer) GetMusicAnalysisOk() (*int32, bool)`

GetMusicAnalysisOk returns a tuple with the MusicAnalysis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysis

`func (o *ProvidersResponseMediaContainer) SetMusicAnalysis(v int32)`

SetMusicAnalysis sets MusicAnalysis field to given value.

### HasMusicAnalysis

`func (o *ProvidersResponseMediaContainer) HasMusicAnalysis() bool`

HasMusicAnalysis returns a boolean if a field has been set.

### GetMyPlex

`func (o *ProvidersResponseMediaContainer) GetMyPlex() bool`

GetMyPlex returns the MyPlex field if non-nil, zero value otherwise.

### GetMyPlexOk

`func (o *ProvidersResponseMediaContainer) GetMyPlexOk() (*bool, bool)`

GetMyPlexOk returns a tuple with the MyPlex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlex

`func (o *ProvidersResponseMediaContainer) SetMyPlex(v bool)`

SetMyPlex sets MyPlex field to given value.

### HasMyPlex

`func (o *ProvidersResponseMediaContainer) HasMyPlex() bool`

HasMyPlex returns a boolean if a field has been set.

### GetMyPlexMappingState

`func (o *ProvidersResponseMediaContainer) GetMyPlexMappingState() interface{}`

GetMyPlexMappingState returns the MyPlexMappingState field if non-nil, zero value otherwise.

### GetMyPlexMappingStateOk

`func (o *ProvidersResponseMediaContainer) GetMyPlexMappingStateOk() (*interface{}, bool)`

GetMyPlexMappingStateOk returns a tuple with the MyPlexMappingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexMappingState

`func (o *ProvidersResponseMediaContainer) SetMyPlexMappingState(v interface{})`

SetMyPlexMappingState sets MyPlexMappingState field to given value.

### HasMyPlexMappingState

`func (o *ProvidersResponseMediaContainer) HasMyPlexMappingState() bool`

HasMyPlexMappingState returns a boolean if a field has been set.

### SetMyPlexMappingStateNil

`func (o *ProvidersResponseMediaContainer) SetMyPlexMappingStateNil(b bool)`

 SetMyPlexMappingStateNil sets the value for MyPlexMappingState to be an explicit nil

### UnsetMyPlexMappingState
`func (o *ProvidersResponseMediaContainer) UnsetMyPlexMappingState()`

UnsetMyPlexMappingState ensures that no value is present for MyPlexMappingState, not even an explicit nil
### GetMyPlexSigninState

`func (o *ProvidersResponseMediaContainer) GetMyPlexSigninState() interface{}`

GetMyPlexSigninState returns the MyPlexSigninState field if non-nil, zero value otherwise.

### GetMyPlexSigninStateOk

`func (o *ProvidersResponseMediaContainer) GetMyPlexSigninStateOk() (*interface{}, bool)`

GetMyPlexSigninStateOk returns a tuple with the MyPlexSigninState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSigninState

`func (o *ProvidersResponseMediaContainer) SetMyPlexSigninState(v interface{})`

SetMyPlexSigninState sets MyPlexSigninState field to given value.

### HasMyPlexSigninState

`func (o *ProvidersResponseMediaContainer) HasMyPlexSigninState() bool`

HasMyPlexSigninState returns a boolean if a field has been set.

### SetMyPlexSigninStateNil

`func (o *ProvidersResponseMediaContainer) SetMyPlexSigninStateNil(b bool)`

 SetMyPlexSigninStateNil sets the value for MyPlexSigninState to be an explicit nil

### UnsetMyPlexSigninState
`func (o *ProvidersResponseMediaContainer) UnsetMyPlexSigninState()`

UnsetMyPlexSigninState ensures that no value is present for MyPlexSigninState, not even an explicit nil
### GetMyPlexSubscription

`func (o *ProvidersResponseMediaContainer) GetMyPlexSubscription() bool`

GetMyPlexSubscription returns the MyPlexSubscription field if non-nil, zero value otherwise.

### GetMyPlexSubscriptionOk

`func (o *ProvidersResponseMediaContainer) GetMyPlexSubscriptionOk() (*bool, bool)`

GetMyPlexSubscriptionOk returns a tuple with the MyPlexSubscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSubscription

`func (o *ProvidersResponseMediaContainer) SetMyPlexSubscription(v bool)`

SetMyPlexSubscription sets MyPlexSubscription field to given value.

### HasMyPlexSubscription

`func (o *ProvidersResponseMediaContainer) HasMyPlexSubscription() bool`

HasMyPlexSubscription returns a boolean if a field has been set.

### GetMyPlexUsername

`func (o *ProvidersResponseMediaContainer) GetMyPlexUsername() string`

GetMyPlexUsername returns the MyPlexUsername field if non-nil, zero value otherwise.

### GetMyPlexUsernameOk

`func (o *ProvidersResponseMediaContainer) GetMyPlexUsernameOk() (*string, bool)`

GetMyPlexUsernameOk returns a tuple with the MyPlexUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexUsername

`func (o *ProvidersResponseMediaContainer) SetMyPlexUsername(v string)`

SetMyPlexUsername sets MyPlexUsername field to given value.

### HasMyPlexUsername

`func (o *ProvidersResponseMediaContainer) HasMyPlexUsername() bool`

HasMyPlexUsername returns a boolean if a field has been set.

### GetOfflineTranscode

`func (o *ProvidersResponseMediaContainer) GetOfflineTranscode() int32`

GetOfflineTranscode returns the OfflineTranscode field if non-nil, zero value otherwise.

### GetOfflineTranscodeOk

`func (o *ProvidersResponseMediaContainer) GetOfflineTranscodeOk() (*int32, bool)`

GetOfflineTranscodeOk returns a tuple with the OfflineTranscode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfflineTranscode

`func (o *ProvidersResponseMediaContainer) SetOfflineTranscode(v int32)`

SetOfflineTranscode sets OfflineTranscode field to given value.

### HasOfflineTranscode

`func (o *ProvidersResponseMediaContainer) HasOfflineTranscode() bool`

HasOfflineTranscode returns a boolean if a field has been set.

### GetOwnerFeatures

`func (o *ProvidersResponseMediaContainer) GetOwnerFeatures() string`

GetOwnerFeatures returns the OwnerFeatures field if non-nil, zero value otherwise.

### GetOwnerFeaturesOk

`func (o *ProvidersResponseMediaContainer) GetOwnerFeaturesOk() (*string, bool)`

GetOwnerFeaturesOk returns a tuple with the OwnerFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerFeatures

`func (o *ProvidersResponseMediaContainer) SetOwnerFeatures(v string)`

SetOwnerFeatures sets OwnerFeatures field to given value.

### HasOwnerFeatures

`func (o *ProvidersResponseMediaContainer) HasOwnerFeatures() bool`

HasOwnerFeatures returns a boolean if a field has been set.

### GetPlatform

`func (o *ProvidersResponseMediaContainer) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *ProvidersResponseMediaContainer) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *ProvidersResponseMediaContainer) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *ProvidersResponseMediaContainer) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlatformVersion

`func (o *ProvidersResponseMediaContainer) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *ProvidersResponseMediaContainer) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *ProvidersResponseMediaContainer) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *ProvidersResponseMediaContainer) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### GetPluginHost

`func (o *ProvidersResponseMediaContainer) GetPluginHost() bool`

GetPluginHost returns the PluginHost field if non-nil, zero value otherwise.

### GetPluginHostOk

`func (o *ProvidersResponseMediaContainer) GetPluginHostOk() (*bool, bool)`

GetPluginHostOk returns a tuple with the PluginHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginHost

`func (o *ProvidersResponseMediaContainer) SetPluginHost(v bool)`

SetPluginHost sets PluginHost field to given value.

### HasPluginHost

`func (o *ProvidersResponseMediaContainer) HasPluginHost() bool`

HasPluginHost returns a boolean if a field has been set.

### GetPushNotifications

`func (o *ProvidersResponseMediaContainer) GetPushNotifications() bool`

GetPushNotifications returns the PushNotifications field if non-nil, zero value otherwise.

### GetPushNotificationsOk

`func (o *ProvidersResponseMediaContainer) GetPushNotificationsOk() (*bool, bool)`

GetPushNotificationsOk returns a tuple with the PushNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushNotifications

`func (o *ProvidersResponseMediaContainer) SetPushNotifications(v bool)`

SetPushNotifications sets PushNotifications field to given value.

### HasPushNotifications

`func (o *ProvidersResponseMediaContainer) HasPushNotifications() bool`

HasPushNotifications returns a boolean if a field has been set.

### GetReadOnlyLibraries

`func (o *ProvidersResponseMediaContainer) GetReadOnlyLibraries() bool`

GetReadOnlyLibraries returns the ReadOnlyLibraries field if non-nil, zero value otherwise.

### GetReadOnlyLibrariesOk

`func (o *ProvidersResponseMediaContainer) GetReadOnlyLibrariesOk() (*bool, bool)`

GetReadOnlyLibrariesOk returns a tuple with the ReadOnlyLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadOnlyLibraries

`func (o *ProvidersResponseMediaContainer) SetReadOnlyLibraries(v bool)`

SetReadOnlyLibraries sets ReadOnlyLibraries field to given value.

### HasReadOnlyLibraries

`func (o *ProvidersResponseMediaContainer) HasReadOnlyLibraries() bool`

HasReadOnlyLibraries returns a boolean if a field has been set.

### GetStreamDisplayTitleIncludesFormat

`func (o *ProvidersResponseMediaContainer) GetStreamDisplayTitleIncludesFormat() bool`

GetStreamDisplayTitleIncludesFormat returns the StreamDisplayTitleIncludesFormat field if non-nil, zero value otherwise.

### GetStreamDisplayTitleIncludesFormatOk

`func (o *ProvidersResponseMediaContainer) GetStreamDisplayTitleIncludesFormatOk() (*bool, bool)`

GetStreamDisplayTitleIncludesFormatOk returns a tuple with the StreamDisplayTitleIncludesFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamDisplayTitleIncludesFormat

`func (o *ProvidersResponseMediaContainer) SetStreamDisplayTitleIncludesFormat(v bool)`

SetStreamDisplayTitleIncludesFormat sets StreamDisplayTitleIncludesFormat field to given value.

### HasStreamDisplayTitleIncludesFormat

`func (o *ProvidersResponseMediaContainer) HasStreamDisplayTitleIncludesFormat() bool`

HasStreamDisplayTitleIncludesFormat returns a boolean if a field has been set.

### GetStreamingBrainABRVersion

`func (o *ProvidersResponseMediaContainer) GetStreamingBrainABRVersion() int32`

GetStreamingBrainABRVersion returns the StreamingBrainABRVersion field if non-nil, zero value otherwise.

### GetStreamingBrainABRVersionOk

`func (o *ProvidersResponseMediaContainer) GetStreamingBrainABRVersionOk() (*int32, bool)`

GetStreamingBrainABRVersionOk returns a tuple with the StreamingBrainABRVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainABRVersion

`func (o *ProvidersResponseMediaContainer) SetStreamingBrainABRVersion(v int32)`

SetStreamingBrainABRVersion sets StreamingBrainABRVersion field to given value.

### HasStreamingBrainABRVersion

`func (o *ProvidersResponseMediaContainer) HasStreamingBrainABRVersion() bool`

HasStreamingBrainABRVersion returns a boolean if a field has been set.

### GetStreamingBrainVersion

`func (o *ProvidersResponseMediaContainer) GetStreamingBrainVersion() int32`

GetStreamingBrainVersion returns the StreamingBrainVersion field if non-nil, zero value otherwise.

### GetStreamingBrainVersionOk

`func (o *ProvidersResponseMediaContainer) GetStreamingBrainVersionOk() (*int32, bool)`

GetStreamingBrainVersionOk returns a tuple with the StreamingBrainVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainVersion

`func (o *ProvidersResponseMediaContainer) SetStreamingBrainVersion(v int32)`

SetStreamingBrainVersion sets StreamingBrainVersion field to given value.

### HasStreamingBrainVersion

`func (o *ProvidersResponseMediaContainer) HasStreamingBrainVersion() bool`

HasStreamingBrainVersion returns a boolean if a field has been set.

### GetSync

`func (o *ProvidersResponseMediaContainer) GetSync() bool`

GetSync returns the Sync field if non-nil, zero value otherwise.

### GetSyncOk

`func (o *ProvidersResponseMediaContainer) GetSyncOk() (*bool, bool)`

GetSyncOk returns a tuple with the Sync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSync

`func (o *ProvidersResponseMediaContainer) SetSync(v bool)`

SetSync sets Sync field to given value.

### HasSync

`func (o *ProvidersResponseMediaContainer) HasSync() bool`

HasSync returns a boolean if a field has been set.

### GetTranscoderActiveVideoSessions

`func (o *ProvidersResponseMediaContainer) GetTranscoderActiveVideoSessions() int32`

GetTranscoderActiveVideoSessions returns the TranscoderActiveVideoSessions field if non-nil, zero value otherwise.

### GetTranscoderActiveVideoSessionsOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderActiveVideoSessionsOk() (*int32, bool)`

GetTranscoderActiveVideoSessionsOk returns a tuple with the TranscoderActiveVideoSessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderActiveVideoSessions

`func (o *ProvidersResponseMediaContainer) SetTranscoderActiveVideoSessions(v int32)`

SetTranscoderActiveVideoSessions sets TranscoderActiveVideoSessions field to given value.

### HasTranscoderActiveVideoSessions

`func (o *ProvidersResponseMediaContainer) HasTranscoderActiveVideoSessions() bool`

HasTranscoderActiveVideoSessions returns a boolean if a field has been set.

### GetTranscoderAudio

`func (o *ProvidersResponseMediaContainer) GetTranscoderAudio() bool`

GetTranscoderAudio returns the TranscoderAudio field if non-nil, zero value otherwise.

### GetTranscoderAudioOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderAudioOk() (*bool, bool)`

GetTranscoderAudioOk returns a tuple with the TranscoderAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderAudio

`func (o *ProvidersResponseMediaContainer) SetTranscoderAudio(v bool)`

SetTranscoderAudio sets TranscoderAudio field to given value.

### HasTranscoderAudio

`func (o *ProvidersResponseMediaContainer) HasTranscoderAudio() bool`

HasTranscoderAudio returns a boolean if a field has been set.

### GetTranscoderLyrics

`func (o *ProvidersResponseMediaContainer) GetTranscoderLyrics() bool`

GetTranscoderLyrics returns the TranscoderLyrics field if non-nil, zero value otherwise.

### GetTranscoderLyricsOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderLyricsOk() (*bool, bool)`

GetTranscoderLyricsOk returns a tuple with the TranscoderLyrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderLyrics

`func (o *ProvidersResponseMediaContainer) SetTranscoderLyrics(v bool)`

SetTranscoderLyrics sets TranscoderLyrics field to given value.

### HasTranscoderLyrics

`func (o *ProvidersResponseMediaContainer) HasTranscoderLyrics() bool`

HasTranscoderLyrics returns a boolean if a field has been set.

### GetTranscoderPhoto

`func (o *ProvidersResponseMediaContainer) GetTranscoderPhoto() bool`

GetTranscoderPhoto returns the TranscoderPhoto field if non-nil, zero value otherwise.

### GetTranscoderPhotoOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderPhotoOk() (*bool, bool)`

GetTranscoderPhotoOk returns a tuple with the TranscoderPhoto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderPhoto

`func (o *ProvidersResponseMediaContainer) SetTranscoderPhoto(v bool)`

SetTranscoderPhoto sets TranscoderPhoto field to given value.

### HasTranscoderPhoto

`func (o *ProvidersResponseMediaContainer) HasTranscoderPhoto() bool`

HasTranscoderPhoto returns a boolean if a field has been set.

### GetTranscoderSubtitles

`func (o *ProvidersResponseMediaContainer) GetTranscoderSubtitles() bool`

GetTranscoderSubtitles returns the TranscoderSubtitles field if non-nil, zero value otherwise.

### GetTranscoderSubtitlesOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderSubtitlesOk() (*bool, bool)`

GetTranscoderSubtitlesOk returns a tuple with the TranscoderSubtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderSubtitles

`func (o *ProvidersResponseMediaContainer) SetTranscoderSubtitles(v bool)`

SetTranscoderSubtitles sets TranscoderSubtitles field to given value.

### HasTranscoderSubtitles

`func (o *ProvidersResponseMediaContainer) HasTranscoderSubtitles() bool`

HasTranscoderSubtitles returns a boolean if a field has been set.

### GetTranscoderVideo

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideo() bool`

GetTranscoderVideo returns the TranscoderVideo field if non-nil, zero value otherwise.

### GetTranscoderVideoOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoOk() (*bool, bool)`

GetTranscoderVideoOk returns a tuple with the TranscoderVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideo

`func (o *ProvidersResponseMediaContainer) SetTranscoderVideo(v bool)`

SetTranscoderVideo sets TranscoderVideo field to given value.

### HasTranscoderVideo

`func (o *ProvidersResponseMediaContainer) HasTranscoderVideo() bool`

HasTranscoderVideo returns a boolean if a field has been set.

### GetTranscoderVideoBitrates

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoBitrates() string`

GetTranscoderVideoBitrates returns the TranscoderVideoBitrates field if non-nil, zero value otherwise.

### GetTranscoderVideoBitratesOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoBitratesOk() (*string, bool)`

GetTranscoderVideoBitratesOk returns a tuple with the TranscoderVideoBitrates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoBitrates

`func (o *ProvidersResponseMediaContainer) SetTranscoderVideoBitrates(v string)`

SetTranscoderVideoBitrates sets TranscoderVideoBitrates field to given value.

### HasTranscoderVideoBitrates

`func (o *ProvidersResponseMediaContainer) HasTranscoderVideoBitrates() bool`

HasTranscoderVideoBitrates returns a boolean if a field has been set.

### GetTranscoderVideoQualities

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoQualities() string`

GetTranscoderVideoQualities returns the TranscoderVideoQualities field if non-nil, zero value otherwise.

### GetTranscoderVideoQualitiesOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoQualitiesOk() (*string, bool)`

GetTranscoderVideoQualitiesOk returns a tuple with the TranscoderVideoQualities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoQualities

`func (o *ProvidersResponseMediaContainer) SetTranscoderVideoQualities(v string)`

SetTranscoderVideoQualities sets TranscoderVideoQualities field to given value.

### HasTranscoderVideoQualities

`func (o *ProvidersResponseMediaContainer) HasTranscoderVideoQualities() bool`

HasTranscoderVideoQualities returns a boolean if a field has been set.

### GetTranscoderVideoResolutions

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoResolutions() string`

GetTranscoderVideoResolutions returns the TranscoderVideoResolutions field if non-nil, zero value otherwise.

### GetTranscoderVideoResolutionsOk

`func (o *ProvidersResponseMediaContainer) GetTranscoderVideoResolutionsOk() (*string, bool)`

GetTranscoderVideoResolutionsOk returns a tuple with the TranscoderVideoResolutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoResolutions

`func (o *ProvidersResponseMediaContainer) SetTranscoderVideoResolutions(v string)`

SetTranscoderVideoResolutions sets TranscoderVideoResolutions field to given value.

### HasTranscoderVideoResolutions

`func (o *ProvidersResponseMediaContainer) HasTranscoderVideoResolutions() bool`

HasTranscoderVideoResolutions returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ProvidersResponseMediaContainer) GetUpdatedAt() int32`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ProvidersResponseMediaContainer) GetUpdatedAtOk() (*int32, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ProvidersResponseMediaContainer) SetUpdatedAt(v int32)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ProvidersResponseMediaContainer) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *ProvidersResponseMediaContainer) GetUpdater() bool`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *ProvidersResponseMediaContainer) GetUpdaterOk() (*bool, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *ProvidersResponseMediaContainer) SetUpdater(v bool)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *ProvidersResponseMediaContainer) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *ProvidersResponseMediaContainer) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ProvidersResponseMediaContainer) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ProvidersResponseMediaContainer) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *ProvidersResponseMediaContainer) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVoiceSearch

`func (o *ProvidersResponseMediaContainer) GetVoiceSearch() bool`

GetVoiceSearch returns the VoiceSearch field if non-nil, zero value otherwise.

### GetVoiceSearchOk

`func (o *ProvidersResponseMediaContainer) GetVoiceSearchOk() (*bool, bool)`

GetVoiceSearchOk returns a tuple with the VoiceSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceSearch

`func (o *ProvidersResponseMediaContainer) SetVoiceSearch(v bool)`

SetVoiceSearch sets VoiceSearch field to given value.

### HasVoiceSearch

`func (o *ProvidersResponseMediaContainer) HasVoiceSearch() bool`

HasVoiceSearch returns a boolean if a field has been set.

### GetMediaProvider

`func (o *ProvidersResponseMediaContainer) GetMediaProvider() []Provider`

GetMediaProvider returns the MediaProvider field if non-nil, zero value otherwise.

### GetMediaProviderOk

`func (o *ProvidersResponseMediaContainer) GetMediaProviderOk() (*[]Provider, bool)`

GetMediaProviderOk returns a tuple with the MediaProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaProvider

`func (o *ProvidersResponseMediaContainer) SetMediaProvider(v []Provider)`

SetMediaProvider sets MediaProvider field to given value.

### HasMediaProvider

`func (o *ProvidersResponseMediaContainer) HasMediaProvider() bool`

HasMediaProvider returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


