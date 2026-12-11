# TimelineReportResponseMediaContainer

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
**Bandwidths** | Pointer to [**TimelineBandwidths**](TimelineBandwidths.md) | A list of media times and bandwidths when trascoding is using with auto adjustment of bandwidth | [optional] 
**PlayQueueID** | Pointer to **int32** | The play queue ID when playback originates from a queue. | [optional] 
**TerminationCode** | Pointer to **int32** | A code describing why the session was terminated by the server. | [optional] 
**TerminationText** | Pointer to **string** | A user friendly and localized text describing why the session was terminated by the server. | [optional] 

## Methods

### NewTimelineReportResponseMediaContainer

`func NewTimelineReportResponseMediaContainer() *TimelineReportResponseMediaContainer`

NewTimelineReportResponseMediaContainer instantiates a new TimelineReportResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimelineReportResponseMediaContainerWithDefaults

`func NewTimelineReportResponseMediaContainerWithDefaults() *TimelineReportResponseMediaContainer`

NewTimelineReportResponseMediaContainerWithDefaults instantiates a new TimelineReportResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *TimelineReportResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *TimelineReportResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *TimelineReportResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *TimelineReportResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *TimelineReportResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *TimelineReportResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *TimelineReportResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *TimelineReportResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *TimelineReportResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *TimelineReportResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *TimelineReportResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *TimelineReportResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *TimelineReportResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *TimelineReportResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *TimelineReportResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *TimelineReportResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowCameraUpload

`func (o *TimelineReportResponseMediaContainer) GetAllowCameraUpload() bool`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *TimelineReportResponseMediaContainer) GetAllowCameraUploadOk() (*bool, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *TimelineReportResponseMediaContainer) SetAllowCameraUpload(v bool)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.

### HasAllowCameraUpload

`func (o *TimelineReportResponseMediaContainer) HasAllowCameraUpload() bool`

HasAllowCameraUpload returns a boolean if a field has been set.

### GetAllowChannelAccess

`func (o *TimelineReportResponseMediaContainer) GetAllowChannelAccess() bool`

GetAllowChannelAccess returns the AllowChannelAccess field if non-nil, zero value otherwise.

### GetAllowChannelAccessOk

`func (o *TimelineReportResponseMediaContainer) GetAllowChannelAccessOk() (*bool, bool)`

GetAllowChannelAccessOk returns a tuple with the AllowChannelAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannelAccess

`func (o *TimelineReportResponseMediaContainer) SetAllowChannelAccess(v bool)`

SetAllowChannelAccess sets AllowChannelAccess field to given value.

### HasAllowChannelAccess

`func (o *TimelineReportResponseMediaContainer) HasAllowChannelAccess() bool`

HasAllowChannelAccess returns a boolean if a field has been set.

### GetAllowMediaDeletion

`func (o *TimelineReportResponseMediaContainer) GetAllowMediaDeletion() bool`

GetAllowMediaDeletion returns the AllowMediaDeletion field if non-nil, zero value otherwise.

### GetAllowMediaDeletionOk

`func (o *TimelineReportResponseMediaContainer) GetAllowMediaDeletionOk() (*bool, bool)`

GetAllowMediaDeletionOk returns a tuple with the AllowMediaDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMediaDeletion

`func (o *TimelineReportResponseMediaContainer) SetAllowMediaDeletion(v bool)`

SetAllowMediaDeletion sets AllowMediaDeletion field to given value.

### HasAllowMediaDeletion

`func (o *TimelineReportResponseMediaContainer) HasAllowMediaDeletion() bool`

HasAllowMediaDeletion returns a boolean if a field has been set.

### GetAllowSharing

`func (o *TimelineReportResponseMediaContainer) GetAllowSharing() bool`

GetAllowSharing returns the AllowSharing field if non-nil, zero value otherwise.

### GetAllowSharingOk

`func (o *TimelineReportResponseMediaContainer) GetAllowSharingOk() (*bool, bool)`

GetAllowSharingOk returns a tuple with the AllowSharing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSharing

`func (o *TimelineReportResponseMediaContainer) SetAllowSharing(v bool)`

SetAllowSharing sets AllowSharing field to given value.

### HasAllowSharing

`func (o *TimelineReportResponseMediaContainer) HasAllowSharing() bool`

HasAllowSharing returns a boolean if a field has been set.

### GetAllowSync

`func (o *TimelineReportResponseMediaContainer) GetAllowSync() bool`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *TimelineReportResponseMediaContainer) GetAllowSyncOk() (*bool, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *TimelineReportResponseMediaContainer) SetAllowSync(v bool)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *TimelineReportResponseMediaContainer) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetAllowTuners

`func (o *TimelineReportResponseMediaContainer) GetAllowTuners() bool`

