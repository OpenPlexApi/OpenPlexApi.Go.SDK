# SectionDirectorySummaryResponseMediaContainer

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
**Diagnostics** | Pointer to **[]string** | Comma-separated list of enabled diagnostics modules. | [optional] 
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
**OwnerFeatures** | Pointer to **[]string** | List of enabled owner features. | [optional] 
**Platform** | Pointer to **string** |  | [optional] 
**PlatformVersion** | Pointer to **string** |  | [optional] 
**PluginHost** | Pointer to **bool** |  | [optional] 
**PushNotifications** | Pointer to **bool** |  | [optional] 
**ReadOnlyLibraries** | Pointer to **bool** |  | [optional] 
**StreamingBrainABRVersion** | Pointer to **int32** |  | [optional] 
**StreamingBrainVersion** | Pointer to **int32** |  | [optional] 
**Sync** | Pointer to **bool** |  | [optional] 
**TranscoderActiveVideoSessions** | Pointer to **int32** |  | [optional] 
**TranscoderAudio** | Pointer to **bool** |  | [optional] 
**TranscoderLyrics** | Pointer to **bool** |  | [optional] 
**TranscoderPhoto** | Pointer to **bool** |  | [optional] 
**TranscoderSubtitles** | Pointer to **bool** |  | [optional] 
**TranscoderVideo** | Pointer to **bool** |  | [optional] 
**TranscoderVideoBitrates** | Pointer to **[]string** | List of supported transcoder video bitrates. | [optional] 
**TranscoderVideoQualities** | Pointer to **[]string** | List of supported transcoder video qualities. | [optional] 
**TranscoderVideoResolutions** | Pointer to **[]string** | List of supported transcoder video resolutions. | [optional] 
**UpdatedAt** | Pointer to **int32** |  | [optional] 
**Updater** | Pointer to **bool** |  | [optional] 
**Version** | Pointer to **string** |  | [optional] 
**VoiceSearch** | Pointer to **bool** |  | [optional] 
**Directory** | Pointer to [**[]SectionDirectorySummary**](SectionDirectorySummary.md) |  | [optional] 

## Methods

### NewSectionDirectorySummaryResponseMediaContainer

`func NewSectionDirectorySummaryResponseMediaContainer() *SectionDirectorySummaryResponseMediaContainer`

NewSectionDirectorySummaryResponseMediaContainer instantiates a new SectionDirectorySummaryResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSectionDirectorySummaryResponseMediaContainerWithDefaults

`func NewSectionDirectorySummaryResponseMediaContainerWithDefaults() *SectionDirectorySummaryResponseMediaContainer`

NewSectionDirectorySummaryResponseMediaContainerWithDefaults instantiates a new SectionDirectorySummaryResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *SectionDirectorySummaryResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *SectionDirectorySummaryResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *SectionDirectorySummaryResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *SectionDirectorySummaryResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *SectionDirectorySummaryResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *SectionDirectorySummaryResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *SectionDirectorySummaryResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *SectionDirectorySummaryResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *SectionDirectorySummaryResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowCameraUpload

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowCameraUpload() bool`

GetAllowCameraUpload returns the AllowCameraUpload field if non-nil, zero value otherwise.

### GetAllowCameraUploadOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowCameraUploadOk() (*bool, bool)`

GetAllowCameraUploadOk returns a tuple with the AllowCameraUpload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCameraUpload

`func (o *SectionDirectorySummaryResponseMediaContainer) SetAllowCameraUpload(v bool)`

SetAllowCameraUpload sets AllowCameraUpload field to given value.

### HasAllowCameraUpload

`func (o *SectionDirectorySummaryResponseMediaContainer) HasAllowCameraUpload() bool`

HasAllowCameraUpload returns a boolean if a field has been set.

### GetAllowChannelAccess

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowChannelAccess() bool`

GetAllowChannelAccess returns the AllowChannelAccess field if non-nil, zero value otherwise.

### GetAllowChannelAccessOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowChannelAccessOk() (*bool, bool)`

