# PmsServerConfiguration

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

## Methods

### NewPmsServerConfiguration

`func NewPmsServerConfiguration() *PmsServerConfiguration`

NewPmsServerConfiguration instantiates a new PmsServerConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPmsServerConfigurationWithDefaults

`func NewPmsServerConfigurationWithDefaults() *PmsServerConfiguration`

NewPmsServerConfigurationWithDefaults instantiates a new PmsServerConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *PmsServerConfiguration) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *PmsServerConfiguration) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *PmsServerConfiguration) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *PmsServerConfiguration) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *PmsServerConfiguration) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *PmsServerConfiguration) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *PmsServerConfiguration) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *PmsServerConfiguration) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *PmsServerConfiguration) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *PmsServerConfiguration) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *PmsServerConfiguration) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *PmsServerConfiguration) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *PmsServerConfiguration) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *PmsServerConfiguration) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *PmsServerConfiguration) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *PmsServerConfiguration) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowCameraUpload

`func (o *PmsServerConfiguration) GetAllowCameraUpload() bool`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *PmsServerConfiguration) GetAllowCameraUploadOk() (*bool, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *PmsServerConfiguration) SetAllowCameraUpload(v bool)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.

### HasAllowCameraUpload

`func (o *PmsServerConfiguration) HasAllowCameraUpload() bool`

HasAllowCameraUpload returns a boolean if a field has been set.

### GetAllowChannelAccess

`func (o *PmsServerConfiguration) GetAllowChannelAccess() bool`

GetAllowChannelAccess returns the AllowChannelAccess field if non-nil, zero value otherwise.

### GetAllowChannelAccessOk

`func (o *PmsServerConfiguration) GetAllowChannelAccessOk() (*bool, bool)`

GetAllowChannelAccessOk returns a tuple with the AllowChannelAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannelAccess

`func (o *PmsServerConfiguration) SetAllowChannelAccess(v bool)`

SetAllowChannelAccess sets AllowChannelAccess field to given value.

### HasAllowChannelAccess

`func (o *PmsServerConfiguration) HasAllowChannelAccess() bool`

HasAllowChannelAccess returns a boolean if a field has been set.

### GetAllowMediaDeletion

`func (o *PmsServerConfiguration) GetAllowMediaDeletion() bool`

GetAllowMediaDeletion returns the AllowMediaDeletion field if non-nil, zero value otherwise.

### GetAllowMediaDeletionOk

`func (o *PmsServerConfiguration) GetAllowMediaDeletionOk() (*bool, bool)`

GetAllowMediaDeletionOk returns a tuple with the AllowMediaDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMediaDeletion

`func (o *PmsServerConfiguration) SetAllowMediaDeletion(v bool)`

SetAllowMediaDeletion sets AllowMediaDeletion field to given value.

### HasAllowMediaDeletion

`func (o *PmsServerConfiguration) HasAllowMediaDeletion() bool`

HasAllowMediaDeletion returns a boolean if a field has been set.

### GetAllowSharing

`func (o *PmsServerConfiguration) GetAllowSharing() bool`

GetAllowSharing returns the AllowSharing field if non-nil, zero value otherwise.

### GetAllowSharingOk

`func (o *PmsServerConfiguration) GetAllowSharingOk() (*bool, bool)`

GetAllowSharingOk returns a tuple with the AllowSharing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSharing

`func (o *PmsServerConfiguration) SetAllowSharing(v bool)`

SetAllowSharing sets AllowSharing field to given value.

### HasAllowSharing

`func (o *PmsServerConfiguration) HasAllowSharing() bool`

HasAllowSharing returns a boolean if a field has been set.

### GetAllowSync

`func (o *PmsServerConfiguration) GetAllowSync() bool`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *PmsServerConfiguration) GetAllowSyncOk() (*bool, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *PmsServerConfiguration) SetAllowSync(v bool)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *PmsServerConfiguration) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetAllowTuners

`func (o *PmsServerConfiguration) GetAllowTuners() bool`

GetAllowTuners returns the AllowTuners field if non-nil, zero value otherwise.

### GetAllowTunersOk