GetAllowTuners returns the AllowTuners field if non-nil, zero value otherwise.

### GetAllowTunersOk

`func (o *TimelineReportResponseMediaContainer) GetAllowTunersOk() (*bool, bool)`

GetAllowTunersOk returns a tuple with the AllowTuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowTuners

`func (o *TimelineReportResponseMediaContainer) SetAllowTuners(v bool)`

SetAllowTuners sets AllowTuners field to given value.

### HasAllowTuners

`func (o *TimelineReportResponseMediaContainer) HasAllowTuners() bool`

HasAllowTuners returns a boolean if a field has been set.

### GetBackgroundProcessing

`func (o *TimelineReportResponseMediaContainer) GetBackgroundProcessing() bool`

GetBackgroundProcessing returns the BackgroundProcessing field if non-nil, zero value otherwise.

### GetBackgroundProcessingOk

`func (o *TimelineReportResponseMediaContainer) GetBackgroundProcessingOk() (*bool, bool)`

GetBackgroundProcessingOk returns a tuple with the BackgroundProcessing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundProcessing

`func (o *TimelineReportResponseMediaContainer) SetBackgroundProcessing(v bool)`

SetBackgroundProcessing sets BackgroundProcessing field to given value.

### HasBackgroundProcessing

`func (o *TimelineReportResponseMediaContainer) HasBackgroundProcessing() bool`

HasBackgroundProcessing returns a boolean if a field has been set.

### GetCertificate

`func (o *TimelineReportResponseMediaContainer) GetCertificate() bool`

GetCertificate returns the Certificate field if non-nil, zero value otherwise.

### GetCertificateOk

`func (o *TimelineReportResponseMediaContainer) GetCertificateOk() (*bool, bool)`

GetCertificateOk returns a tuple with the Certificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificate

`func (o *TimelineReportResponseMediaContainer) SetCertificate(v bool)`

SetCertificate sets Certificate field to given value.

### HasCertificate

`func (o *TimelineReportResponseMediaContainer) HasCertificate() bool`

HasCertificate returns a boolean if a field has been set.

### GetCompanionProxy

`func (o *TimelineReportResponseMediaContainer) GetCompanionProxy() bool`

GetCompanionProxy returns the CompanionProxy field if non-nil, zero value otherwise.

### GetCompanionProxyOk

`func (o *TimelineReportResponseMediaContainer) GetCompanionProxyOk() (*bool, bool)`

GetCompanionProxyOk returns a tuple with the CompanionProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanionProxy

`func (o *TimelineReportResponseMediaContainer) SetCompanionProxy(v bool)`

SetCompanionProxy sets CompanionProxy field to given value.

### HasCompanionProxy

`func (o *TimelineReportResponseMediaContainer) HasCompanionProxy() bool`

HasCompanionProxy returns a boolean if a field has been set.

### GetCountryCode

`func (o *TimelineReportResponseMediaContainer) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *TimelineReportResponseMediaContainer) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *TimelineReportResponseMediaContainer) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *TimelineReportResponseMediaContainer) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetDiagnostics

`func (o *TimelineReportResponseMediaContainer) GetDiagnostics() string`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *TimelineReportResponseMediaContainer) GetDiagnosticsOk() (*string, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *TimelineReportResponseMediaContainer) SetDiagnostics(v string)`

SetDiagnostics sets Diagnostics field to given value.

### HasDiagnostics

`func (o *TimelineReportResponseMediaContainer) HasDiagnostics() bool`

HasDiagnostics returns a boolean if a field has been set.

### GetEventStream

`func (o *TimelineReportResponseMediaContainer) GetEventStream() bool`

GetEventStream returns the EventStream field if non-nil, zero value otherwise.

### GetEventStreamOk

`func (o *TimelineReportResponseMediaContainer) GetEventStreamOk() (*bool, bool)`

GetEventStreamOk returns a tuple with the EventStream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventStream

`func (o *TimelineReportResponseMediaContainer) SetEventStream(v bool)`

SetEventStream sets EventStream field to given value.

### HasEventStream

`func (o *TimelineReportResponseMediaContainer) HasEventStream() bool`

HasEventStream returns a boolean if a field has been set.

### GetFriendlyName

