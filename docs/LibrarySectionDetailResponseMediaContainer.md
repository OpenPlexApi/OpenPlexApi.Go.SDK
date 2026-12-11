# LibrarySectionDetailResponseMediaContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | Pointer to **string** |  | [optional] 
**Offset** | Pointer to **int32** | Offset of the first returned item. The &#x60;X-Plex-Container-Start&#x60; header may also report this value. | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**TotalSize** | Pointer to **int32** | Total size of the result set. The &#x60;X-Plex-Container-Total-Size&#x60; header may also report this value. | [optional] 
**AllowSync** | Pointer to [**AllowSync**](AllowSync.md) |  | [optional] 
**Art** | Pointer to **string** |  | [optional] 
**Content** | Pointer to **string** | The flavors of directory found here:   - Primary: (e.g. all, On Deck) These are still used in some clients to provide \&quot;shortcuts\&quot; to subsets of media. However, with the exception of On Deck, all of them can be created by media queries, and the desire is to allow these to be customized by users.   - Secondary: These are marked with &#x60;\&quot;secondary\&quot;: true&#x60; and were used by old clients to provide nested menus allowing for primative (but structured) navigation.   - Special: There is a By Folder entry which allows browsing the media by the underlying filesystem structure, and there&#39;s a completely obsolete entry marked &#x60;\&quot;search\&quot;: true&#x60; which used to be used to allow clients to build search dialogs on the fly. | [optional] 
**Directory** | Pointer to [**[]Metadata**](Metadata.md) |  | [optional] 
**LibrarySectionID** | Pointer to **int32** | Numeric identifier of the library section containing these items. | [optional] 
**MediaTagPrefix** | Pointer to **string** |  | [optional] 
**MediaTagVersion** | Pointer to **int32** |  | [optional] 
**SortAsc** | Pointer to **bool** |  | [optional] 
**Thumb** | Pointer to **string** |  | [optional] 
**Title1** | Pointer to **string** |  | [optional] 
**ViewGroup** | Pointer to **string** | The view group for this listing. | [optional] 
**ViewMode** | Pointer to **int32** |  | [optional] 

## Methods

### NewLibrarySectionDetailResponseMediaContainer

`func NewLibrarySectionDetailResponseMediaContainer() *LibrarySectionDetailResponseMediaContainer`

NewLibrarySectionDetailResponseMediaContainer instantiates a new LibrarySectionDetailResponseMediaContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibrarySectionDetailResponseMediaContainerWithDefaults

`func NewLibrarySectionDetailResponseMediaContainerWithDefaults() *LibrarySectionDetailResponseMediaContainer`

NewLibrarySectionDetailResponseMediaContainerWithDefaults instantiates a new LibrarySectionDetailResponseMediaContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *LibrarySectionDetailResponseMediaContainer) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *LibrarySectionDetailResponseMediaContainer) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.

### HasIdentifier

`func (o *LibrarySectionDetailResponseMediaContainer) HasIdentifier() bool`

HasIdentifier returns a boolean if a field has been set.

### GetOffset

`func (o *LibrarySectionDetailResponseMediaContainer) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *LibrarySectionDetailResponseMediaContainer) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *LibrarySectionDetailResponseMediaContainer) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetSize

`func (o *LibrarySectionDetailResponseMediaContainer) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *LibrarySectionDetailResponseMediaContainer) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *LibrarySectionDetailResponseMediaContainer) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotalSize

`func (o *LibrarySectionDetailResponseMediaContainer) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *LibrarySectionDetailResponseMediaContainer) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *LibrarySectionDetailResponseMediaContainer) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.

### GetAllowSync

`func (o *LibrarySectionDetailResponseMediaContainer) GetAllowSync() AllowSync`

GetAllowSync returns the AllowSync field if non-nil, zero value otherwise.

### GetAllowSyncOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetAllowSyncOk() (*AllowSync, bool)`

GetAllowSyncOk returns a tuple with the AllowSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSync

`func (o *LibrarySectionDetailResponseMediaContainer) SetAllowSync(v AllowSync)`

SetAllowSync sets AllowSync field to given value.

### HasAllowSync

`func (o *LibrarySectionDetailResponseMediaContainer) HasAllowSync() bool`

HasAllowSync returns a boolean if a field has been set.

### GetArt

`func (o *LibrarySectionDetailResponseMediaContainer) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *LibrarySectionDetailResponseMediaContainer) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *LibrarySectionDetailResponseMediaContainer) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetContent

`func (o *LibrarySectionDetailResponseMediaContainer) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *LibrarySectionDetailResponseMediaContainer) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *LibrarySectionDetailResponseMediaContainer) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetDirectory

`func (o *LibrarySectionDetailResponseMediaContainer) GetDirectory() []Metadata`

GetDirectory returns the Directory field if non-nil, zero value otherwise.

### GetDirectoryOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetDirectoryOk() (*[]Metadata, bool)`

GetDirectoryOk returns a tuple with the Directory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectory

`func (o *LibrarySectionDetailResponseMediaContainer) SetDirectory(v []Metadata)`

SetDirectory sets Directory field to given value.

### HasDirectory

`func (o *LibrarySectionDetailResponseMediaContainer) HasDirectory() bool`

HasDirectory returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *LibrarySectionDetailResponseMediaContainer) GetLibrarySectionID() int32`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetLibrarySectionIDOk() (*int32, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *LibrarySectionDetailResponseMediaContainer) SetLibrarySectionID(v int32)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *LibrarySectionDetailResponseMediaContainer) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetMediaTagPrefix

`func (o *LibrarySectionDetailResponseMediaContainer) GetMediaTagPrefix() string`

GetMediaTagPrefix returns the MediaTagPrefix field if non-nil, zero value otherwise.

### GetMediaTagPrefixOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetMediaTagPrefixOk() (*string, bool)`

GetMediaTagPrefixOk returns a tuple with the MediaTagPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaTagPrefix

`func (o *LibrarySectionDetailResponseMediaContainer) SetMediaTagPrefix(v string)`

SetMediaTagPrefix sets MediaTagPrefix field to given value.

### HasMediaTagPrefix

`func (o *LibrarySectionDetailResponseMediaContainer) HasMediaTagPrefix() bool`

HasMediaTagPrefix returns a boolean if a field has been set.

### GetMediaTagVersion

`func (o *LibrarySectionDetailResponseMediaContainer) GetMediaTagVersion() int32`

GetMediaTagVersion returns the MediaTagVersion field if non-nil, zero value otherwise.

### GetMediaTagVersionOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetMediaTagVersionOk() (*int32, bool)`

GetMediaTagVersionOk returns a tuple with the MediaTagVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaTagVersion

`func (o *LibrarySectionDetailResponseMediaContainer) SetMediaTagVersion(v int32)`

SetMediaTagVersion sets MediaTagVersion field to given value.

### HasMediaTagVersion

`func (o *LibrarySectionDetailResponseMediaContainer) HasMediaTagVersion() bool`

HasMediaTagVersion returns a boolean if a field has been set.

### GetSortAsc

`func (o *LibrarySectionDetailResponseMediaContainer) GetSortAsc() bool`

GetSortAsc returns the SortAsc field if non-nil, zero value otherwise.

### GetSortAscOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetSortAscOk() (*bool, bool)`

GetSortAscOk returns a tuple with the SortAsc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortAsc

`func (o *LibrarySectionDetailResponseMediaContainer) SetSortAsc(v bool)`

SetSortAsc sets SortAsc field to given value.

### HasSortAsc

`func (o *LibrarySectionDetailResponseMediaContainer) HasSortAsc() bool`

HasSortAsc returns a boolean if a field has been set.

### GetThumb

`func (o *LibrarySectionDetailResponseMediaContainer) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *LibrarySectionDetailResponseMediaContainer) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *LibrarySectionDetailResponseMediaContainer) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetTitle1

`func (o *LibrarySectionDetailResponseMediaContainer) GetTitle1() string`

GetTitle1 returns the Title1 field if non-nil, zero value otherwise.

### GetTitle1Ok

`func (o *LibrarySectionDetailResponseMediaContainer) GetTitle1Ok() (*string, bool)`

GetTitle1Ok returns a tuple with the Title1 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle1

`func (o *LibrarySectionDetailResponseMediaContainer) SetTitle1(v string)`

SetTitle1 sets Title1 field to given value.

### HasTitle1

`func (o *LibrarySectionDetailResponseMediaContainer) HasTitle1() bool`

HasTitle1 returns a boolean if a field has been set.

### GetViewGroup

`func (o *LibrarySectionDetailResponseMediaContainer) GetViewGroup() string`

GetViewGroup returns the ViewGroup field if non-nil, zero value otherwise.

### GetViewGroupOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetViewGroupOk() (*string, bool)`

GetViewGroupOk returns a tuple with the ViewGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewGroup

`func (o *LibrarySectionDetailResponseMediaContainer) SetViewGroup(v string)`

SetViewGroup sets ViewGroup field to given value.

### HasViewGroup

`func (o *LibrarySectionDetailResponseMediaContainer) HasViewGroup() bool`

HasViewGroup returns a boolean if a field has been set.

### GetViewMode

`func (o *LibrarySectionDetailResponseMediaContainer) GetViewMode() int32`

GetViewMode returns the ViewMode field if non-nil, zero value otherwise.

### GetViewModeOk

`func (o *LibrarySectionDetailResponseMediaContainer) GetViewModeOk() (*int32, bool)`

GetViewModeOk returns a tuple with the ViewMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewMode

`func (o *LibrarySectionDetailResponseMediaContainer) SetViewMode(v int32)`

SetViewMode sets ViewMode field to given value.

### HasViewMode

`func (o *LibrarySectionDetailResponseMediaContainer) HasViewMode() bool`

HasViewMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


