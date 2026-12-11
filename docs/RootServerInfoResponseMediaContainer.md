# RootServerInfoResponseMediaContainer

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
**Directory** | Pointer to [**[]Directory**](Directory.md) |  | [optional] 

## Methods

### NewRootServerInfoResponseMediaContainer

`func NewRootServerInfoResponseMediaContainer() *RootServerInfoResponseMediaContainer`

NewRootServerInfoResponseMediaContainer instantiates a new RootServerInfoResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRootServerInfoResponseMediaContainerWithDefaults

`func NewRootServerInfoResponseMediaContainerWithDefaults() *RootServerInfoResponseMediaContainer`

NewRootServerInfoResponseMediaContainerWithDefaults instantiates a new RootServerInfoResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *RootServerInfoResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *RootServerInfoResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *RootServerInfoResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *RootServerInfoResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *RootServerInfoResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *RootServerInfoResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *RootServerInfoResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *RootServerInfoResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *RootServerInfoResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *RootServerInfoResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *RootServerInfoResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *RootServerInfoResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *RootServerInfoResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *RootServerInfoResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *RootServerInfoResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *RootServerInfoResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowCameraUpload

`func (o *RootServerInfoResponseMediaContainer) GetAllowCameraUpload() bool`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *RootServerInfoResponseMediaContainer) GetAllowCameraUploadOk() (*bool, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *RootServerInfoResponseMediaContainer) SetAllowCameraUpload(v bool)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.

### HasAllowCameraUpload

`func (o *RootServerInfoResponseMediaContainer) HasAllowCameraUpload() bool`

HasAllowCameraUpload returns a boolean if a field has been set.

### GetAllowChannelAccess

`func (o *RootServerInfoResponseMediaContainer) GetAllowChannelAccess() bool`

GetAllowChannelAccess returns the AllowChannelAccess field if non-nil, zero value otherwise.

### GetAllowChannelAccessOk

`func (o *RootServerInfoResponseMediaContainer) GetAllowChannelAccessOk() (*bool, bool)`

GetAllowChannelAccessOk returns a tuple with the AllowChannelAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannelAccess

`func (o *RootServerInfoResponseMediaContainer) SetAllowChannelAccess(v bool)`

SetAllowChannelAccess sets AllowChannelAccess field to given value.

### HasAllowChannelAccess

`func (o *RootServerInfoResponseMediaContainer) HasAllowChannelAccess() bool`

HasAllowChannelAccess returns a boolean if a field has been set.

### GetAllowMediaDeletion

`func (o *RootServerInfoResponseMediaContainer) GetAllowMediaDeletion() bool`

GetAllowMediaDeletion returns the AllowMediaDeletion field if non-nil, zero value otherwise.

### GetAllowMediaDeletionOk

`func (o *RootServerInfoResponseMediaContainer) GetAllowMediaDeletionOk() (*bool, bool)`

GetAllowMediaDeletionOk returns a tuple with the AllowMediaDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMediaDeletion

`func (o *RootServerInfoResponseMediaContainer) SetAllowMediaDeletion(v bool)`

SetAllowMediaDeletion sets AllowMediaDeletion field to given value.

### HasAllowMediaDeletion

`func (o *RootServerInfoResponseMediaContainer) HasAllowMediaDeletion() bool`

HasAllowMediaDeletion returns a boolean if a field has been set.

### GetAllowSharing

`func (o *RootServerInfoResponseMediaContainer) GetAllowSharing() bool`

GetAllowSharing returns the AllowSharing field if non-nil, zero value otherwise.

### GetAllowSharingOk

`func (o *RootServerInfoResponseMediaContainer) GetAllowSharingOk() (*bool, bool)`

GetAllowSharingOk returns a tuple with the AllowSharing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSharing

`func (o *RootServerInfoResponseMediaContainer) SetAllowSharing(v bool)`

SetAllowSharing sets AllowSharing field to given value.

### HasAllowSharing

`func (o *RootServerInfoResponseMediaContainer) HasAllowSharing() bool`

HasAllowSharing returns a boolean if a field has been set.

### GetAllowSync