`func (o *TimelineReportResponseMediaContainer) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *TimelineReportResponseMediaContainer) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *TimelineReportResponseMediaContainer) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.

### HasFriendlyName

`func (o *TimelineReportResponseMediaContainer) HasFriendlyName() bool`

HasFriendlyName returns a boolean if a field has been set.

### GetHubSearch

`func (o *TimelineReportResponseMediaContainer) GetHubSearch() bool`

GetHubSearch returns the HubSearch field if non-nil, zero value otherwise.

### GetHubSearchOk

`func (o *TimelineReportResponseMediaContainer) GetHubSearchOk() (*bool, bool)`

GetHubSearchOk returns a tuple with the HubSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubSearch

`func (o *TimelineReportResponseMediaContainer) SetHubSearch(v bool)`

SetHubSearch sets HubSearch field to given value.

### HasHubSearch

`func (o *TimelineReportResponseMediaContainer) HasHubSearch() bool`

HasHubSearch returns a boolean if a field has been set.

### GetItemClusters

`func (o *TimelineReportResponseMediaContainer) GetItemClusters() bool`

GetItemClusters returns the ItemClusters field if non-nil, zero value otherwise.

### GetItemClustersOk

`func (o *TimelineReportResponseMediaContainer) GetItemClustersOk() (*bool, bool)`

GetItemClustersOk returns a tuple with the ItemClusters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemClusters

`func (o *TimelineReportResponseMediaContainer) SetItemClusters(v bool)`

SetItemClusters sets ItemClusters field to given value.

### HasItemClusters

`func (o *TimelineReportResponseMediaContainer) HasItemClusters() bool`

HasItemClusters returns a boolean if a field has been set.

### GetLivetv

`func (o *TimelineReportResponseMediaContainer) GetLivetv() int32`

GetLivetv returns the Livetv field if non-nil, zero value otherwise.

### GetLivetvOk

`func (o *TimelineReportResponseMediaContainer) GetLivetvOk() (*int32, bool)`

GetLivetvOk returns a tuple with the Livetv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLivetv

`func (o *TimelineReportResponseMediaContainer) SetLivetv(v int32)`

SetLivetv sets Livetv field to given value.

### HasLivetv

`func (o *TimelineReportResponseMediaContainer) HasLivetv() bool`

HasLivetv returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *TimelineReportResponseMediaContainer) GetMachineIdentifier() interface{}`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *TimelineReportResponseMediaContainer) GetMachineIdentifierOk() (*interface{}, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *TimelineReportResponseMediaContainer) SetMachineIdentifier(v interface{})`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *TimelineReportResponseMediaContainer) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### SetMachineIdentifierNil

`func (o *TimelineReportResponseMediaContainer) SetMachineIdentifierNil(b bool)`

 SetMachineIdentifierNil sets the value for MachineIdentifier to be an explicit nil

### UnsetMachineIdentifier
`func (o *TimelineReportResponseMediaContainer) UnsetMachineIdentifier()`

UnsetMachineIdentifier ensures that no value is present for MachineIdentifier, not even an explicit nil
### GetMediaProviders

`func (o *TimelineReportResponseMediaContainer) GetMediaProviders() bool`

GetMediaProviders returns the MediaProviders field if non-nil, zero value otherwise.

### GetMediaProvidersOk

`func (o *TimelineReportResponseMediaContainer) GetMediaProvidersOk() (*bool, bool)`

GetMediaProvidersOk returns a tuple with the MediaProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaProviders

`func (o *TimelineReportResponseMediaContainer) SetMediaProviders(v bool)`

SetMediaProviders sets MediaProviders field to given value.

### HasMediaProviders

`func (o *TimelineReportResponseMediaContainer) HasMediaProviders() bool`

HasMediaProviders returns a boolean if a field has been set.

### GetMultiuser

`func (o *TimelineReportResponseMediaContainer) GetMultiuser() bool`

GetMultiuser returns the Multiuser field if non-nil, zero value otherwise.

### GetMultiuserOk

`func (o *TimelineReportResponseMediaContainer) GetMultiuserOk() (*bool, bool)`

GetMultiuserOk returns a tuple with the Multiuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiuser

`func (o *TimelineReportResponseMediaContainer) SetMultiuser(v bool)`

SetMultiuser sets Multiuser field to given value.

### HasMultiuser

`func (o *TimelineReportResponseMediaContainer) HasMultiuser() bool`

HasMultiuser returns a boolean if a field has been set.

### GetMusicAnalysis

`func (o *TimelineReportResponseMediaContainer) GetMusicAnalysis() int32`

GetMusicAnalysis returns the MusicAnalysis field if non-nil, zero value otherwise.

### GetMusicAnalysisOk

`func (o *TimelineReportResponseMediaContainer) GetMusicAnalysisOk() (*int32, bool)`

GetMusicAnalysisOk returns a tuple with the MusicAnalysis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysis

`func (o *TimelineReportResponseMediaContainer) SetMusicAnalysis(v int32)`

SetMusicAnalysis sets MusicAnalysis field to given value.

### HasMusicAnalysis

`func (o *TimelineReportResponseMediaContainer) HasMusicAnalysis() bool`

HasMusicAnalysis returns a boolean if a field has been set.

### GetMyPlex

`func (o *TimelineReportResponseMediaContainer) GetMyPlex() bool`

GetMyPlex returns the MyPlex field if non-nil, zero value otherwise.

### GetMyPlexOk

`func (o *TimelineReportResponseMediaContainer) GetMyPlexOk() (*bool, bool)`

GetMyPlexOk returns a tuple with the MyPlex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlex

`func (o *TimelineReportResponseMediaContainer) SetMyPlex(v bool)`

SetMyPlex sets MyPlex field to given value.

### HasMyPlex

`func (o *TimelineReportResponseMediaContainer) HasMyPlex() bool`

HasMyPlex returns a boolean if a field has been set.

### GetMyPlexMappingState

`func (o *TimelineReportResponseMediaContainer) GetMyPlexMappingState() interface{}`

GetMyPlexMappingState returns the MyPlexMappingState field if non-nil, zero value otherwise.

### GetMyPlexMappingStateOk

`func (o *TimelineReportResponseMediaContainer) GetMyPlexMappingStateOk() (*interface{}, bool)`

GetMyPlexMappingStateOk returns a tuple with the MyPlexMappingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexMappingState

`func (o *TimelineReportResponseMediaContainer) SetMyPlexMappingState(v interface{})`

SetMyPlexMappingState sets MyPlexMappingState field to given value.

### HasMyPlexMappingState

`func (o *TimelineReportResponseMediaContainer) HasMyPlexMappingState() bool`

HasMyPlexMappingState returns a boolean if a field has been set.

### SetMyPlexMappingStateNil

`func (o *TimelineReportResponseMediaContainer) SetMyPlexMappingStateNil(b bool)`

 SetMyPlexMappingStateNil sets the value for MyPlexMappingState to be an explicit nil

### UnsetMyPlexMappingState
`func (o *TimelineReportResponseMediaContainer) UnsetMyPlexMappingState()`

UnsetMyPlexMappingState ensures that no value is present for MyPlexMappingState, not even an explicit nil
### GetMyPlexSigninState

`func (o *TimelineReportResponseMediaContainer) GetMyPlexSigninState() interface{}`

GetMyPlexSigninState returns the MyPlexSigninState field if non-nil, zero value otherwise.

### GetMyPlexSigninStateOk

`func (o *TimelineReportResponseMediaContainer) GetMyPlexSigninStateOk() (*interface{}, bool)`

GetMyPlexSigninStateOk returns a tuple with the MyPlexSigninState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSigninState

`func (o *TimelineReportResponseMediaContainer) SetMyPlexSigninState(v interface{})`

SetMyPlexSigninState sets MyPlexSigninState field to given value.

### HasMyPlexSigninState

`func (o *TimelineReportResponseMediaContainer) HasMyPlexSigninState() bool`

HasMyPlexSigninState returns a boolean if a field has been set.

### SetMyPlexSigninStateNil

`func (o *TimelineReportResponseMediaContainer) SetMyPlexSigninStateNil(b bool)`

 SetMyPlexSigninStateNil sets the value for MyPlexSigninState to be an explicit nil

### UnsetMyPlexSigninState
`func (o *TimelineReportResponseMediaContainer) UnsetMyPlexSigninState()`

UnsetMyPlexSigninState ensures that no value is present for MyPlexSigninState, not even an explicit nil
### GetMyPlexSubscription

`func (o *TimelineReportResponseMediaContainer) GetMyPlexSubscription() bool`

GetMyPlexSubscription returns the MyPlexSubscription field if non-nil, zero value otherwise.

### GetMyPlexSubscriptionOk

`func (o *TimelineReportResponseMediaContainer) GetMyPlexSubscriptionOk() (*bool, bool)`

GetMyPlexSubscriptionOk returns a tuple with the MyPlexSubscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSubscription

`func (o *TimelineReportResponseMediaContainer) SetMyPlexSubscription(v bool)`

SetMyPlexSubscription sets MyPlexSubscription field to given value.

### HasMyPlexSubscription

`func (o *TimelineReportResponseMediaContainer) HasMyPlexSubscription() bool`

HasMyPlexSubscription returns a boolean if a field has been set.

### GetMyPlexUsername

`func (o *TimelineReportResponseMediaContainer) GetMyPlexUsername() string`

GetMyPlexUsername returns the MyPlexUsername field if non-nil, zero value otherwise.

### GetMyPlexUsernameOk

`func (o *TimelineReportResponseMediaContainer) GetMyPlexUsernameOk() (*string, bool)`

GetMyPlexUsernameOk returns a tuple with the MyPlexUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexUsername

`func (o *TimelineReportResponseMediaContainer) SetMyPlexUsername(v string)`

SetMyPlexUsername sets MyPlexUsername field to given value.

### HasMyPlexUsername

`func (o *TimelineReportResponseMediaContainer) HasMyPlexUsername() bool`

HasMyPlexUsername returns a boolean if a field has been set.

### GetOfflineTranscode

`func (o *TimelineReportResponseMediaContainer) GetOfflineTranscode() int32`

GetOfflineTranscode returns the OfflineTranscode field if non-nil, zero value otherwise.

### GetOfflineTranscodeOk

`func (o *TimelineReportResponseMediaContainer) GetOfflineTranscodeOk() (*int32, bool)`

GetOfflineTranscodeOk returns a tuple with the OfflineTranscode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfflineTranscode

`func (o *TimelineReportResponseMediaContainer) SetOfflineTranscode(v int32)`

SetOfflineTranscode sets OfflineTranscode field to given value.

### HasOfflineTranscode

`func (o *TimelineReportResponseMediaContainer) HasOfflineTranscode() bool`

HasOfflineTranscode returns a boolean if a field has been set.

### GetOwnerFeatures

`func (o *TimelineReportResponseMediaContainer) GetOwnerFeatures() string`

GetOwnerFeatures returns the OwnerFeatures field if non-nil, zero value otherwise.

### GetOwnerFeaturesOk

`func (o *TimelineReportResponseMediaContainer) GetOwnerFeaturesOk() (*string, bool)`

GetOwnerFeaturesOk returns a tuple with the OwnerFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerFeatures

`func (o *TimelineReportResponseMediaContainer) SetOwnerFeatures(v string)`

SetOwnerFeatures sets OwnerFeatures field to given value.

### HasOwnerFeatures

`func (o *TimelineReportResponseMediaContainer) HasOwnerFeatures() bool`

HasOwnerFeatures returns a boolean if a field has been set.

### GetPlatform

`func (o *TimelineReportResponseMediaContainer) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *TimelineReportResponseMediaContainer) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *TimelineReportResponseMediaContainer) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *TimelineReportResponseMediaContainer) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlatformVersion

`func (o *TimelineReportResponseMediaContainer) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *TimelineReportResponseMediaContainer) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *TimelineReportResponseMediaContainer) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *TimelineReportResponseMediaContainer) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### GetPluginHost

`func (o *TimelineReportResponseMediaContainer) GetPluginHost() bool`

GetPluginHost returns the PluginHost field if non-nil, zero value otherwise.

### GetPluginHostOk

`func (o *TimelineReportResponseMediaContainer) GetPluginHostOk() (*bool, bool)`

GetPluginHostOk returns a tuple with the PluginHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginHost

`func (o *TimelineReportResponseMediaContainer) SetPluginHost(v bool)`

SetPluginHost sets PluginHost field to given value.

### HasPluginHost

`func (o *TimelineReportResponseMediaContainer) HasPluginHost() bool`

HasPluginHost returns a boolean if a field has been set.

### GetPushNotifications

`func (o *TimelineReportResponseMediaContainer) GetPushNotifications() bool`

GetPushNotifications returns the PushNotifications field if non-nil, zero value otherwise.

### GetPushNotificationsOk

`func (o *TimelineReportResponseMediaContainer) GetPushNotificationsOk() (*bool, bool)`

GetPushNotificationsOk returns a tuple with the PushNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushNotifications

`func (o *TimelineReportResponseMediaContainer) SetPushNotifications(v bool)`

SetPushNotifications sets PushNotifications field to given value.

### HasPushNotifications

`func (o *TimelineReportResponseMediaContainer) HasPushNotifications() bool`

HasPushNotifications returns a boolean if a field has been set.

### GetReadOnlyLibraries

`func (o *TimelineReportResponseMediaContainer) GetReadOnlyLibraries() bool`

GetReadOnlyLibraries returns the ReadOnlyLibraries field if non-nil, zero value otherwise.

### GetReadOnlyLibrariesOk

`func (o *TimelineReportResponseMediaContainer) GetReadOnlyLibrariesOk() (*bool, bool)`

GetReadOnlyLibrariesOk returns a tuple with the ReadOnlyLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadOnlyLibraries

`func (o *TimelineReportResponseMediaContainer) SetReadOnlyLibraries(v bool)`

SetReadOnlyLibraries sets ReadOnlyLibraries field to given value.

### HasReadOnlyLibraries

`func (o *TimelineReportResponseMediaContainer) HasReadOnlyLibraries() bool`

HasReadOnlyLibraries returns a boolean if a field has been set.

### GetStreamDisplayTitleIncludesFormat

`func (o *TimelineReportResponseMediaContainer) GetStreamDisplayTitleIncludesFormat() bool`

GetStreamDisplayTitleIncludesFormat returns the StreamDisplayTitleIncludesFormat field if non-nil, zero value otherwise.

### GetStreamDisplayTitleIncludesFormatOk

`func (o *TimelineReportResponseMediaContainer) GetStreamDisplayTitleIncludesFormatOk() (*bool, bool)`

GetStreamDisplayTitleIncludesFormatOk returns a tuple with the StreamDisplayTitleIncludesFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamDisplayTitleIncludesFormat

`func (o *TimelineReportResponseMediaContainer) SetStreamDisplayTitleIncludesFormat(v bool)`

SetStreamDisplayTitleIncludesFormat sets StreamDisplayTitleIncludesFormat field to given value.

### HasStreamDisplayTitleIncludesFormat

`func (o *TimelineReportResponseMediaContainer) HasStreamDisplayTitleIncludesFormat() bool`

HasStreamDisplayTitleIncludesFormat returns a boolean if a field has been set.

### GetStreamingBrainABRVersion

`func (o *TimelineReportResponseMediaContainer) GetStreamingBrainABRVersion() int32`

GetStreamingBrainABRVersion returns the StreamingBrainABRVersion field if non-nil, zero value otherwise.

### GetStreamingBrainABRVersionOk

`func (o *TimelineReportResponseMediaContainer) GetStreamingBrainABRVersionOk() (*int32, bool)`

GetStreamingBrainABRVersionOk returns a tuple with the StreamingBrainABRVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainABRVersion

`func (o *TimelineReportResponseMediaContainer) SetStreamingBrainABRVersion(v int32)`

SetStreamingBrainABRVersion sets StreamingBrainABRVersion field to given value.

### HasStreamingBrainABRVersion

`func (o *TimelineReportResponseMediaContainer) HasStreamingBrainABRVersion() bool`

HasStreamingBrainABRVersion returns a boolean if a field has been set.

### GetStreamingBrainVersion

`func (o *TimelineReportResponseMediaContainer) GetStreamingBrainVersion() int32`

GetStreamingBrainVersion returns the StreamingBrainVersion field if non-nil, zero value otherwise.

### GetStreamingBrainVersionOk

`func (o *TimelineReportResponseMediaContainer) GetStreamingBrainVersionOk() (*int32, bool)`

GetStreamingBrainVersionOk returns a tuple with the StreamingBrainVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainVersion

`func (o *TimelineReportResponseMediaContainer) SetStreamingBrainVersion(v int32)`

SetStreamingBrainVersion sets StreamingBrainVersion field to given value.

### HasStreamingBrainVersion

`func (o *TimelineReportResponseMediaContainer) HasStreamingBrainVersion() bool`

HasStreamingBrainVersion returns a boolean if a field has been set.

### GetSync

`func (o *TimelineReportResponseMediaContainer) GetSync() bool`

GetSync returns the Sync field if non-nil, zero value otherwise.

### GetSyncOk

`func (o *TimelineReportResponseMediaContainer) GetSyncOk() (*bool, bool)`

GetSyncOk returns a tuple with the Sync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSync

`func (o *TimelineReportResponseMediaContainer) SetSync(v bool)`

SetSync sets Sync field to given value.

### HasSync

`func (o *TimelineReportResponseMediaContainer) HasSync() bool`

HasSync returns a boolean if a field has been set.

### GetTranscoderActiveVideoSessions

`func (o *TimelineReportResponseMediaContainer) GetTranscoderActiveVideoSessions() int32`

GetTranscoderActiveVideoSessions returns the TranscoderActiveVideoSessions field if non-nil, zero value otherwise.

### GetTranscoderActiveVideoSessionsOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderActiveVideoSessionsOk() (*int32, bool)`