GetAllowChannelAccessOk returns a tuple with the AllowChannelAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowChannelAccess

`func (o *SectionDirectorySummaryResponseMediaContainer) SetAllowChannelAccess(v bool)`

SetAllowChannelAccess sets AllowChannelAccess field to given value.

### HasAllowChannelAccess

`func (o *SectionDirectorySummaryResponseMediaContainer) HasAllowChannelAccess() bool`

HasAllowChannelAccess returns a boolean if a field has been set.

### GetAllowMediaDeletion

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowMediaDeletion() bool`

GetAllowMediaDeletion returns the AllowMediaDeletion field if non-nil, zero value otherwise.

### GetAllowMediaDeletionOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowMediaDeletionOk() (*bool, bool)`

GetAllowMediaDeletionOk returns a tuple with the AllowMediaDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMediaDeletion

`func (o *SectionDirectorySummaryResponseMediaContainer) SetAllowMediaDeletion(v bool)`

SetAllowMediaDeletion sets AllowMediaDeletion field to given value.

### HasAllowMediaDeletion

`func (o *SectionDirectorySummaryResponseMediaContainer) HasAllowMediaDeletion() bool`

HasAllowMediaDeletion returns a boolean if a field has been set.

### GetAllowSharing

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowSharing() bool`

GetAllowSharing returns the AllowSharing field if non-nil, zero value otherwise.

### GetAllowSharingOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowSharingOk() (*bool, bool)`

GetAllowSharingOk returns a tuple with the AllowSharing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSharing

`func (o *SectionDirectorySummaryResponseMediaContainer) SetAllowSharing(v bool)`

SetAllowSharing sets AllowSharing field to given value.

### HasAllowSharing

`func (o *SectionDirectorySummaryResponseMediaContainer) HasAllowSharing() bool`

HasAllowSharing returns a boolean if a field has been set.

### GetAllowSync

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowSync() bool`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowSyncOk() (*bool, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *SectionDirectorySummaryResponseMediaContainer) SetAllowSync(v bool)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *SectionDirectorySummaryResponseMediaContainer) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetAllowTuners

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowTuners() bool`

GetAllowTuners returns the AllowTuners field if non-nil, zero value otherwise.

### GetAllowTunersOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetAllowTunersOk() (*bool, bool)`

GetAllowTunersOk returns a tuple with the AllowTuners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowTuners

`func (o *SectionDirectorySummaryResponseMediaContainer) SetAllowTuners(v bool)`

SetAllowTuners sets AllowTuners field to given value.

### HasAllowTuners

`func (o *SectionDirectorySummaryResponseMediaContainer) HasAllowTuners() bool`

HasAllowTuners returns a boolean if a field has been set.

### GetBackgroundProcessing

`func (o *SectionDirectorySummaryResponseMediaContainer) GetBackgroundProcessing() bool`

GetBackgroundProcessing returns the BackgroundProcessing field if non-nil, zero value otherwise.

### GetBackgroundProcessingOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetBackgroundProcessingOk() (*bool, bool)`

GetBackgroundProcessingOk returns a tuple with the BackgroundProcessing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundProcessing

`func (o *SectionDirectorySummaryResponseMediaContainer) SetBackgroundProcessing(v bool)`

SetBackgroundProcessing sets BackgroundProcessing field to given value.

### HasBackgroundProcessing

`func (o *SectionDirectorySummaryResponseMediaContainer) HasBackgroundProcessing() bool`

HasBackgroundProcessing returns a boolean if a field has been set.

### GetCertificate

`func (o *SectionDirectorySummaryResponseMediaContainer) GetCertificate() bool`

GetCertificate returns the Certificate field if non-nil, zero value otherwise.

### GetCertificateOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetCertificateOk() (*bool, bool)`

GetCertificateOk returns a tuple with the Certificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificate

`func (o *SectionDirectorySummaryResponseMediaContainer) SetCertificate(v bool)`

SetCertificate sets Certificate field to given value.

### HasCertificate

`func (o *SectionDirectorySummaryResponseMediaContainer) HasCertificate() bool`