`func (o *RootServerInfoResponseMediaContainer) GetAllowSync() bool`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *RootServerInfoResponseMediaContainer) GetAllowSyncOk() (*bool, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *RootServerInfoResponseMediaContainer) SetAllowSync(v bool)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *RootServerInfoResponseMediaContainer) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetAllowTuners

`func (o *RootServerInfoResponseMediaContainer) GetAllowTuners() bool`

GetAllowTuners returns the AllowTuners field if non-nil, zero value otherwise.

### GetAllowTunersOk

`func (o *RootServerInfoResponseMediaContainer) GetAllowTunersOk() (*bool, bool)`

GetAllowTunersOk returns a tuple with the AllowTuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowTuners

`func (o *RootServerInfoResponseMediaContainer) SetAllowTuners(v bool)`

SetAllowTuners sets AllowTuners field to given value.

### HasAllowTuners

`func (o *RootServerInfoResponseMediaContainer) HasAllowTuners() bool`

HasAllowTuners returns a boolean if a field has been set.

### GetBackgroundProcessing

`func (o *RootServerInfoResponseMediaContainer) GetBackgroundProcessing() bool`

GetBackgroundProcessing returns the BackgroundProcessing field if non-nil, zero value otherwise.

### GetBackgroundProcessingOk

`func (o *RootServerInfoResponseMediaContainer) GetBackgroundProcessingOk() (*bool, bool)`

GetBackgroundProcessingOk returns a tuple with the BackgroundProcessing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundProcessing

`func (o *RootServerInfoResponseMediaContainer) SetBackgroundProcessing(v bool)`

SetBackgroundProcessing sets BackgroundProcessing field to given value.

### HasBackgroundProcessing

`func (o *RootServerInfoResponseMediaContainer) HasBackgroundProcessing() bool`

HasBackgroundProcessing returns a boolean if a field has been set.

### GetCertificate

`func (o *RootServerInfoResponseMediaContainer) GetCertificate() bool`

GetCertificate returns the Certificate field if non-nil, zero value otherwise.

### GetCertificateOk

`func (o *RootServerInfoResponseMediaContainer) GetCertificateOk() (*bool, bool)`

GetCertificateOk returns a tuple with the Certificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificate

`func (o *RootServerInfoResponseMediaContainer) SetCertificate(v bool)`

SetCertificate sets Certificate field to given value.

### HasCertificate

`func (o *RootServerInfoResponseMediaContainer) HasCertificate() bool`

HasCertificate returns a boolean if a field has been set.

### GetCompanionProxy

`func (o *RootServerInfoResponseMediaContainer) GetCompanionProxy() bool`

GetCompanionProxy returns the CompanionProxy field if non-nil, zero value otherwise.

### GetCompanionProxyOk

`func (o *RootServerInfoResponseMediaContainer) GetCompanionProxyOk() (*bool, bool)`

GetCompanionProxyOk returns a tuple with the CompanionProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanionProxy

`func (o *RootServerInfoResponseMediaContainer) SetCompanionProxy(v bool)`

SetCompanionProxy sets CompanionProxy field to given value.

### HasCompanionProxy

`func (o *RootServerInfoResponseMediaContainer) HasCompanionProxy() bool`

HasCompanionProxy returns a boolean if a field has been set.

### GetCountryCode

`func (o *RootServerInfoResponseMediaContainer) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *RootServerInfoResponseMediaContainer) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *RootServerInfoResponseMediaContainer) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *RootServerInfoResponseMediaContainer) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetDiagnostics

`func (o *RootServerInfoResponseMediaContainer) GetDiagnostics() string`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *RootServerInfoResponseMediaContainer) GetDiagnosticsOk() (*string, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *RootServerInfoResponseMediaContainer) SetDiagnostics(v string)`

SetDiagnostics sets Diagnostics field to given value.

### HasDiagnostics

`func (o *RootServerInfoResponseMediaContainer) HasDiagnostics() bool`

HasDiagnostics returns a boolean if a field has been set.

### GetEventStream

`func (o *RootServerInfoResponseMediaContainer) GetEventStream() bool`

GetEventStream returns the EventStream field if non-nil, zero value otherwise.

### GetEventStreamOk

`func (o *RootServerInfoResponseMediaContainer) GetEventStreamOk() (*bool, bool)`

GetEventStreamOk returns a tuple with the EventStream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventStream

`func (o *RootServerInfoResponseMediaContainer) SetEventStream(v bool)`

SetEventStream sets EventStream field to given value.

### HasEventStream

`func (o *RootServerInfoResponseMediaContainer) HasEventStream() bool`

HasEventStream returns a boolean if a field has been set.

### GetFriendlyName

`func (o *RootServerInfoResponseMediaContainer) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *RootServerInfoResponseMediaContainer) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *RootServerInfoResponseMediaContainer) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.

### HasFriendlyName

`func (o *RootServerInfoResponseMediaContainer) HasFriendlyName() bool`

HasFriendlyName returns a boolean if a field has been set.

### GetHubSearch

`func (o *RootServerInfoResponseMediaContainer) GetHubSearch() bool`

GetHubSearch returns the HubSearch field if non-nil, zero value otherwise.

### GetHubSearchOk

`func (o *RootServerInfoResponseMediaContainer) GetHubSearchOk() (*bool, bool)`

GetHubSearchOk returns a tuple with the HubSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubSearch

`func (o *RootServerInfoResponseMediaContainer) SetHubSearch(v bool)`

SetHubSearch sets HubSearch field to given value.

### HasHubSearch

`func (o *RootServerInfoResponseMediaContainer) HasHubSearch() bool`

HasHubSearch returns a boolean if a field has been set.

### GetItemClusters

`func (o *RootServerInfoResponseMediaContainer) GetItemClusters() bool`

GetItemClusters returns the ItemClusters field if non-nil, zero value otherwise.

### GetItemClustersOk

`func (o *RootServerInfoResponseMediaContainer) GetItemClustersOk() (*bool, bool)`

GetItemClustersOk returns a tuple with the ItemClusters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemClusters

`func (o *RootServerInfoResponseMediaContainer) SetItemClusters(v bool)`

SetItemClusters sets ItemClusters field to given value.

### HasItemClusters

`func (o *RootServerInfoResponseMediaContainer) HasItemClusters() bool`

HasItemClusters returns a boolean if a field has been set.

### GetLivetv

`func (o *RootServerInfoResponseMediaContainer) GetLivetv() int32`

GetLivetv returns the Livetv field if non-nil, zero value otherwise.

### GetLivetvOk

`func (o *RootServerInfoResponseMediaContainer) GetLivetvOk() (*int32, bool)`

GetLivetvOk returns a tuple with the Livetv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLivetv

`func (o *RootServerInfoResponseMediaContainer) SetLivetv(v int32)`

SetLivetv sets Livetv field to given value.

### HasLivetv

`func (o *RootServerInfoResponseMediaContainer) HasLivetv() bool`

HasLivetv returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *RootServerInfoResponseMediaContainer) GetMachineIdentifier() interface{}`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *RootServerInfoResponseMediaContainer) GetMachineIdentifierOk() (*interface{}, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *RootServerInfoResponseMediaContainer) SetMachineIdentifier(v interface{})`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *RootServerInfoResponseMediaContainer) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### SetMachineIdentifierNil

`func (o *RootServerInfoResponseMediaContainer) SetMachineIdentifierNil(b bool)`

 SetMachineIdentifierNil sets the value for MachineIdentifier to be an explicit nil

### UnsetMachineIdentifier
`func (o *RootServerInfoResponseMediaContainer) UnsetMachineIdentifier()`

UnsetMachineIdentifier ensures that no value is present for MachineIdentifier, not even an explicit nil
### GetMediaProviders

`func (o *RootServerInfoResponseMediaContainer) GetMediaProviders() bool`

GetMediaProviders returns the MediaProviders field if non-nil, zero value otherwise.

### GetMediaProvidersOk

`func (o *RootServerInfoResponseMediaContainer) GetMediaProvidersOk() (*bool, bool)`

GetMediaProvidersOk returns a tuple with the MediaProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaProviders

`func (o *RootServerInfoResponseMediaContainer) SetMediaProviders(v bool)`

SetMediaProviders sets MediaProviders field to given value.

### HasMediaProviders

`func (o *RootServerInfoResponseMediaContainer) HasMediaProviders() bool`

HasMediaProviders returns a boolean if a field has been set.

### GetMultiuser

`func (o *RootServerInfoResponseMediaContainer) GetMultiuser() bool`

GetMultiuser returns the Multiuser field if non-nil, zero value otherwise.

### GetMultiuserOk

`func (o *RootServerInfoResponseMediaContainer) GetMultiuserOk() (*bool, bool)`

GetMultiuserOk returns a tuple with the Multiuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiuser

`func (o *RootServerInfoResponseMediaContainer) SetMultiuser(v bool)`

SetMultiuser sets Multiuser field to given value.

### HasMultiuser

`func (o *RootServerInfoResponseMediaContainer) HasMultiuser() bool`

HasMultiuser returns a boolean if a field has been set.

### GetMusicAnalysis

`func (o *RootServerInfoResponseMediaContainer) GetMusicAnalysis() int32`

GetMusicAnalysis returns the MusicAnalysis field if non-nil, zero value otherwise.

### GetMusicAnalysisOk

`func (o *RootServerInfoResponseMediaContainer) GetMusicAnalysisOk() (*int32, bool)`

GetMusicAnalysisOk returns a tuple with the MusicAnalysis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysis

`func (o *RootServerInfoResponseMediaContainer) SetMusicAnalysis(v int32)`

SetMusicAnalysis sets MusicAnalysis field to given value.

### HasMusicAnalysis

`func (o *RootServerInfoResponseMediaContainer) HasMusicAnalysis() bool`

HasMusicAnalysis returns a boolean if a field has been set.

### GetMyPlex

`func (o *RootServerInfoResponseMediaContainer) GetMyPlex() bool`

GetMyPlex returns the MyPlex field if non-nil, zero value otherwise.

### GetMyPlexOk

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexOk() (*bool, bool)`