`func (o *PmsServerConfiguration) GetAllowTunersOk() (*bool, bool)`

GetAllowTunersOk returns a tuple with the AllowTuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowTuners

`func (o *PmsServerConfiguration) SetAllowTuners(v bool)`

SetAllowTuners sets AllowTuners field to given value.

### HasAllowTuners

`func (o *PmsServerConfiguration) HasAllowTuners() bool`

HasAllowTuners returns a boolean if a field has been set.

### GetBackgroundProcessing

`func (o *PmsServerConfiguration) GetBackgroundProcessing() bool`

GetBackgroundProcessing returns the BackgroundProcessing field if non-nil, zero value otherwise.

### GetBackgroundProcessingOk

`func (o *PmsServerConfiguration) GetBackgroundProcessingOk() (*bool, bool)`

GetBackgroundProcessingOk returns a tuple with the BackgroundProcessing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundProcessing

`func (o *PmsServerConfiguration) SetBackgroundProcessing(v bool)`

SetBackgroundProcessing sets BackgroundProcessing field to given value.

### HasBackgroundProcessing

`func (o *PmsServerConfiguration) HasBackgroundProcessing() bool`

HasBackgroundProcessing returns a boolean if a field has been set.

### GetCertificate

`func (o *PmsServerConfiguration) GetCertificate() bool`

GetCertificate returns the Certificate field if non-nil, zero value otherwise.

### GetCertificateOk

`func (o *PmsServerConfiguration) GetCertificateOk() (*bool, bool)`

GetCertificateOk returns a tuple with the Certificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificate

`func (o *PmsServerConfiguration) SetCertificate(v bool)`

SetCertificate sets Certificate field to given value.

### HasCertificate

`func (o *PmsServerConfiguration) HasCertificate() bool`

HasCertificate returns a boolean if a field has been set.

### GetCompanionProxy

`func (o *PmsServerConfiguration) GetCompanionProxy() bool`

GetCompanionProxy returns the CompanionProxy field if non-nil, zero value otherwise.

### GetCompanionProxyOk

`func (o *PmsServerConfiguration) GetCompanionProxyOk() (*bool, bool)`

GetCompanionProxyOk returns a tuple with the CompanionProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanionProxy

`func (o *PmsServerConfiguration) SetCompanionProxy(v bool)`

SetCompanionProxy sets CompanionProxy field to given value.

### HasCompanionProxy

`func (o *PmsServerConfiguration) HasCompanionProxy() bool`

HasCompanionProxy returns a boolean if a field has been set.

### GetCountryCode

`func (o *PmsServerConfiguration) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *PmsServerConfiguration) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *PmsServerConfiguration) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *PmsServerConfiguration) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetDiagnostics

`func (o *PmsServerConfiguration) GetDiagnostics() string`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *PmsServerConfiguration) GetDiagnosticsOk() (*string, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *PmsServerConfiguration) SetDiagnostics(v string)`

SetDiagnostics sets Diagnostics field to given value.

### HasDiagnostics

`func (o *PmsServerConfiguration) HasDiagnostics() bool`

HasDiagnostics returns a boolean if a field has been set.

### GetEventStream

`func (o *PmsServerConfiguration) GetEventStream() bool`

GetEventStream returns the EventStream field if non-nil, zero value otherwise.

### GetEventStreamOk

`func (o *PmsServerConfiguration) GetEventStreamOk() (*bool, bool)`

GetEventStreamOk returns a tuple with the EventStream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventStream

`func (o *PmsServerConfiguration) SetEventStream(v bool)`

SetEventStream sets EventStream field to given value.

### HasEventStream

`func (o *PmsServerConfiguration) HasEventStream() bool`

HasEventStream returns a boolean if a field has been set.

### GetFriendlyName