HasCertificate returns a boolean if a field has been set.

### GetCompanionProxy

`func (o *SectionDirectorySummaryResponseMediaContainer) GetCompanionProxy() bool`

GetCompanionProxy returns the CompanionProxy field if non-nil, zero value otherwise.

### GetCompanionProxyOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetCompanionProxyOk() (*bool, bool)`

GetCompanionProxyOk returns a tuple with the CompanionProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanionProxy

`func (o *SectionDirectorySummaryResponseMediaContainer) SetCompanionProxy(v bool)`

SetCompanionProxy sets CompanionProxy field to given value.

### HasCompanionProxy

`func (o *SectionDirectorySummaryResponseMediaContainer) HasCompanionProxy() bool`

HasCompanionProxy returns a boolean if a field has been set.

### GetCountryCode

`func (o *SectionDirectorySummaryResponseMediaContainer) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *SectionDirectorySummaryResponseMediaContainer) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *SectionDirectorySummaryResponseMediaContainer) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetDiagnostics

`func (o *SectionDirectorySummaryResponseMediaContainer) GetDiagnostics() []string`

GetDiagnostics returns the Diagnostics field if non-nil, zero value otherwise.

### GetDiagnosticsOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetDiagnosticsOk() (*[]string, bool)`

GetDiagnosticsOk returns a tuple with the Diagnostics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostics

`func (o *SectionDirectorySummaryResponseMediaContainer) SetDiagnostics(v []string)`

SetDiagnostics sets Diagnostics field to given value.

### HasDiagnostics

`func (o *SectionDirectorySummaryResponseMediaContainer) HasDiagnostics() bool`

HasDiagnostics returns a boolean if a field has been set.

### GetEventStream

`func (o *SectionDirectorySummaryResponseMediaContainer) GetEventStream() bool`

GetEventStream returns the EventStream field if non-nil, zero value otherwise.

### GetEventStreamOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetEventStreamOk() (*bool, bool)`

GetEventStreamOk returns a tuple with the EventStream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventStream

`func (o *SectionDirectorySummaryResponseMediaContainer) SetEventStream(v bool)`

SetEventStream sets EventStream field to given value.

### HasEventStream

`func (o *SectionDirectorySummaryResponseMediaContainer) HasEventStream() bool`

HasEventStream returns a boolean if a field has been set.

### GetFriendlyName

`func (o *SectionDirectorySummaryResponseMediaContainer) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *SectionDirectorySummaryResponseMediaContainer) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.

### HasFriendlyName

`func (o *SectionDirectorySummaryResponseMediaContainer) HasFriendlyName() bool`

HasFriendlyName returns a boolean if a field has been set.

### GetHubSearch

`func (o *SectionDirectorySummaryResponseMediaContainer) GetHubSearch() bool`

GetHubSearch returns the HubSearch field if non-nil, zero value otherwise.

### GetHubSearchOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetHubSearchOk() (*bool, bool)`

GetHubSearchOk returns a tuple with the HubSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubSearch

`func (o *SectionDirectorySummaryResponseMediaContainer) SetHubSearch(v bool)`

SetHubSearch sets HubSearch field to given value.

### HasHubSearch

`func (o *SectionDirectorySummaryResponseMediaContainer) HasHubSearch() bool`

HasHubSearch returns a boolean if a field has been set.

### GetItemClusters

`func (o *SectionDirectorySummaryResponseMediaContainer) GetItemClusters() bool`

GetItemClusters returns the ItemClusters field if non-nil, zero value otherwise.

### GetItemClustersOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetItemClustersOk() (*bool, bool)`

GetItemClustersOk returns a tuple with the ItemClusters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemClusters

`func (o *SectionDirectorySummaryResponseMediaContainer) SetItemClusters(v bool)`

SetItemClusters sets ItemClusters field to given value.

### HasItemClusters

`func (o *SectionDirectorySummaryResponseMediaContainer) HasItemClusters() bool`

HasItemClusters returns a boolean if a field has been set.

### GetLivetv

`func (o *SectionDirectorySummaryResponseMediaContainer) GetLivetv() int32`