GetMyPlexOk returns a tuple with the MyPlex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlex

`func (o *RootServerInfoResponseMediaContainer) SetMyPlex(v bool)`

SetMyPlex sets MyPlex field to given value.

### HasMyPlex

`func (o *RootServerInfoResponseMediaContainer) HasMyPlex() bool`

HasMyPlex returns a boolean if a field has been set.

### GetMyPlexMappingState

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexMappingState() interface{}`

GetMyPlexMappingState returns the MyPlexMappingState field if non-nil, zero value otherwise.

### GetMyPlexMappingStateOk

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexMappingStateOk() (*interface{}, bool)`

GetMyPlexMappingStateOk returns a tuple with the MyPlexMappingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexMappingState

`func (o *RootServerInfoResponseMediaContainer) SetMyPlexMappingState(v interface{})`

SetMyPlexMappingState sets MyPlexMappingState field to given value.

### HasMyPlexMappingState

`func (o *RootServerInfoResponseMediaContainer) HasMyPlexMappingState() bool`

HasMyPlexMappingState returns a boolean if a field has been set.

### SetMyPlexMappingStateNil

`func (o *RootServerInfoResponseMediaContainer) SetMyPlexMappingStateNil(b bool)`

 SetMyPlexMappingStateNil sets the value for MyPlexMappingState to be an explicit nil

### UnsetMyPlexMappingState
`func (o *RootServerInfoResponseMediaContainer) UnsetMyPlexMappingState()`

UnsetMyPlexMappingState ensures that no value is present for MyPlexMappingState, not even an explicit nil
### GetMyPlexSigninState

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexSigninState() interface{}`

GetMyPlexSigninState returns the MyPlexSigninState field if non-nil, zero value otherwise.

### GetMyPlexSigninStateOk

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexSigninStateOk() (*interface{}, bool)`

GetMyPlexSigninStateOk returns a tuple with the MyPlexSigninState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSigninState

`func (o *RootServerInfoResponseMediaContainer) SetMyPlexSigninState(v interface{})`

SetMyPlexSigninState sets MyPlexSigninState field to given value.

### HasMyPlexSigninState

`func (o *RootServerInfoResponseMediaContainer) HasMyPlexSigninState() bool`

HasMyPlexSigninState returns a boolean if a field has been set.

### SetMyPlexSigninStateNil

`func (o *RootServerInfoResponseMediaContainer) SetMyPlexSigninStateNil(b bool)`

 SetMyPlexSigninStateNil sets the value for MyPlexSigninState to be an explicit nil