`func (o *PmsServerConfiguration) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *PmsServerConfiguration) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *PmsServerConfiguration) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.

### HasFriendlyName

`func (o *PmsServerConfiguration) HasFriendlyName() bool`

HasFriendlyName returns a boolean if a field has been set.

### GetHubSearch

`func (o *PmsServerConfiguration) GetHubSearch() bool`

GetHubSearch returns the HubSearch field if non-nil, zero value otherwise.

### GetHubSearchOk

`func (o *PmsServerConfiguration) GetHubSearchOk() (*bool, bool)`

GetHubSearchOk returns a tuple with the HubSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubSearch

`func (o *PmsServerConfiguration) SetHubSearch(v bool)`

SetHubSearch sets HubSearch field to given value.

### HasHubSearch

`func (o *PmsServerConfiguration) HasHubSearch() bool`

HasHubSearch returns a boolean if a field has been set.

### GetItemClusters

`func (o *PmsServerConfiguration) GetItemClusters() bool`

GetItemClusters returns the ItemClusters field if non-nil, zero value otherwise.

### GetItemClustersOk

`func (o *PmsServerConfiguration) GetItemClustersOk() (*bool, bool)`

GetItemClustersOk returns a tuple with the ItemClusters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemClusters

`func (o *PmsServerConfiguration) SetItemClusters(v bool)`

SetItemClusters sets ItemClusters field to given value.

### HasItemClusters

`func (o *PmsServerConfiguration) HasItemClusters() bool`

HasItemClusters returns a boolean if a field has been set.

### GetLivetv

`func (o *PmsServerConfiguration) GetLivetv() int32`

GetLivetv returns the Livetv field if non-nil, zero value otherwise.

### GetLivetvOk

`func (o *PmsServerConfiguration) GetLivetvOk() (*int32, bool)`

GetLivetvOk returns a tuple with the Livetv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLivetv

`func (o *PmsServerConfiguration) SetLivetv(v int32)`

SetLivetv sets Livetv field to given value.

### HasLivetv

`func (o *PmsServerConfiguration) HasLivetv() bool`

HasLivetv returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *PmsServerConfiguration) GetMachineIdentifier() interface{}`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *PmsServerConfiguration) GetMachineIdentifierOk() (*interface{}, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *PmsServerConfiguration) SetMachineIdentifier(v interface{})`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *PmsServerConfiguration) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### SetMachineIdentifierNil

`func (o *PmsServerConfiguration) SetMachineIdentifierNil(b bool)`

 SetMachineIdentifierNil sets the value for MachineIdentifier to be an explicit nil

### UnsetMachineIdentifier
`func (o *PmsServerConfiguration) UnsetMachineIdentifier()`

UnsetMachineIdentifier ensures that no value is present for MachineIdentifier, not even an explicit nil
### GetMediaProviders

`func (o *PmsServerConfiguration) GetMediaProviders() bool`

GetMediaProviders returns the MediaProviders field if non-nil, zero value otherwise.

### GetMediaProvidersOk

`func (o *PmsServerConfiguration) GetMediaProvidersOk() (*bool, bool)`

GetMediaProvidersOk returns a tuple with the MediaProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaProviders

`func (o *PmsServerConfiguration) SetMediaProviders(v bool)`

SetMediaProviders sets MediaProviders field to given value.

### HasMediaProviders

`func (o *PmsServerConfiguration) HasMediaProviders() bool`

HasMediaProviders returns a boolean if a field has been set.

### GetMultiuser

`func (o *PmsServerConfiguration) GetMultiuser() bool`

GetMultiuser returns the Multiuser field if non-nil, zero value otherwise.

### GetMultiuserOk

`func (o *PmsServerConfiguration) GetMultiuserOk() (*bool, bool)`

GetMultiuserOk returns a tuple with the Multiuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiuser

`func (o *PmsServerConfiguration) SetMultiuser(v bool)`

SetMultiuser sets Multiuser field to given value.

### HasMultiuser

`func (o *PmsServerConfiguration) HasMultiuser() bool`

HasMultiuser returns a boolean if a field has been set.

### GetMusicAnalysis

`func (o *PmsServerConfiguration) GetMusicAnalysis() int32`

GetMusicAnalysis returns the MusicAnalysis field if non-nil, zero value otherwise.

### GetMusicAnalysisOk

`func (o *PmsServerConfiguration) GetMusicAnalysisOk() (*int32, bool)`

GetMusicAnalysisOk returns a tuple with the MusicAnalysis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysis

`func (o *PmsServerConfiguration) SetMusicAnalysis(v int32)`

SetMusicAnalysis sets MusicAnalysis field to given value.

### HasMusicAnalysis

`func (o *PmsServerConfiguration) HasMusicAnalysis() bool`

HasMusicAnalysis returns a boolean if a field has been set.

### GetMyPlex

`func (o *PmsServerConfiguration) GetMyPlex() bool`

GetMyPlex returns the MyPlex field if non-nil, zero value otherwise.

### GetMyPlexOk

`func (o *PmsServerConfiguration) GetMyPlexOk() (*bool, bool)`

GetMyPlexOk returns a tuple with the MyPlex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlex

`func (o *PmsServerConfiguration) SetMyPlex(v bool)`

SetMyPlex sets MyPlex field to given value.

### HasMyPlex

`func (o *PmsServerConfiguration) HasMyPlex() bool`

HasMyPlex returns a boolean if a field has been set.

### GetMyPlexMappingState

`func (o *PmsServerConfiguration) GetMyPlexMappingState() interface{}`

GetMyPlexMappingState returns the MyPlexMappingState field if non-nil, zero value otherwise.

### GetMyPlexMappingStateOk

`func (o *PmsServerConfiguration) GetMyPlexMappingStateOk() (*interface{}, bool)`

GetMyPlexMappingStateOk returns a tuple with the MyPlexMappingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexMappingState

`func (o *PmsServerConfiguration) SetMyPlexMappingState(v interface{})`

SetMyPlexMappingState sets MyPlexMappingState field to given value.

### HasMyPlexMappingState

`func (o *PmsServerConfiguration) HasMyPlexMappingState() bool`

HasMyPlexMappingState returns a boolean if a field has been set.

### SetMyPlexMappingStateNil

`func (o *PmsServerConfiguration) SetMyPlexMappingStateNil(b bool)`

 SetMyPlexMappingStateNil sets the value for MyPlexMappingState to be an explicit nil

### UnsetMyPlexMappingState
`func (o *PmsServerConfiguration) UnsetMyPlexMappingState()`

UnsetMyPlexMappingState ensures that no value is present for MyPlexMappingState, not even an explicit nil
### GetMyPlexSigninState

`func (o *PmsServerConfiguration) GetMyPlexSigninState() interface{}`

GetMyPlexSigninState returns the MyPlexSigninState field if non-nil, zero value otherwise.

### GetMyPlexSigninStateOk

`func (o *PmsServerConfiguration) GetMyPlexSigninStateOk() (*interface{}, bool)`

GetMyPlexSigninStateOk returns a tuple with the MyPlexSigninState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSigninState

`func (o *PmsServerConfiguration) SetMyPlexSigninState(v interface{})`

SetMyPlexSigninState sets MyPlexSigninState field to given value.

### HasMyPlexSigninState

`func (o *PmsServerConfiguration) HasMyPlexSigninState() bool`

HasMyPlexSigninState returns a boolean if a field has been set.

### SetMyPlexSigninStateNil

`func (o *PmsServerConfiguration) SetMyPlexSigninStateNil(b bool)`

 SetMyPlexSigninStateNil sets the value for MyPlexSigninState to be an explicit nil

### UnsetMyPlexSigninState
`func (o *PmsServerConfiguration) UnsetMyPlexSigninState()`

UnsetMyPlexSigninState ensures that no value is present for MyPlexSigninState, not even an explicit nil
### GetMyPlexSubscription

`func (o *PmsServerConfiguration) GetMyPlexSubscription() bool`

GetMyPlexSubscription returns the MyPlexSubscription field if non-nil, zero value otherwise.

### GetMyPlexSubscriptionOk

`func (o *PmsServerConfiguration) GetMyPlexSubscriptionOk() (*bool, bool)`

GetMyPlexSubscriptionOk returns a tuple with the MyPlexSubscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSubscription

`func (o *PmsServerConfiguration) SetMyPlexSubscription(v bool)`

SetMyPlexSubscription sets MyPlexSubscription field to given value.

### HasMyPlexSubscription

`func (o *PmsServerConfiguration) HasMyPlexSubscription() bool`

HasMyPlexSubscription returns a boolean if a field has been set.

### GetMyPlexUsername

`func (o *PmsServerConfiguration) GetMyPlexUsername() string`

GetMyPlexUsername returns the MyPlexUsername field if non-nil, zero value otherwise.

### GetMyPlexUsernameOk

`func (o *PmsServerConfiguration) GetMyPlexUsernameOk() (*string, bool)`

GetMyPlexUsernameOk returns a tuple with the MyPlexUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexUsername

`func (o *PmsServerConfiguration) SetMyPlexUsername(v string)`

SetMyPlexUsername sets MyPlexUsername field to given value.

### HasMyPlexUsername

`func (o *PmsServerConfiguration) HasMyPlexUsername() bool`

HasMyPlexUsername returns a boolean if a field has been set.

### GetOfflineTranscode

`func (o *PmsServerConfiguration) GetOfflineTranscode() int32`

GetOfflineTranscode returns the OfflineTranscode field if non-nil, zero value otherwise.

### GetOfflineTranscodeOk

`func (o *PmsServerConfiguration) GetOfflineTranscodeOk() (*int32, bool)`

GetOfflineTranscodeOk returns a tuple with the OfflineTranscode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfflineTranscode

`func (o *PmsServerConfiguration) SetOfflineTranscode(v int32)`

SetOfflineTranscode sets OfflineTranscode field to given value.

### HasOfflineTranscode

`func (o *PmsServerConfiguration) HasOfflineTranscode() bool`

HasOfflineTranscode returns a boolean if a field has been set.

### GetOwnerFeatures

`func (o *PmsServerConfiguration) GetOwnerFeatures() string`

GetOwnerFeatures returns the OwnerFeatures field if non-nil, zero value otherwise.

### GetOwnerFeaturesOk

`func (o *PmsServerConfiguration) GetOwnerFeaturesOk() (*string, bool)`

GetOwnerFeaturesOk returns a tuple with the OwnerFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerFeatures

`func (o *PmsServerConfiguration) SetOwnerFeatures(v string)`

SetOwnerFeatures sets OwnerFeatures field to given value.

### HasOwnerFeatures

`func (o *PmsServerConfiguration) HasOwnerFeatures() bool`

HasOwnerFeatures returns a boolean if a field has been set.

### GetPlatform

`func (o *PmsServerConfiguration) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PmsServerConfiguration) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PmsServerConfiguration) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *PmsServerConfiguration) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlatformVersion

`func (o *PmsServerConfiguration) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *PmsServerConfiguration) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *PmsServerConfiguration) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *PmsServerConfiguration) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### GetPluginHost

`func (o *PmsServerConfiguration) GetPluginHost() bool`

GetPluginHost returns the PluginHost field if non-nil, zero value otherwise.

### GetPluginHostOk

`func (o *PmsServerConfiguration) GetPluginHostOk() (*bool, bool)`

GetPluginHostOk returns a tuple with the PluginHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginHost

`func (o *PmsServerConfiguration) SetPluginHost(v bool)`

SetPluginHost sets PluginHost field to given value.

### HasPluginHost

`func (o *PmsServerConfiguration) HasPluginHost() bool`

HasPluginHost returns a boolean if a field has been set.

### GetPushNotifications

`func (o *PmsServerConfiguration) GetPushNotifications() bool`

GetPushNotifications returns the PushNotifications field if non-nil, zero value otherwise.

### GetPushNotificationsOk

`func (o *PmsServerConfiguration) GetPushNotificationsOk() (*bool, bool)`

GetPushNotificationsOk returns a tuple with the PushNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushNotifications

`func (o *PmsServerConfiguration) SetPushNotifications(v bool)`

SetPushNotifications sets PushNotifications field to given value.

### HasPushNotifications

`func (o *PmsServerConfiguration) HasPushNotifications() bool`

HasPushNotifications returns a boolean if a field has been set.

### GetReadOnlyLibraries

`func (o *PmsServerConfiguration) GetReadOnlyLibraries() bool`

GetReadOnlyLibraries returns the ReadOnlyLibraries field if non-nil, zero value otherwise.

### GetReadOnlyLibrariesOk

`func (o *PmsServerConfiguration) GetReadOnlyLibrariesOk() (*bool, bool)`

GetReadOnlyLibrariesOk returns a tuple with the ReadOnlyLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadOnlyLibraries

`func (o *PmsServerConfiguration) SetReadOnlyLibraries(v bool)`

SetReadOnlyLibraries sets ReadOnlyLibraries field to given value.

### HasReadOnlyLibraries

`func (o *PmsServerConfiguration) HasReadOnlyLibraries() bool`

HasReadOnlyLibraries returns a boolean if a field has been set.

### GetStreamDisplayTitleIncludesFormat

`func (o *PmsServerConfiguration) GetStreamDisplayTitleIncludesFormat() bool`

GetStreamDisplayTitleIncludesFormat returns the StreamDisplayTitleIncludesFormat field if non-nil, zero value otherwise.

### GetStreamDisplayTitleIncludesFormatOk

`func (o *PmsServerConfiguration) GetStreamDisplayTitleIncludesFormatOk() (*bool, bool)`

GetStreamDisplayTitleIncludesFormatOk returns a tuple with the StreamDisplayTitleIncludesFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamDisplayTitleIncludesFormat

`func (o *PmsServerConfiguration) SetStreamDisplayTitleIncludesFormat(v bool)`

SetStreamDisplayTitleIncludesFormat sets StreamDisplayTitleIncludesFormat field to given value.

### HasStreamDisplayTitleIncludesFormat

`func (o *PmsServerConfiguration) HasStreamDisplayTitleIncludesFormat() bool`

HasStreamDisplayTitleIncludesFormat returns a boolean if a field has been set.

### GetStreamingBrainABRVersion

`func (o *PmsServerConfiguration) GetStreamingBrainABRVersion() int32`

GetStreamingBrainABRVersion returns the StreamingBrainABRVersion field if non-nil, zero value otherwise.

### GetStreamingBrainABRVersionOk

`func (o *PmsServerConfiguration) GetStreamingBrainABRVersionOk() (*int32, bool)`

GetStreamingBrainABRVersionOk returns a tuple with the StreamingBrainABRVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainABRVersion

`func (o *PmsServerConfiguration) SetStreamingBrainABRVersion(v int32)`

SetStreamingBrainABRVersion sets StreamingBrainABRVersion field to given value.

### HasStreamingBrainABRVersion

`func (o *PmsServerConfiguration) HasStreamingBrainABRVersion() bool`

HasStreamingBrainABRVersion returns a boolean if a field has been set.

### GetStreamingBrainVersion

`func (o *PmsServerConfiguration) GetStreamingBrainVersion() int32`

GetStreamingBrainVersion returns the StreamingBrainVersion field if non-nil, zero value otherwise.

### GetStreamingBrainVersionOk

`func (o *PmsServerConfiguration) GetStreamingBrainVersionOk() (*int32, bool)`

GetStreamingBrainVersionOk returns a tuple with the StreamingBrainVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainVersion

`func (o *PmsServerConfiguration) SetStreamingBrainVersion(v int32)`

SetStreamingBrainVersion sets StreamingBrainVersion field to given value.

### HasStreamingBrainVersion

`func (o *PmsServerConfiguration) HasStreamingBrainVersion() bool`

HasStreamingBrainVersion returns a boolean if a field has been set.

### GetSync

`func (o *PmsServerConfiguration) GetSync() bool`

GetSync returns the Sync field if non-nil, zero value otherwise.

### GetSyncOk

`func (o *PmsServerConfiguration) GetSyncOk() (*bool, bool)`

GetSyncOk returns a tuple with the Sync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSync

`func (o *PmsServerConfiguration) SetSync(v bool)`

SetSync sets Sync field to given value.

### HasSync

`func (o *PmsServerConfiguration) HasSync() bool`

HasSync returns a boolean if a field has been set.

### GetTranscoderActiveVideoSessions

`func (o *PmsServerConfiguration) GetTranscoderActiveVideoSessions() int32`

GetTranscoderActiveVideoSessions returns the TranscoderActiveVideoSessions field if non-nil, zero value otherwise.

### GetTranscoderActiveVideoSessionsOk

`func (o *PmsServerConfiguration) GetTranscoderActiveVideoSessionsOk() (*int32, bool)`

GetTranscoderActiveVideoSessionsOk returns a tuple with the TranscoderActiveVideoSessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderActiveVideoSessions

`func (o *PmsServerConfiguration) SetTranscoderActiveVideoSessions(v int32)`

SetTranscoderActiveVideoSessions sets TranscoderActiveVideoSessions field to given value.

### HasTranscoderActiveVideoSessions

`func (o *PmsServerConfiguration) HasTranscoderActiveVideoSessions() bool`

HasTranscoderActiveVideoSessions returns a boolean if a field has been set.

### GetTranscoderAudio

`func (o *PmsServerConfiguration) GetTranscoderAudio() bool`

GetTranscoderAudio returns the TranscoderAudio field if non-nil, zero value otherwise.

### GetTranscoderAudioOk

`func (o *PmsServerConfiguration) GetTranscoderAudioOk() (*bool, bool)`

GetTranscoderAudioOk returns a tuple with the TranscoderAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderAudio

`func (o *PmsServerConfiguration) SetTranscoderAudio(v bool)`

SetTranscoderAudio sets TranscoderAudio field to given value.

### HasTranscoderAudio

`func (o *PmsServerConfiguration) HasTranscoderAudio() bool`

HasTranscoderAudio returns a boolean if a field has been set.

### GetTranscoderLyrics

`func (o *PmsServerConfiguration) GetTranscoderLyrics() bool`

GetTranscoderLyrics returns the TranscoderLyrics field if non-nil, zero value otherwise.

### GetTranscoderLyricsOk

`func (o *PmsServerConfiguration) GetTranscoderLyricsOk() (*bool, bool)`

GetTranscoderLyricsOk returns a tuple with the TranscoderLyrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderLyrics

`func (o *PmsServerConfiguration) SetTranscoderLyrics(v bool)`

SetTranscoderLyrics sets TranscoderLyrics field to given value.

### HasTranscoderLyrics

`func (o *PmsServerConfiguration) HasTranscoderLyrics() bool`

HasTranscoderLyrics returns a boolean if a field has been set.

### GetTranscoderPhoto

`func (o *PmsServerConfiguration) GetTranscoderPhoto() bool`

GetTranscoderPhoto returns the TranscoderPhoto field if non-nil, zero value otherwise.

### GetTranscoderPhotoOk

`func (o *PmsServerConfiguration) GetTranscoderPhotoOk() (*bool, bool)`

GetTranscoderPhotoOk returns a tuple with the TranscoderPhoto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderPhoto

`func (o *PmsServerConfiguration) SetTranscoderPhoto(v bool)`

SetTranscoderPhoto sets TranscoderPhoto field to given value.

### HasTranscoderPhoto

`func (o *PmsServerConfiguration) HasTranscoderPhoto() bool`

HasTranscoderPhoto returns a boolean if a field has been set.

### GetTranscoderSubtitles

`func (o *PmsServerConfiguration) GetTranscoderSubtitles() bool`

GetTranscoderSubtitles returns the TranscoderSubtitles field if non-nil, zero value otherwise.

### GetTranscoderSubtitlesOk

`func (o *PmsServerConfiguration) GetTranscoderSubtitlesOk() (*bool, bool)`

GetTranscoderSubtitlesOk returns a tuple with the TranscoderSubtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderSubtitles

`func (o *PmsServerConfiguration) SetTranscoderSubtitles(v bool)`

SetTranscoderSubtitles sets TranscoderSubtitles field to given value.

### HasTranscoderSubtitles

`func (o *PmsServerConfiguration) HasTranscoderSubtitles() bool`

HasTranscoderSubtitles returns a boolean if a field has been set.

### GetTranscoderVideo

`func (o *PmsServerConfiguration) GetTranscoderVideo() bool`

GetTranscoderVideo returns the TranscoderVideo field if non-nil, zero value otherwise.

### GetTranscoderVideoOk

`func (o *PmsServerConfiguration) GetTranscoderVideoOk() (*bool, bool)`

GetTranscoderVideoOk returns a tuple with the TranscoderVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideo

`func (o *PmsServerConfiguration) SetTranscoderVideo(v bool)`

SetTranscoderVideo sets TranscoderVideo field to given value.

### HasTranscoderVideo

`func (o *PmsServerConfiguration) HasTranscoderVideo() bool`

HasTranscoderVideo returns a boolean if a field has been set.

### GetTranscoderVideoBitrates

`func (o *PmsServerConfiguration) GetTranscoderVideoBitrates() string`

GetTranscoderVideoBitrates returns the TranscoderVideoBitrates field if non-nil, zero value otherwise.

### GetTranscoderVideoBitratesOk

`func (o *PmsServerConfiguration) GetTranscoderVideoBitratesOk() (*string, bool)`

GetTranscoderVideoBitratesOk returns a tuple with the TranscoderVideoBitrates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoBitrates

`func (o *PmsServerConfiguration) SetTranscoderVideoBitrates(v string)`

SetTranscoderVideoBitrates sets TranscoderVideoBitrates field to given value.

### HasTranscoderVideoBitrates

`func (o *PmsServerConfiguration) HasTranscoderVideoBitrates() bool`

HasTranscoderVideoBitrates returns a boolean if a field has been set.

### GetTranscoderVideoQualities

`func (o *PmsServerConfiguration) GetTranscoderVideoQualities() string`

GetTranscoderVideoQualities returns the TranscoderVideoQualities field if non-nil, zero value otherwise.

### GetTranscoderVideoQualitiesOk

`func (o *PmsServerConfiguration) GetTranscoderVideoQualitiesOk() (*string, bool)`

GetTranscoderVideoQualitiesOk returns a tuple with the TranscoderVideoQualities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoQualities

`func (o *PmsServerConfiguration) SetTranscoderVideoQualities(v string)`

SetTranscoderVideoQualities sets TranscoderVideoQualities field to given value.

### HasTranscoderVideoQualities

`func (o *PmsServerConfiguration) HasTranscoderVideoQualities() bool`

HasTranscoderVideoQualities returns a boolean if a field has been set.

### GetTranscoderVideoResolutions

`func (o *PmsServerConfiguration) GetTranscoderVideoResolutions() string`

GetTranscoderVideoResolutions returns the TranscoderVideoResolutions field if non-nil, zero value otherwise.

### GetTranscoderVideoResolutionsOk

`func (o *PmsServerConfiguration) GetTranscoderVideoResolutionsOk() (*string, bool)`

GetTranscoderVideoResolutionsOk returns a tuple with the TranscoderVideoResolutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoResolutions

`func (o *PmsServerConfiguration) SetTranscoderVideoResolutions(v string)`

SetTranscoderVideoResolutions sets TranscoderVideoResolutions field to given value.

### HasTranscoderVideoResolutions

`func (o *PmsServerConfiguration) HasTranscoderVideoResolutions() bool`

HasTranscoderVideoResolutions returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *PmsServerConfiguration) GetUpdatedAt() int32`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *PmsServerConfiguration) GetUpdatedAtOk() (*int32, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *PmsServerConfiguration) SetUpdatedAt(v int32)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *PmsServerConfiguration) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *PmsServerConfiguration) GetUpdater() bool`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *PmsServerConfiguration) GetUpdaterOk() (*bool, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *PmsServerConfiguration) SetUpdater(v bool)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *PmsServerConfiguration) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *PmsServerConfiguration) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *PmsServerConfiguration) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *PmsServerConfiguration) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *PmsServerConfiguration) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVoiceSearch

`func (o *PmsServerConfiguration) GetVoiceSearch() bool`

GetVoiceSearch returns the VoiceSearch field if non-nil, zero value otherwise.

### GetVoiceSearchOk

`func (o *PmsServerConfiguration) GetVoiceSearchOk() (*bool, bool)`

GetVoiceSearchOk returns a tuple with the VoiceSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceSearch

`func (o *PmsServerConfiguration) SetVoiceSearch(v bool)`

SetVoiceSearch sets VoiceSearch field to given value.

### HasVoiceSearch

`func (o *PmsServerConfiguration) HasVoiceSearch() bool`

HasVoiceSearch returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