GetTranscoderActiveVideoSessionsOk returns a tuple with the TranscoderActiveVideoSessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderActiveVideoSessions

`func (o *TimelineReportResponseMediaContainer) SetTranscoderActiveVideoSessions(v int32)`

SetTranscoderActiveVideoSessions sets TranscoderActiveVideoSessions field to given value.

### HasTranscoderActiveVideoSessions

`func (o *TimelineReportResponseMediaContainer) HasTranscoderActiveVideoSessions() bool`

HasTranscoderActiveVideoSessions returns a boolean if a field has been set.

### GetTranscoderAudio

`func (o *TimelineReportResponseMediaContainer) GetTranscoderAudio() bool`

GetTranscoderAudio returns the TranscoderAudio field if non-nil, zero value otherwise.

### GetTranscoderAudioOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderAudioOk() (*bool, bool)`

GetTranscoderAudioOk returns a tuple with the TranscoderAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderAudio

`func (o *TimelineReportResponseMediaContainer) SetTranscoderAudio(v bool)`

SetTranscoderAudio sets TranscoderAudio field to given value.

### HasTranscoderAudio

`func (o *TimelineReportResponseMediaContainer) HasTranscoderAudio() bool`

HasTranscoderAudio returns a boolean if a field has been set.

### GetTranscoderLyrics