### UnsetMyPlexSigninState
`func (o *RootServerInfoResponseMediaContainer) UnsetMyPlexSigninState()`

UnsetMyPlexSigninState ensures that no value is present for MyPlexSigninState, not even an explicit nil
### GetMyPlexSubscription

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexSubscription() bool`

GetMyPlexSubscription returns the MyPlexSubscription field if non-nil, zero value otherwise.

### GetMyPlexSubscriptionOk

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexSubscriptionOk() (*bool, bool)`

GetMyPlexSubscriptionOk returns a tuple with the MyPlexSubscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSubscription

`func (o *RootServerInfoResponseMediaContainer) SetMyPlexSubscription(v bool)`

SetMyPlexSubscription sets MyPlexSubscription field to given value.

### HasMyPlexSubscription

`func (o *RootServerInfoResponseMediaContainer) HasMyPlexSubscription() bool`

HasMyPlexSubscription returns a boolean if a field has been set.

### GetMyPlexUsername

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexUsername() string`

GetMyPlexUsername returns the MyPlexUsername field if non-nil, zero value otherwise.

### GetMyPlexUsernameOk

`func (o *RootServerInfoResponseMediaContainer) GetMyPlexUsernameOk() (*string, bool)`

GetMyPlexUsernameOk returns a tuple with the MyPlexUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexUsername

`func (o *RootServerInfoResponseMediaContainer) SetMyPlexUsername(v string)`

SetMyPlexUsername sets MyPlexUsername field to given value.

### HasMyPlexUsername

`func (o *RootServerInfoResponseMediaContainer) HasMyPlexUsername() bool`

HasMyPlexUsername returns a boolean if a field has been set.

### GetOfflineTranscode

`func (o *RootServerInfoResponseMediaContainer) GetOfflineTranscode() int32`

GetOfflineTranscode returns the OfflineTranscode field if non-nil, zero value otherwise.

### GetOfflineTranscodeOk

`func (o *RootServerInfoResponseMediaContainer) GetOfflineTranscodeOk() (*int32, bool)`

GetOfflineTranscodeOk returns a tuple with the OfflineTranscode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfflineTranscode

`func (o *RootServerInfoResponseMediaContainer) SetOfflineTranscode(v int32)`

SetOfflineTranscode sets OfflineTranscode field to given value.

### HasOfflineTranscode

`func (o *RootServerInfoResponseMediaContainer) HasOfflineTranscode() bool`

HasOfflineTranscode returns a boolean if a field has been set.

### GetOwnerFeatures

`func (o *RootServerInfoResponseMediaContainer) GetOwnerFeatures() string`

GetOwnerFeatures returns the OwnerFeatures field if non-nil, zero value otherwise.

### GetOwnerFeaturesOk

`func (o *RootServerInfoResponseMediaContainer) GetOwnerFeaturesOk() (*string, bool)`

GetOwnerFeaturesOk returns a tuple with the OwnerFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerFeatures

`func (o *RootServerInfoResponseMediaContainer) SetOwnerFeatures(v string)`

SetOwnerFeatures sets OwnerFeatures field to given value.

### HasOwnerFeatures

`func (o *RootServerInfoResponseMediaContainer) HasOwnerFeatures() bool`

HasOwnerFeatures returns a boolean if a field has been set.

### GetPlatform

`func (o *RootServerInfoResponseMediaContainer) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *RootServerInfoResponseMediaContainer) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *RootServerInfoResponseMediaContainer) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *RootServerInfoResponseMediaContainer) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlatformVersion

`func (o *RootServerInfoResponseMediaContainer) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *RootServerInfoResponseMediaContainer) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *RootServerInfoResponseMediaContainer) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *RootServerInfoResponseMediaContainer) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### GetPluginHost

`func (o *RootServerInfoResponseMediaContainer) GetPluginHost() bool`

GetPluginHost returns the PluginHost field if non-nil, zero value otherwise.

### GetPluginHostOk

`func (o *RootServerInfoResponseMediaContainer) GetPluginHostOk() (*bool, bool)`

GetPluginHostOk returns a tuple with the PluginHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginHost

`func (o *RootServerInfoResponseMediaContainer) SetPluginHost(v bool)`

SetPluginHost sets PluginHost field to given value.

### HasPluginHost

`func (o *RootServerInfoResponseMediaContainer) HasPluginHost() bool`

HasPluginHost returns a boolean if a field has been set.

### GetPushNotifications

`func (o *RootServerInfoResponseMediaContainer) GetPushNotifications() bool`

GetPushNotifications returns the PushNotifications field if non-nil, zero value otherwise.

### GetPushNotificationsOk

`func (o *RootServerInfoResponseMediaContainer) GetPushNotificationsOk() (*bool, bool)`

GetPushNotificationsOk returns a tuple with the PushNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushNotifications

`func (o *RootServerInfoResponseMediaContainer) SetPushNotifications(v bool)`

SetPushNotifications sets PushNotifications field to given value.

### HasPushNotifications

`func (o *RootServerInfoResponseMediaContainer) HasPushNotifications() bool`

HasPushNotifications returns a boolean if a field has been set.

### GetReadOnlyLibraries

`func (o *RootServerInfoResponseMediaContainer) GetReadOnlyLibraries() bool`

GetReadOnlyLibraries returns the ReadOnlyLibraries field if non-nil, zero value otherwise.

### GetReadOnlyLibrariesOk

`func (o *RootServerInfoResponseMediaContainer) GetReadOnlyLibrariesOk() (*bool, bool)`

GetReadOnlyLibrariesOk returns a tuple with the ReadOnlyLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadOnlyLibraries

`func (o *RootServerInfoResponseMediaContainer) SetReadOnlyLibraries(v bool)`

SetReadOnlyLibraries sets ReadOnlyLibraries field to given value.

### HasReadOnlyLibraries

`func (o *RootServerInfoResponseMediaContainer) HasReadOnlyLibraries() bool`

HasReadOnlyLibraries returns a boolean if a field has been set.

### GetStreamDisplayTitleIncludesFormat

`func (o *RootServerInfoResponseMediaContainer) GetStreamDisplayTitleIncludesFormat() bool`

GetStreamDisplayTitleIncludesFormat returns the StreamDisplayTitleIncludesFormat field if non-nil, zero value otherwise.

### GetStreamDisplayTitleIncludesFormatOk

`func (o *RootServerInfoResponseMediaContainer) GetStreamDisplayTitleIncludesFormatOk() (*bool, bool)`

GetStreamDisplayTitleIncludesFormatOk returns a tuple with the StreamDisplayTitleIncludesFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamDisplayTitleIncludesFormat

`func (o *RootServerInfoResponseMediaContainer) SetStreamDisplayTitleIncludesFormat(v bool)`

SetStreamDisplayTitleIncludesFormat sets StreamDisplayTitleIncludesFormat field to given value.

### HasStreamDisplayTitleIncludesFormat

`func (o *RootServerInfoResponseMediaContainer) HasStreamDisplayTitleIncludesFormat() bool`

HasStreamDisplayTitleIncludesFormat returns a boolean if a field has been set.

### GetStreamingBrainABRVersion

`func (o *RootServerInfoResponseMediaContainer) GetStreamingBrainABRVersion() int32`

GetStreamingBrainABRVersion returns the StreamingBrainABRVersion field if non-nil, zero value otherwise.

### GetStreamingBrainABRVersionOk

`func (o *RootServerInfoResponseMediaContainer) GetStreamingBrainABRVersionOk() (*int32, bool)`

GetStreamingBrainABRVersionOk returns a tuple with the StreamingBrainABRVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainABRVersion

`func (o *RootServerInfoResponseMediaContainer) SetStreamingBrainABRVersion(v int32)`

SetStreamingBrainABRVersion sets StreamingBrainABRVersion field to given value.

### HasStreamingBrainABRVersion

`func (o *RootServerInfoResponseMediaContainer) HasStreamingBrainABRVersion() bool`

HasStreamingBrainABRVersion returns a boolean if a field has been set.

### GetStreamingBrainVersion

`func (o *RootServerInfoResponseMediaContainer) GetStreamingBrainVersion() int32`

GetStreamingBrainVersion returns the StreamingBrainVersion field if non-nil, zero value otherwise.

### GetStreamingBrainVersionOk

`func (o *RootServerInfoResponseMediaContainer) GetStreamingBrainVersionOk() (*int32, bool)`

GetStreamingBrainVersionOk returns a tuple with the StreamingBrainVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainVersion

`func (o *RootServerInfoResponseMediaContainer) SetStreamingBrainVersion(v int32)`

SetStreamingBrainVersion sets StreamingBrainVersion field to given value.

### HasStreamingBrainVersion

`func (o *RootServerInfoResponseMediaContainer) HasStreamingBrainVersion() bool`

HasStreamingBrainVersion returns a boolean if a field has been set.

### GetSync

`func (o *RootServerInfoResponseMediaContainer) GetSync() bool`

GetSync returns the Sync field if non-nil, zero value otherwise.

### GetSyncOk

`func (o *RootServerInfoResponseMediaContainer) GetSyncOk() (*bool, bool)`

GetSyncOk returns a tuple with the Sync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSync

`func (o *RootServerInfoResponseMediaContainer) SetSync(v bool)`

SetSync sets Sync field to given value.

### HasSync

`func (o *RootServerInfoResponseMediaContainer) HasSync() bool`

HasSync returns a boolean if a field has been set.

### GetTranscoderActiveVideoSessions

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderActiveVideoSessions() int32`