GetLivetv returns the Livetv field if non-nil, zero value otherwise.

### GetLivetvOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetLivetvOk() (*int32, bool)`

GetLivetvOk returns a tuple with the Livetv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLivetv

`func (o *SectionDirectorySummaryResponseMediaContainer) SetLivetv(v int32)`

SetLivetv sets Livetv field to given value.

### HasLivetv

`func (o *SectionDirectorySummaryResponseMediaContainer) HasLivetv() bool`

HasLivetv returns a boolean if a field has been set.

### GetMachineIdentifier

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMachineIdentifier() interface{}`

GetMachineIdentifier returns the MachineIdentifier field if non-nil, zero value otherwise.

### GetMachineIdentifierOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMachineIdentifierOk() (*interface{}, bool)`

GetMachineIdentifierOk returns a tuple with the MachineIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineIdentifier

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMachineIdentifier(v interface{})`

SetMachineIdentifier sets MachineIdentifier field to given value.

### HasMachineIdentifier

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMachineIdentifier() bool`

HasMachineIdentifier returns a boolean if a field has been set.

### SetMachineIdentifierNil

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMachineIdentifierNil(b bool)`

 SetMachineIdentifierNil sets the value for MachineIdentifier to be an explicit nil

### UnsetMachineIdentifier
`func (o *SectionDirectorySummaryResponseMediaContainer) UnsetMachineIdentifier()`

UnsetMachineIdentifier ensures that no value is present for MachineIdentifier, not even an explicit nil
### GetMediaProviders

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMediaProviders() bool`

GetMediaProviders returns the MediaProviders field if non-nil, zero value otherwise.

### GetMediaProvidersOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMediaProvidersOk() (*bool, bool)`

GetMediaProvidersOk returns a tuple with the MediaProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaProviders

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMediaProviders(v bool)`

SetMediaProviders sets MediaProviders field to given value.

### HasMediaProviders

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMediaProviders() bool`

HasMediaProviders returns a boolean if a field has been set.

### GetMultiuser

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMultiuser() bool`

GetMultiuser returns the Multiuser field if non-nil, zero value otherwise.

### GetMultiuserOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMultiuserOk() (*bool, bool)`

GetMultiuserOk returns a tuple with the Multiuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiuser

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMultiuser(v bool)`

SetMultiuser sets Multiuser field to given value.

### HasMultiuser

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMultiuser() bool`

HasMultiuser returns a boolean if a field has been set.

### GetMusicAnalysis

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMusicAnalysis() int32`

GetMusicAnalysis returns the MusicAnalysis field if non-nil, zero value otherwise.

### GetMusicAnalysisOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMusicAnalysisOk() (*int32, bool)`

GetMusicAnalysisOk returns a tuple with the MusicAnalysis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysis

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMusicAnalysis(v int32)`

SetMusicAnalysis sets MusicAnalysis field to given value.

### HasMusicAnalysis

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMusicAnalysis() bool`

HasMusicAnalysis returns a boolean if a field has been set.

### GetMyPlex

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlex() bool`

GetMyPlex returns the MyPlex field if non-nil, zero value otherwise.

### GetMyPlexOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexOk() (*bool, bool)`

GetMyPlexOk returns a tuple with the MyPlex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlex

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlex(v bool)`

SetMyPlex sets MyPlex field to given value.

### HasMyPlex

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMyPlex() bool`

HasMyPlex returns a boolean if a field has been set.

### GetMyPlexMappingState

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexMappingState() interface{}`

GetMyPlexMappingState returns the MyPlexMappingState field if non-nil, zero value otherwise.

### GetMyPlexMappingStateOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexMappingStateOk() (*interface{}, bool)`

GetMyPlexMappingStateOk returns a tuple with the MyPlexMappingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexMappingState

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlexMappingState(v interface{})`

SetMyPlexMappingState sets MyPlexMappingState field to given value.

### HasMyPlexMappingState

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMyPlexMappingState() bool`

HasMyPlexMappingState returns a boolean if a field has been set.