`func (o *TimelineReportResponseMediaContainer) GetTranscoderLyrics() bool`

GetTranscoderLyrics returns the TranscoderLyrics field if non-nil, zero value otherwise.

### GetTranscoderLyricsOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderLyricsOk() (*bool, bool)`

GetTranscoderLyricsOk returns a tuple with the TranscoderLyrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderLyrics

`func (o *TimelineReportResponseMediaContainer) SetTranscoderLyrics(v bool)`

SetTranscoderLyrics sets TranscoderLyrics field to given value.

### HasTranscoderLyrics

`func (o *TimelineReportResponseMediaContainer) HasTranscoderLyrics() bool`

HasTranscoderLyrics returns a boolean if a field has been set.

### GetTranscoderPhoto

`func (o *TimelineReportResponseMediaContainer) GetTranscoderPhoto() bool`

GetTranscoderPhoto returns the TranscoderPhoto field if non-nil, zero value otherwise.

### GetTranscoderPhotoOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderPhotoOk() (*bool, bool)`

GetTranscoderPhotoOk returns a tuple with the TranscoderPhoto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderPhoto

`func (o *TimelineReportResponseMediaContainer) SetTranscoderPhoto(v bool)`

SetTranscoderPhoto sets TranscoderPhoto field to given value.

### HasTranscoderPhoto