GetTranscoderActiveVideoSessions returns the TranscoderActiveVideoSessions field if non-nil, zero value otherwise.

### GetTranscoderActiveVideoSessionsOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderActiveVideoSessionsOk() (*int32, bool)`

GetTranscoderActiveVideoSessionsOk returns a tuple with the TranscoderActiveVideoSessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderActiveVideoSessions

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderActiveVideoSessions(v int32)`

SetTranscoderActiveVideoSessions sets TranscoderActiveVideoSessions field to given value.

### HasTranscoderActiveVideoSessions

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderActiveVideoSessions() bool`

HasTranscoderActiveVideoSessions returns a boolean if a field has been set.

### GetTranscoderAudio

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderAudio() bool`

GetTranscoderAudio returns the TranscoderAudio field if non-nil, zero value otherwise.

### GetTranscoderAudioOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderAudioOk() (*bool, bool)`

GetTranscoderAudioOk returns a tuple with the TranscoderAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderAudio

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderAudio(v bool)`

SetTranscoderAudio sets TranscoderAudio field to given value.

### HasTranscoderAudio

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderAudio() bool`

HasTranscoderAudio returns a boolean if a field has been set.

### GetTranscoderLyrics

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderLyrics() bool`

GetTranscoderLyrics returns the TranscoderLyrics field if non-nil, zero value otherwise.

### GetTranscoderLyricsOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderLyricsOk() (*bool, bool)`

GetTranscoderLyricsOk returns a tuple with the TranscoderLyrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderLyrics

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderLyrics(v bool)`

SetTranscoderLyrics sets TranscoderLyrics field to given value.

### HasTranscoderLyrics

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderLyrics() bool`

HasTranscoderLyrics returns a boolean if a field has been set.

### GetTranscoderPhoto

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderPhoto() bool`

GetTranscoderPhoto returns the TranscoderPhoto field if non-nil, zero value otherwise.

### GetTranscoderPhotoOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderPhotoOk() (*bool, bool)`

GetTranscoderPhotoOk returns a tuple with the TranscoderPhoto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderPhoto

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderPhoto(v bool)`

SetTranscoderPhoto sets TranscoderPhoto field to given value.

### HasTranscoderPhoto

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderPhoto() bool`

HasTranscoderPhoto returns a boolean if a field has been set.

### GetTranscoderSubtitles

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderSubtitles() bool`

GetTranscoderSubtitles returns the TranscoderSubtitles field if non-nil, zero value otherwise.

### GetTranscoderSubtitlesOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderSubtitlesOk() (*bool, bool)`

GetTranscoderSubtitlesOk returns a tuple with the TranscoderSubtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderSubtitles

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderSubtitles(v bool)`

SetTranscoderSubtitles sets TranscoderSubtitles field to given value.

### HasTranscoderSubtitles

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderSubtitles() bool`

HasTranscoderSubtitles returns a boolean if a field has been set.

### GetTranscoderVideo

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideo() bool`

GetTranscoderVideo returns the TranscoderVideo field if non-nil, zero value otherwise.

### GetTranscoderVideoOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoOk() (*bool, bool)`