### SetMyPlexMappingStateNil

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlexMappingStateNil(b bool)`

 SetMyPlexMappingStateNil sets the value for MyPlexMappingState to be an explicit nil

### UnsetMyPlexMappingState
`func (o *SectionDirectorySummaryResponseMediaContainer) UnsetMyPlexMappingState()`

UnsetMyPlexMappingState ensures that no value is present for MyPlexMappingState, not even an explicit nil
### GetMyPlexSigninState

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexSigninState() interface{}`

GetMyPlexSigninState returns the MyPlexSigninState field if non-nil, zero value otherwise.

### GetMyPlexSigninStateOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexSigninStateOk() (*interface{}, bool)`

GetMyPlexSigninStateOk returns a tuple with the MyPlexSigninState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSigninState

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlexSigninState(v interface{})`

SetMyPlexSigninState sets MyPlexSigninState field to given value.

### HasMyPlexSigninState

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMyPlexSigninState() bool`

HasMyPlexSigninState returns a boolean if a field has been set.

### SetMyPlexSigninStateNil

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlexSigninStateNil(b bool)`

 SetMyPlexSigninStateNil sets the value for MyPlexSigninState to be an explicit nil

### UnsetMyPlexSigninState
`func (o *SectionDirectorySummaryResponseMediaContainer) UnsetMyPlexSigninState()`

UnsetMyPlexSigninState ensures that no value is present for MyPlexSigninState, not even an explicit nil
### GetMyPlexSubscription

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexSubscription() bool`

GetMyPlexSubscription returns the MyPlexSubscription field if non-nil, zero value otherwise.

### GetMyPlexSubscriptionOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexSubscriptionOk() (*bool, bool)`

GetMyPlexSubscriptionOk returns a tuple with the MyPlexSubscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexSubscription

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlexSubscription(v bool)`

SetMyPlexSubscription sets MyPlexSubscription field to given value.

### HasMyPlexSubscription

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMyPlexSubscription() bool`

HasMyPlexSubscription returns a boolean if a field has been set.

### GetMyPlexUsername

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexUsername() string`

GetMyPlexUsername returns the MyPlexUsername field if non-nil, zero value otherwise.

### GetMyPlexUsernameOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetMyPlexUsernameOk() (*string, bool)`

GetMyPlexUsernameOk returns a tuple with the MyPlexUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPlexUsername

`func (o *SectionDirectorySummaryResponseMediaContainer) SetMyPlexUsername(v string)`

SetMyPlexUsername sets MyPlexUsername field to given value.

### HasMyPlexUsername

`func (o *SectionDirectorySummaryResponseMediaContainer) HasMyPlexUsername() bool`

HasMyPlexUsername returns a boolean if a field has been set.

### GetOfflineTranscode

`func (o *SectionDirectorySummaryResponseMediaContainer) GetOfflineTranscode() int32`

GetOfflineTranscode returns the OfflineTranscode field if non-nil, zero value otherwise.

### GetOfflineTranscodeOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetOfflineTranscodeOk() (*int32, bool)`

GetOfflineTranscodeOk returns a tuple with the OfflineTranscode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfflineTranscode

`func (o *SectionDirectorySummaryResponseMediaContainer) SetOfflineTranscode(v int32)`

SetOfflineTranscode sets OfflineTranscode field to given value.

### HasOfflineTranscode

`func (o *SectionDirectorySummaryResponseMediaContainer) HasOfflineTranscode() bool`

HasOfflineTranscode returns a boolean if a field has been set.

### GetOwnerFeatures

`func (o *SectionDirectorySummaryResponseMediaContainer) GetOwnerFeatures() []string`

GetOwnerFeatures returns the OwnerFeatures field if non-nil, zero value otherwise.

### GetOwnerFeaturesOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetOwnerFeaturesOk() (*[]string, bool)`

GetOwnerFeaturesOk returns a tuple with the OwnerFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerFeatures

`func (o *SectionDirectorySummaryResponseMediaContainer) SetOwnerFeatures(v []string)`

SetOwnerFeatures sets OwnerFeatures field to given value.