`func (o *TimelineReportResponseMediaContainer) HasTranscoderPhoto() bool`

HasTranscoderPhoto returns a boolean if a field has been set.

### GetTranscoderSubtitles

`func (o *TimelineReportResponseMediaContainer) GetTranscoderSubtitles() bool`

GetTranscoderSubtitles returns the TranscoderSubtitles field if non-nil, zero value otherwise.

### GetTranscoderSubtitlesOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderSubtitlesOk() (*bool, bool)`

GetTranscoderSubtitlesOk returns a tuple with the TranscoderSubtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderSubtitles

`func (o *TimelineReportResponseMediaContainer) SetTranscoderSubtitles(v bool)`

SetTranscoderSubtitles sets TranscoderSubtitles field to given value.

### HasTranscoderSubtitles

`func (o *TimelineReportResponseMediaContainer) HasTranscoderSubtitles() bool`

HasTranscoderSubtitles returns a boolean if a field has been set.

### GetTranscoderVideo

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideo() bool`

GetTranscoderVideo returns the TranscoderVideo field if non-nil, zero value otherwise.

### GetTranscoderVideoOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoOk() (*bool, bool)`

GetTranscoderVideoOk returns a tuple with the TranscoderVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideo

`func (o *TimelineReportResponseMediaContainer) SetTranscoderVideo(v bool)`

SetTranscoderVideo sets TranscoderVideo field to given value.

### HasTranscoderVideo

`func (o *TimelineReportResponseMediaContainer) HasTranscoderVideo() bool`

HasTranscoderVideo returns a boolean if a field has been set.

### GetTranscoderVideoBitrates

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoBitrates() string`

GetTranscoderVideoBitrates returns the TranscoderVideoBitrates field if non-nil, zero value otherwise.

### GetTranscoderVideoBitratesOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoBitratesOk() (*string, bool)`

GetTranscoderVideoBitratesOk returns a tuple with the TranscoderVideoBitrates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoBitrates

`func (o *TimelineReportResponseMediaContainer) SetTranscoderVideoBitrates(v string)`

SetTranscoderVideoBitrates sets TranscoderVideoBitrates field to given value.

### HasTranscoderVideoBitrates

`func (o *TimelineReportResponseMediaContainer) HasTranscoderVideoBitrates() bool`

HasTranscoderVideoBitrates returns a boolean if a field has been set.

### GetTranscoderVideoQualities

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoQualities() string`

GetTranscoderVideoQualities returns the TranscoderVideoQualities field if non-nil, zero value otherwise.

### GetTranscoderVideoQualitiesOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoQualitiesOk() (*string, bool)`

GetTranscoderVideoQualitiesOk returns a tuple with the TranscoderVideoQualities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoQualities

`func (o *TimelineReportResponseMediaContainer) SetTranscoderVideoQualities(v string)`

SetTranscoderVideoQualities sets TranscoderVideoQualities field to given value.

### HasTranscoderVideoQualities

`func (o *TimelineReportResponseMediaContainer) HasTranscoderVideoQualities() bool`

HasTranscoderVideoQualities returns a boolean if a field has been set.