GetTranscoderVideoOk returns a tuple with the TranscoderVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideo

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderVideo(v bool)`

SetTranscoderVideo sets TranscoderVideo field to given value.

### HasTranscoderVideo

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderVideo() bool`

HasTranscoderVideo returns a boolean if a field has been set.

### GetTranscoderVideoBitrates

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoBitrates() string`

GetTranscoderVideoBitrates returns the TranscoderVideoBitrates field if non-nil, zero value otherwise.

### GetTranscoderVideoBitratesOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoBitratesOk() (*string, bool)`

GetTranscoderVideoBitratesOk returns a tuple with the TranscoderVideoBitrates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoBitrates

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderVideoBitrates(v string)`

SetTranscoderVideoBitrates sets TranscoderVideoBitrates field to given value.

### HasTranscoderVideoBitrates

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderVideoBitrates() bool`

HasTranscoderVideoBitrates returns a boolean if a field has been set.

### GetTranscoderVideoQualities

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoQualities() string`

GetTranscoderVideoQualities returns the TranscoderVideoQualities field if non-nil, zero value otherwise.

### GetTranscoderVideoQualitiesOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoQualitiesOk() (*string, bool)`

GetTranscoderVideoQualitiesOk returns a tuple with the TranscoderVideoQualities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoQualities

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderVideoQualities(v string)`

SetTranscoderVideoQualities sets TranscoderVideoQualities field to given value.

### HasTranscoderVideoQualities

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderVideoQualities() bool`

HasTranscoderVideoQualities returns a boolean if a field has been set.

### GetTranscoderVideoResolutions

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoResolutions() string`

GetTranscoderVideoResolutions returns the TranscoderVideoResolutions field if non-nil, zero value otherwise.

### GetTranscoderVideoResolutionsOk

`func (o *RootServerInfoResponseMediaContainer) GetTranscoderVideoResolutionsOk() (*string, bool)`

GetTranscoderVideoResolutionsOk returns a tuple with the TranscoderVideoResolutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoResolutions

`func (o *RootServerInfoResponseMediaContainer) SetTranscoderVideoResolutions(v string)`

SetTranscoderVideoResolutions sets TranscoderVideoResolutions field to given value.

### HasTranscoderVideoResolutions

`func (o *RootServerInfoResponseMediaContainer) HasTranscoderVideoResolutions() bool`

HasTranscoderVideoResolutions returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *RootServerInfoResponseMediaContainer) GetUpdatedAt() int32`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *RootServerInfoResponseMediaContainer) GetUpdatedAtOk() (*int32, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *RootServerInfoResponseMediaContainer) SetUpdatedAt(v int32)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *RootServerInfoResponseMediaContainer) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *RootServerInfoResponseMediaContainer) GetUpdater() bool`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *RootServerInfoResponseMediaContainer) GetUpdaterOk() (*bool, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *RootServerInfoResponseMediaContainer) SetUpdater(v bool)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *RootServerInfoResponseMediaContainer) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *RootServerInfoResponseMediaContainer) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *RootServerInfoResponseMediaContainer) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *RootServerInfoResponseMediaContainer) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *RootServerInfoResponseMediaContainer) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVoiceSearch

`func (o *RootServerInfoResponseMediaContainer) GetVoiceSearch() bool`

GetVoiceSearch returns the VoiceSearch field if non-nil, zero value otherwise.

### GetVoiceSearchOk

`func (o *RootServerInfoResponseMediaContainer) GetVoiceSearchOk() (*bool, bool)`

GetVoiceSearchOk returns a tuple with the VoiceSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceSearch

`func (o *RootServerInfoResponseMediaContainer) SetVoiceSearch(v bool)`

SetVoiceSearch sets VoiceSearch field to given value.

### HasVoiceSearch

`func (o *RootServerInfoResponseMediaContainer) HasVoiceSearch() bool`

HasVoiceSearch returns a boolean if a field has been set.

### GetDirectory

`func (o *RootServerInfoResponseMediaContainer) GetDirectory() []Directory`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *RootServerInfoResponseMediaContainer) GetDirectoryOk() (*[]Directory, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *RootServerInfoResponseMediaContainer) SetDirectory(v []Directory)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *RootServerInfoResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