### HasOwnerFeatures

`func (o *SectionDirectorySummaryResponseMediaContainer) HasOwnerFeatures() bool`

HasOwnerFeatures returns a boolean if a field has been set.

### GetPlatform

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *SectionDirectorySummaryResponseMediaContainer) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *SectionDirectorySummaryResponseMediaContainer) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlatformVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPlatformVersion() string`

GetPlatformVersion returns the PlatformVersion field if non-nil, zero value otherwise.

### GetPlatformVersionOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPlatformVersionOk() (*string, bool)`

GetPlatformVersionOk returns a tuple with the PlatformVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) SetPlatformVersion(v string)`

SetPlatformVersion sets PlatformVersion field to given value.

### HasPlatformVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) HasPlatformVersion() bool`

HasPlatformVersion returns a boolean if a field has been set.

### GetPluginHost

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPluginHost() bool`

GetPluginHost returns the PluginHost field if non-nil, zero value otherwise.

### GetPluginHostOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPluginHostOk() (*bool, bool)`

GetPluginHostOk returns a tuple with the PluginHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginHost

`func (o *SectionDirectorySummaryResponseMediaContainer) SetPluginHost(v bool)`

SetPluginHost sets PluginHost field to given value.

### HasPluginHost

`func (o *SectionDirectorySummaryResponseMediaContainer) HasPluginHost() bool`

HasPluginHost returns a boolean if a field has been set.

### GetPushNotifications

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPushNotifications() bool`

GetPushNotifications returns the PushNotifications field if non-nil, zero value otherwise.

### GetPushNotificationsOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetPushNotificationsOk() (*bool, bool)`

GetPushNotificationsOk returns a tuple with the PushNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushNotifications

`func (o *SectionDirectorySummaryResponseMediaContainer) SetPushNotifications(v bool)`

SetPushNotifications sets PushNotifications field to given value.

### HasPushNotifications

`func (o *SectionDirectorySummaryResponseMediaContainer) HasPushNotifications() bool`

HasPushNotifications returns a boolean if a field has been set.

### GetReadOnlyLibraries

`func (o *SectionDirectorySummaryResponseMediaContainer) GetReadOnlyLibraries() bool`

GetReadOnlyLibraries returns the ReadOnlyLibraries field if non-nil, zero value otherwise.

### GetReadOnlyLibrariesOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetReadOnlyLibrariesOk() (*bool, bool)`

GetReadOnlyLibrariesOk returns a tuple with the ReadOnlyLibraries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadOnlyLibraries

`func (o *SectionDirectorySummaryResponseMediaContainer) SetReadOnlyLibraries(v bool)`

SetReadOnlyLibraries sets ReadOnlyLibraries field to given value.

### HasReadOnlyLibraries

`func (o *SectionDirectorySummaryResponseMediaContainer) HasReadOnlyLibraries() bool`

HasReadOnlyLibraries returns a boolean if a field has been set.

### GetStreamingBrainABRVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) GetStreamingBrainABRVersion() int32`

GetStreamingBrainABRVersion returns the StreamingBrainABRVersion field if non-nil, zero value otherwise.

### GetStreamingBrainABRVersionOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetStreamingBrainABRVersionOk() (*int32, bool)`

GetStreamingBrainABRVersionOk returns a tuple with the StreamingBrainABRVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainABRVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) SetStreamingBrainABRVersion(v int32)`

SetStreamingBrainABRVersion sets StreamingBrainABRVersion field to given value.

### HasStreamingBrainABRVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) HasStreamingBrainABRVersion() bool`

HasStreamingBrainABRVersion returns a boolean if a field has been set.

### GetStreamingBrainVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) GetStreamingBrainVersion() int32`

GetStreamingBrainVersion returns the StreamingBrainVersion field if non-nil, zero value otherwise.

### GetStreamingBrainVersionOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetStreamingBrainVersionOk() (*int32, bool)`

GetStreamingBrainVersionOk returns a tuple with the StreamingBrainVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamingBrainVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) SetStreamingBrainVersion(v int32)`

SetStreamingBrainVersion sets StreamingBrainVersion field to given value.

### HasStreamingBrainVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) HasStreamingBrainVersion() bool`