### GetTranscoderVideoResolutions

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoResolutions() string`

GetTranscoderVideoResolutions returns the TranscoderVideoResolutions field if non-nil, zero value otherwise.

### GetTranscoderVideoResolutionsOk

`func (o *TimelineReportResponseMediaContainer) GetTranscoderVideoResolutionsOk() (*string, bool)`

GetTranscoderVideoResolutionsOk returns a tuple with the TranscoderVideoResolutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoResolutions

`func (o *TimelineReportResponseMediaContainer) SetTranscoderVideoResolutions(v string)`

SetTranscoderVideoResolutions sets TranscoderVideoResolutions field to given value.

### HasTranscoderVideoResolutions

`func (o *TimelineReportResponseMediaContainer) HasTranscoderVideoResolutions() bool`

HasTranscoderVideoResolutions returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *TimelineReportResponseMediaContainer) GetUpdatedAt() int32`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *TimelineReportResponseMediaContainer) GetUpdatedAtOk() (*int32, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *TimelineReportResponseMediaContainer) SetUpdatedAt(v int32)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *TimelineReportResponseMediaContainer) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *TimelineReportResponseMediaContainer) GetUpdater() bool`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *TimelineReportResponseMediaContainer) GetUpdaterOk() (*bool, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *TimelineReportResponseMediaContainer) SetUpdater(v bool)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *TimelineReportResponseMediaContainer) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *TimelineReportResponseMediaContainer) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *TimelineReportResponseMediaContainer) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *TimelineReportResponseMediaContainer) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *TimelineReportResponseMediaContainer) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVoiceSearch

`func (o *TimelineReportResponseMediaContainer) GetVoiceSearch() bool`

GetVoiceSearch returns the VoiceSearch field if non-nil, zero value otherwise.

### GetVoiceSearchOk

`func (o *TimelineReportResponseMediaContainer) GetVoiceSearchOk() (*bool, bool)`

GetVoiceSearchOk returns a tuple with the VoiceSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceSearch

`func (o *TimelineReportResponseMediaContainer) SetVoiceSearch(v bool)`

SetVoiceSearch sets VoiceSearch field to given value.

### HasVoiceSearch

`func (o *TimelineReportResponseMediaContainer) HasVoiceSearch() bool`

HasVoiceSearch returns a boolean if a field has been set.

### GetBandwidths

`func (o *TimelineReportResponseMediaContainer) GetBandwidths() TimelineBandwidths`

GetBandwidths returns the Bandwidths field if non-nil, zero value otherwise.

### GetBandwidthsOk

`func (o *TimelineReportResponseMediaContainer) GetBandwidthsOk() (*TimelineBandwidths, bool)`

GetBandwidthsOk returns a tuple with the Bandwidths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidths

`func (o *TimelineReportResponseMediaContainer) SetBandwidths(v TimelineBandwidths)`

SetBandwidths sets Bandwidths field to given value.

### HasBandwidths

`func (o *TimelineReportResponseMediaContainer) HasBandwidths() bool`

HasBandwidths returns a boolean if a field has been set.

### GetPlayQueueID

`func (o *TimelineReportResponseMediaContainer) GetPlayQueueID() int32`

GetPlayQueueID returns the PlayQueueID field if non-nil, zero value otherwise.

### GetPlayQueueIDOk

`func (o *TimelineReportResponseMediaContainer) GetPlayQueueIDOk() (*int32, bool)`

GetPlayQueueIDOk returns a tuple with the PlayQueueID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayQueueID

`func (o *TimelineReportResponseMediaContainer) SetPlayQueueID(v int32)`

SetPlayQueueID sets PlayQueueID field to given value.

### HasPlayQueueID

`func (o *TimelineReportResponseMediaContainer) HasPlayQueueID() bool`

HasPlayQueueID returns a boolean if a field has been set.

### GetTerminationCode

`func (o *TimelineReportResponseMediaContainer) GetTerminationCode() int32`

GetTerminationCode returns the TerminationCode field if non-nil, zero value otherwise.

### GetTerminationCodeOk

`func (o *TimelineReportResponseMediaContainer) GetTerminationCodeOk() (*int32, bool)`

GetTerminationCodeOk returns a tuple with the TerminationCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerminationCode

`func (o *TimelineReportResponseMediaContainer) SetTerminationCode(v int32)`

SetTerminationCode sets TerminationCode field to given value.

### HasTerminationCode

`func (o *TimelineReportResponseMediaContainer) HasTerminationCode() bool`

HasTerminationCode returns a boolean if a field has been set.

### GetTerminationText

`func (o *TimelineReportResponseMediaContainer) GetTerminationText() string`

GetTerminationText returns the TerminationText field if non-nil, zero value otherwise.

### GetTerminationTextOk

`func (o *TimelineReportResponseMediaContainer) GetTerminationTextOk() (*string, bool)`

GetTerminationTextOk returns a tuple with the TerminationText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerminationText

`func (o *TimelineReportResponseMediaContainer) SetTerminationText(v string)`

SetTerminationText sets TerminationText field to given value.

### HasTerminationText

`func (o *TimelineReportResponseMediaContainer) HasTerminationText() bool`

HasTerminationText returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