HasStreamingBrainVersion returns a boolean if a field has been set.

### GetSync

`func (o *SectionDirectorySummaryResponseMediaContainer) GetSync() bool`

GetSync returns the Sync field if non-nil, zero value otherwise.

### GetSyncOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetSyncOk() (*bool, bool)`

GetSyncOk returns a tuple with the Sync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSync

`func (o *SectionDirectorySummaryResponseMediaContainer) SetSync(v bool)`

SetSync sets Sync field to given value.

### HasSync

`func (o *SectionDirectorySummaryResponseMediaContainer) HasSync() bool`

HasSync returns a boolean if a field has been set.

### GetTranscoderActiveVideoSessions

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderActiveVideoSessions() int32`

GetTranscoderActiveVideoSessions returns the TranscoderActiveVideoSessions field if non-nil, zero value otherwise.

### GetTranscoderActiveVideoSessionsOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderActiveVideoSessionsOk() (*int32, bool)`

GetTranscoderActiveVideoSessionsOk returns a tuple with the TranscoderActiveVideoSessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderActiveVideoSessions

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderActiveVideoSessions(v int32)`

SetTranscoderActiveVideoSessions sets TranscoderActiveVideoSessions field to given value.

### HasTranscoderActiveVideoSessions

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderActiveVideoSessions() bool`

HasTranscoderActiveVideoSessions returns a boolean if a field has been set.

### GetTranscoderAudio

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderAudio() bool`

GetTranscoderAudio returns the TranscoderAudio field if non-nil, zero value otherwise.

### GetTranscoderAudioOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderAudioOk() (*bool, bool)`

GetTranscoderAudioOk returns a tuple with the TranscoderAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderAudio

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderAudio(v bool)`

SetTranscoderAudio sets TranscoderAudio field to given value.

### HasTranscoderAudio

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderAudio() bool`

HasTranscoderAudio returns a boolean if a field has been set.

### GetTranscoderLyrics

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderLyrics() bool`

GetTranscoderLyrics returns the TranscoderLyrics field if non-nil, zero value otherwise.

### GetTranscoderLyricsOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderLyricsOk() (*bool, bool)`

GetTranscoderLyricsOk returns a tuple with the TranscoderLyrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderLyrics

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderLyrics(v bool)`

SetTranscoderLyrics sets TranscoderLyrics field to given value.

### HasTranscoderLyrics

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderLyrics() bool`

HasTranscoderLyrics returns a boolean if a field has been set.

### GetTranscoderPhoto

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderPhoto() bool`

GetTranscoderPhoto returns the TranscoderPhoto field if non-nil, zero value otherwise.

### GetTranscoderPhotoOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderPhotoOk() (*bool, bool)`

GetTranscoderPhotoOk returns a tuple with the TranscoderPhoto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderPhoto

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderPhoto(v bool)`

SetTranscoderPhoto sets TranscoderPhoto field to given value.

### HasTranscoderPhoto

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderPhoto() bool`

HasTranscoderPhoto returns a boolean if a field has been set.

### GetTranscoderSubtitles

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderSubtitles() bool`

GetTranscoderSubtitles returns the TranscoderSubtitles field if non-nil, zero value otherwise.

### GetTranscoderSubtitlesOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderSubtitlesOk() (*bool, bool)`

GetTranscoderSubtitlesOk returns a tuple with the TranscoderSubtitles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderSubtitles

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderSubtitles(v bool)`

SetTranscoderSubtitles sets TranscoderSubtitles field to given value.

### HasTranscoderSubtitles

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderSubtitles() bool`

HasTranscoderSubtitles returns a boolean if a field has been set.

### GetTranscoderVideo

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideo() bool`

GetTranscoderVideo returns the TranscoderVideo field if non-nil, zero value otherwise.

### GetTranscoderVideoOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoOk() (*bool, bool)`

GetTranscoderVideoOk returns a tuple with the TranscoderVideo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideo

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderVideo(v bool)`

SetTranscoderVideo sets TranscoderVideo field to given value.

### HasTranscoderVideo

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderVideo() bool`

HasTranscoderVideo returns a boolean if a field has been set.

### GetTranscoderVideoBitrates

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoBitrates() []string`

GetTranscoderVideoBitrates returns the TranscoderVideoBitrates field if non-nil, zero value otherwise.

### GetTranscoderVideoBitratesOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoBitratesOk() (*[]string, bool)`

GetTranscoderVideoBitratesOk returns a tuple with the TranscoderVideoBitrates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoBitrates

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderVideoBitrates(v []string)`

SetTranscoderVideoBitrates sets TranscoderVideoBitrates field to given value.

### HasTranscoderVideoBitrates

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderVideoBitrates() bool`

HasTranscoderVideoBitrates returns a boolean if a field has been set.

### GetTranscoderVideoQualities

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoQualities() []string`

GetTranscoderVideoQualities returns the TranscoderVideoQualities field if non-nil, zero value otherwise.

### GetTranscoderVideoQualitiesOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoQualitiesOk() (*[]string, bool)`

GetTranscoderVideoQualitiesOk returns a tuple with the TranscoderVideoQualities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoQualities

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderVideoQualities(v []string)`

SetTranscoderVideoQualities sets TranscoderVideoQualities field to given value.

### HasTranscoderVideoQualities

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderVideoQualities() bool`

HasTranscoderVideoQualities returns a boolean if a field has been set.

### GetTranscoderVideoResolutions

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoResolutions() []string`

GetTranscoderVideoResolutions returns the TranscoderVideoResolutions field if non-nil, zero value otherwise.

### GetTranscoderVideoResolutionsOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetTranscoderVideoResolutionsOk() (*[]string, bool)`

GetTranscoderVideoResolutionsOk returns a tuple with the TranscoderVideoResolutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscoderVideoResolutions

`func (o *SectionDirectorySummaryResponseMediaContainer) SetTranscoderVideoResolutions(v []string)`

SetTranscoderVideoResolutions sets TranscoderVideoResolutions field to given value.

### HasTranscoderVideoResolutions

`func (o *SectionDirectorySummaryResponseMediaContainer) HasTranscoderVideoResolutions() bool`

HasTranscoderVideoResolutions returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *SectionDirectorySummaryResponseMediaContainer) GetUpdatedAt() int32`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetUpdatedAtOk() (*int32, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *SectionDirectorySummaryResponseMediaContainer) SetUpdatedAt(v int32)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *SectionDirectorySummaryResponseMediaContainer) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *SectionDirectorySummaryResponseMediaContainer) GetUpdater() bool`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetUpdaterOk() (*bool, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *SectionDirectorySummaryResponseMediaContainer) SetUpdater(v bool)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *SectionDirectorySummaryResponseMediaContainer) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.

### GetVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SectionDirectorySummaryResponseMediaContainer) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVoiceSearch

`func (o *SectionDirectorySummaryResponseMediaContainer) GetVoiceSearch() bool`

GetVoiceSearch returns the VoiceSearch field if non-nil, zero value otherwise.

### GetVoiceSearchOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetVoiceSearchOk() (*bool, bool)`

GetVoiceSearchOk returns a tuple with the VoiceSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceSearch

`func (o *SectionDirectorySummaryResponseMediaContainer) SetVoiceSearch(v bool)`

SetVoiceSearch sets VoiceSearch field to given value.

### HasVoiceSearch

`func (o *SectionDirectorySummaryResponseMediaContainer) HasVoiceSearch() bool`

HasVoiceSearch returns a boolean if a field has been set.

### GetDirectory

`func (o *SectionDirectorySummaryResponseMediaContainer) GetDirectory() []SectionDirectorySummary`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *SectionDirectorySummaryResponseMediaContainer) GetDirectoryOk() (*[]SectionDirectorySummary, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *SectionDirectorySummaryResponseMediaContainer) SetDirectory(v []SectionDirectorySummary)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *SectionDirectorySummaryResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


