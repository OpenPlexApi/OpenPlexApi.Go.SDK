# GeneratorItemsResponseMediaContainerAllOfMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | The title of the metadata item. | [optional] 
**Type** | Pointer to **string** | The type of the video item, such as &#x60;movie&#x60;, &#x60;episode&#x60;, or &#x60;clip&#x60;. | [optional] 
**AbsoluteIndex** | Pointer to **int32** | When present, contains the disc number for a track on multi-disc albums. | [optional] 
**AddedAt** | Pointer to **int64** | In units of seconds since the epoch, returns the time at which the item was added to the library. | [optional] 
**Art** | Pointer to **string** | When present, the URL for the background artwork for the item. | [optional] 
**ArtBlurHash** | Pointer to **string** | Blur hash for background art. | [optional] 
**AudienceRating** | Pointer to **float32** | Some rating systems separate reviewer ratings from audience ratings | [optional] 
**AudienceRatingImage** | Pointer to **string** | A URI representing the image to be shown with the audience rating (e.g. rottentomatoes://image.rating.spilled). | [optional] 
**Banner** | Pointer to **string** | When present, the URL for a banner graphic for the item. | [optional] 
**ChapterSource** | Pointer to **string** | When present, indicates the source for the chapters in the media file. Can be media (the chapters were embedded in the media itself), agent (a metadata agent computed them), or mixed (a combination of the two). | [optional] 
**ChildCount** | Pointer to **int32** | The number of child items associated with this media item. | [optional] 
**Composite** | Pointer to **string** | When present, the URL for a composite image for descendent items (e.g. photo albums or playlists). | [optional] 
**ContentRating** | Pointer to **string** | If known, the content rating (e.g. MPAA) for an item. | [optional] 
**Distance** | Pointer to **int32** | Levenshtein distance for voice search results. | [optional] 
**Duration** | Pointer to **int32** | When present, the duration for the item, in units of milliseconds. | [optional] 
**EditionTitle** | Pointer to **string** | Edition string (e.g. \&quot;Director&#39;s Cut\&quot;). | [optional] 
**EnableCreditsMarkerGeneration** | Pointer to **bool** | Whether credits marker generation is enabled for this item. | [optional] 
**Filter** | Pointer to [**[]Filter**](Filter.md) | Typically only seen in metadata at a library&#39;s top level | [optional] 
**GrandparentArt** | Pointer to **string** | The &#x60;art&#x60; of the grandparent | [optional] 
**GrandparentGuid** | Pointer to **string** | The GUID of the grandparent media item. | [optional] 
**GrandparentHero** | Pointer to **string** | The &#x60;hero&#x60; of the grandparent | [optional] 
**GrandparentKey** | Pointer to **string** | The &#x60;key&#x60; of the grandparent | [optional] 
**GrandparentRatingKey** | Pointer to **string** | The &#x60;ratingKey&#x60; of the grandparent | [optional] 
**GrandparentTheme** | Pointer to **string** | The &#x60;theme&#x60; of the grandparent | [optional] 
**GrandparentThumb** | Pointer to **string** | The &#x60;thumb&#x60; of the grandparent | [optional] 
**GrandparentTitle** | Pointer to **string** | The &#x60;title&#x60; of the grandparent | [optional] 
**GuidValue** | Pointer to **string** | The globally unique identifier for the media item. | [optional] 
**UpperGuid** | Pointer to [**[]ExternalGuid**](ExternalGuid.md) |  | [optional] 
**Hero** | Pointer to **string** | When present, the URL for a hero image for the item. | [optional] 
**Image** | Pointer to [**[]Image**](Image.md) |  | [optional] 
**Index** | Pointer to **int32** | When present, this represents the episode number for episodes, season number for seasons, or track number for audio tracks. | [optional] 
**Key** | Pointer to **string** | The key at which the item&#39;s details can be fetched, for example when the item is returned in a hub. | [optional] 
**LanguageOverride** | Pointer to **string** | Per-item language override. | [optional] 
**LastRatedAt** | Pointer to **int32** | Timestamp of the last user rating. | [optional] 
**LastViewedAt** | Pointer to [**interface{}**](AnyType.md) |  | [optional] 
**LeafCount** | Pointer to **int32** | For shows and seasons, contains the number of total episodes. | [optional] 
**OriginallyAvailableAt** | Pointer to **string** | The original release or capture date as reported by the server. Values can be a date (YYYY-MM-DD), a date with a time (YYYY-MM-DD HH:MM:SS), or an ISO 8601 timestamp. Preserve the string representation so higher-resolution timestamps are not reduced to a date-only value. | [optional] 
**OriginalTitle** | Pointer to **string** | When present, used to indicate an item&#39;s original title, e.g. a movie&#39;s foreign title. | [optional] 
**ParentGuid** | Pointer to **string** | The GUID of the parent media item. | [optional] 
**ParentHero** | Pointer to **string** | The &#x60;hero&#x60; of the parent | [optional] 
**ParentIndex** | Pointer to **int32** | The &#x60;index&#x60; of the parent | [optional] 
**ParentKey** | Pointer to **string** | The &#x60;key&#x60; of the parent | [optional] 
**ParentRatingKey** | Pointer to **string** | The &#x60;ratingKey&#x60; of the parent | [optional] 
**ParentThumb** | Pointer to **string** | The &#x60;thumb&#x60; of the parent | [optional] 
**ParentTitle** | Pointer to **string** | The &#x60;title&#x60; of the parent | [optional] 
**PlaylistItemID** | Pointer to **int32** | Item ID within a playlist. | [optional] 
**PrimaryExtraKey** | Pointer to **string** | Indicates that the item has a primary extra; for a movie, this is a trailer, and for a music track it is a music video. The URL points to the metadata details endpoint for the item. | [optional] 
**Prompt** | Pointer to **string** | Prompt to give the user for this directory (such as &#x60;Search Movies&#x60;) | [optional] 
**RatingCount** | Pointer to **int32** | Number of ratings under this metadata | [optional] 
**RatingImage** | Pointer to **string** | When present, indicates an image to be shown with the rating. This is passed back as a small set of defined URI values, e.g. rottentomatoes://image.rating.rotten. | [optional] 
**RatingKey** | Pointer to **string** | This is the opaque string to be passed into timeline, scrobble, and rating endpoints to identify them.  While it often appears to be numeric, this is not guaranteed. | [optional] 
**Sort** | Pointer to [**[]Sort**](Sort.md) | Typically only seen in metadata at a library&#39;s top level | [optional] 
**Search** | Pointer to **bool** | Indicates this is a search directory | [optional] 
**Secondary** | Pointer to **bool** | Used by old clients to provide nested menus allowing for primative (but structured) navigation. | [optional] 
**SkipChildren** | Pointer to [**MetaItemSkipChildren**](MetaItemSkipChildren.md) |  | [optional] 
**SkipParent** | Pointer to [**MetaItemSkipParent**](MetaItemSkipParent.md) |  | [optional] 
**Slug** | Pointer to **string** | URL-friendly slug for the item. | [optional] 
**SourceURI** | Pointer to **string** | Remote or shared server item URI. | [optional] 
**Studio** | Pointer to **string** | When present, the studio or label which produced an item (e.g. movie studio for movies, record label for albums). | [optional] 
**Subtype** | Pointer to **string** | The subtype of the video item, such as &#x60;photo&#x60; when the video item is in a photo library | [optional] 
**Summary** | Pointer to **string** | When present, the extended textual information about the item (e.g. movie plot, artist biography, album review). | [optional] 
**Tagline** | Pointer to **string** | When present, a pithy one-liner about the item (usually only seen for movies). | [optional] 
**Theme** | Pointer to **string** | When present, the URL for theme music for the item (usually only for TV shows). | [optional] 
**Thumb** | Pointer to **string** | When present, the URL for the poster or thumbnail for the item. When available for types like movie, it will be the poster graphic, but fall-back to the extracted media thumbnail. | [optional] 
**ThumbBlurHash** | Pointer to **string** | Blur hash for thumbnail. | [optional] 
**TitleSort** | Pointer to **string** | Whene present, this is the string used for sorting the item. It&#39;s usually the title with any leading articles removed (e.g. “Simpsons”). | [optional] 
**UpdatedAt** | Pointer to **int64** | In units of seconds since the epoch, returns the time at which the item was last changed (e.g. had its metadata updated). | [optional] 
**UseOriginalTitle** | Pointer to [**MetaItemUseOriginalTitle**](MetaItemUseOriginalTitle.md) |  | [optional] 
**UserRating** | Pointer to **float32** | When the user has rated an item, this contains the user rating | [optional] 
**ViewCount** | Pointer to **int32** | When a users has completed watched or listened to an item, this attribute contains the number of consumptions. | [optional] 
**ViewedLeafCount** | Pointer to **int32** | For shows and seasons, contains the number of viewed episodes. | [optional] 
**ViewOffset** | Pointer to **int32** | When a user is in the process of viewing or listening to this item, this attribute contains the current offset, in units of milliseconds. | [optional] 
**Year** | Pointer to **int32** | When present, the year associated with the item&#39;s release (e.g. release year for a movie). | [optional] 
**LibrarySectionID** | Pointer to **int64** | The library section containing this metadata item, when reported by the server. | [optional] 
**SkipCount** | Pointer to **int32** | Number of times this track has been skipped. | [optional] 
**MusicAnalysisVersion** | Pointer to **int32** | Analysis version for music items. | [optional] 
**Autotag** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Country** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Director** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Genre** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Media** | Pointer to [**[]Media**](Media.md) |  | [optional] 
**RatingValue** | Pointer to **float32** | When present, the rating for the item. The exact meaning and representation depends on where the rating was sourced from. | [optional] 
**UpperRating** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Role** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Writer** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**ProcessingState** | Pointer to [**GeneratorProcessingState**](GeneratorProcessingState.md) |  | [optional] 
**ProcessingStateContext** | Pointer to [**GeneratorProcessingStateContext**](GeneratorProcessingStateContext.md) |  | [optional] 

## Methods

### NewGeneratorItemsResponseMediaContainerAllOfMetadata

`func NewGeneratorItemsResponseMediaContainerAllOfMetadata() *GeneratorItemsResponseMediaContainerAllOfMetadata`

NewGeneratorItemsResponseMediaContainerAllOfMetadata instantiates a new GeneratorItemsResponseMediaContainerAllOfMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGeneratorItemsResponseMediaContainerAllOfMetadataWithDefaults

`func NewGeneratorItemsResponseMediaContainerAllOfMetadataWithDefaults() *GeneratorItemsResponseMediaContainerAllOfMetadata`

NewGeneratorItemsResponseMediaContainerAllOfMetadataWithDefaults instantiates a new GeneratorItemsResponseMediaContainerAllOfMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAbsoluteIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAbsoluteIndex() int32`

GetAbsoluteIndex returns the AbsoluteIndex field if non-nil, zero value otherwise.

### GetAbsoluteIndexOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAbsoluteIndexOk() (*int32, bool)`

GetAbsoluteIndexOk returns a tuple with the AbsoluteIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbsoluteIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetAbsoluteIndex(v int32)`

SetAbsoluteIndex sets AbsoluteIndex field to given value.

### HasAbsoluteIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasAbsoluteIndex() bool`

HasAbsoluteIndex returns a boolean if a field has been set.

### GetAddedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAddedAt() int64`

GetAddedAt returns the AddedAt field if non-nil, zero value otherwise.

### GetAddedAtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAddedAtOk() (*int64, bool)`

GetAddedAtOk returns a tuple with the AddedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetAddedAt(v int64)`

SetAddedAt sets AddedAt field to given value.

### HasAddedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasAddedAt() bool`

HasAddedAt returns a boolean if a field has been set.

### GetArt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetArtBlurHash

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetArtBlurHash() string`

GetArtBlurHash returns the ArtBlurHash field if non-nil, zero value otherwise.

### GetArtBlurHashOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetArtBlurHashOk() (*string, bool)`

GetArtBlurHashOk returns a tuple with the ArtBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtBlurHash

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetArtBlurHash(v string)`

SetArtBlurHash sets ArtBlurHash field to given value.

### HasArtBlurHash

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasArtBlurHash() bool`

HasArtBlurHash returns a boolean if a field has been set.

### GetAudienceRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAudienceRating() float32`

GetAudienceRating returns the AudienceRating field if non-nil, zero value otherwise.

### GetAudienceRatingOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAudienceRatingOk() (*float32, bool)`

GetAudienceRatingOk returns a tuple with the AudienceRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetAudienceRating(v float32)`

SetAudienceRating sets AudienceRating field to given value.

### HasAudienceRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasAudienceRating() bool`

HasAudienceRating returns a boolean if a field has been set.

### GetAudienceRatingImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAudienceRatingImage() string`

GetAudienceRatingImage returns the AudienceRatingImage field if non-nil, zero value otherwise.

### GetAudienceRatingImageOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAudienceRatingImageOk() (*string, bool)`

GetAudienceRatingImageOk returns a tuple with the AudienceRatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRatingImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetAudienceRatingImage(v string)`

SetAudienceRatingImage sets AudienceRatingImage field to given value.

### HasAudienceRatingImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasAudienceRatingImage() bool`

HasAudienceRatingImage returns a boolean if a field has been set.

### GetBanner

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetBanner() string`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetBannerOk() (*string, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetBanner(v string)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### GetChapterSource

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetChapterSource() string`

GetChapterSource returns the ChapterSource field if non-nil, zero value otherwise.

### GetChapterSourceOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetChapterSourceOk() (*string, bool)`

GetChapterSourceOk returns a tuple with the ChapterSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChapterSource

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetChapterSource(v string)`

SetChapterSource sets ChapterSource field to given value.

### HasChapterSource

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasChapterSource() bool`

HasChapterSource returns a boolean if a field has been set.

### GetChildCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetChildCount() int32`

GetChildCount returns the ChildCount field if non-nil, zero value otherwise.

### GetChildCountOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetChildCountOk() (*int32, bool)`

GetChildCountOk returns a tuple with the ChildCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetChildCount(v int32)`

SetChildCount sets ChildCount field to given value.

### HasChildCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasChildCount() bool`

HasChildCount returns a boolean if a field has been set.

### GetComposite

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetContentRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetContentRating() string`

GetContentRating returns the ContentRating field if non-nil, zero value otherwise.

### GetContentRatingOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetContentRatingOk() (*string, bool)`

GetContentRatingOk returns a tuple with the ContentRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetContentRating(v string)`

SetContentRating sets ContentRating field to given value.

### HasContentRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasContentRating() bool`

HasContentRating returns a boolean if a field has been set.

### GetDistance

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetDistance() int32`

GetDistance returns the Distance field if non-nil, zero value otherwise.

### GetDistanceOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetDistanceOk() (*int32, bool)`

GetDistanceOk returns a tuple with the Distance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistance

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetDistance(v int32)`

SetDistance sets Distance field to given value.

### HasDistance

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasDistance() bool`

HasDistance returns a boolean if a field has been set.

### GetDuration

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEditionTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetEditionTitle() string`

GetEditionTitle returns the EditionTitle field if non-nil, zero value otherwise.

### GetEditionTitleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetEditionTitleOk() (*string, bool)`

GetEditionTitleOk returns a tuple with the EditionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditionTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetEditionTitle(v string)`

SetEditionTitle sets EditionTitle field to given value.

### HasEditionTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasEditionTitle() bool`

HasEditionTitle returns a boolean if a field has been set.

### GetEnableCreditsMarkerGeneration

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetEnableCreditsMarkerGeneration() bool`

GetEnableCreditsMarkerGeneration returns the EnableCreditsMarkerGeneration field if non-nil, zero value otherwise.

### GetEnableCreditsMarkerGenerationOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetEnableCreditsMarkerGenerationOk() (*bool, bool)`

GetEnableCreditsMarkerGenerationOk returns a tuple with the EnableCreditsMarkerGeneration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCreditsMarkerGeneration

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetEnableCreditsMarkerGeneration(v bool)`

SetEnableCreditsMarkerGeneration sets EnableCreditsMarkerGeneration field to given value.

### HasEnableCreditsMarkerGeneration

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasEnableCreditsMarkerGeneration() bool`

HasEnableCreditsMarkerGeneration returns a boolean if a field has been set.

### GetFilter

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetFilter() []Filter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetFilterOk() (*[]Filter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetFilter(v []Filter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGrandparentArt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentArt() string`

GetGrandparentArt returns the GrandparentArt field if non-nil, zero value otherwise.

### GetGrandparentArtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentArtOk() (*string, bool)`

GetGrandparentArtOk returns a tuple with the GrandparentArt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentArt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentArt(v string)`

SetGrandparentArt sets GrandparentArt field to given value.

### HasGrandparentArt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentArt() bool`

HasGrandparentArt returns a boolean if a field has been set.

### GetGrandparentGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentGuid() string`

GetGrandparentGuid returns the GrandparentGuid field if non-nil, zero value otherwise.

### GetGrandparentGuidOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentGuidOk() (*string, bool)`

GetGrandparentGuidOk returns a tuple with the GrandparentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentGuid(v string)`

SetGrandparentGuid sets GrandparentGuid field to given value.

### HasGrandparentGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentGuid() bool`

HasGrandparentGuid returns a boolean if a field has been set.

### GetGrandparentHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentHero() string`

GetGrandparentHero returns the GrandparentHero field if non-nil, zero value otherwise.

### GetGrandparentHeroOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentHeroOk() (*string, bool)`

GetGrandparentHeroOk returns a tuple with the GrandparentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentHero(v string)`

SetGrandparentHero sets GrandparentHero field to given value.

### HasGrandparentHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentHero() bool`

HasGrandparentHero returns a boolean if a field has been set.

### GetGrandparentKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentKey() string`

GetGrandparentKey returns the GrandparentKey field if non-nil, zero value otherwise.

### GetGrandparentKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentKeyOk() (*string, bool)`

GetGrandparentKeyOk returns a tuple with the GrandparentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentKey(v string)`

SetGrandparentKey sets GrandparentKey field to given value.

### HasGrandparentKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentKey() bool`

HasGrandparentKey returns a boolean if a field has been set.

### GetGrandparentRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentRatingKey() string`

GetGrandparentRatingKey returns the GrandparentRatingKey field if non-nil, zero value otherwise.

### GetGrandparentRatingKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentRatingKeyOk() (*string, bool)`

GetGrandparentRatingKeyOk returns a tuple with the GrandparentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentRatingKey(v string)`

SetGrandparentRatingKey sets GrandparentRatingKey field to given value.

### HasGrandparentRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentRatingKey() bool`

HasGrandparentRatingKey returns a boolean if a field has been set.

### GetGrandparentTheme

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentTheme() string`

GetGrandparentTheme returns the GrandparentTheme field if non-nil, zero value otherwise.

### GetGrandparentThemeOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentThemeOk() (*string, bool)`

GetGrandparentThemeOk returns a tuple with the GrandparentTheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTheme

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentTheme(v string)`

SetGrandparentTheme sets GrandparentTheme field to given value.

### HasGrandparentTheme

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentTheme() bool`

HasGrandparentTheme returns a boolean if a field has been set.

### GetGrandparentThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentThumb() string`

GetGrandparentThumb returns the GrandparentThumb field if non-nil, zero value otherwise.

### GetGrandparentThumbOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentThumbOk() (*string, bool)`

GetGrandparentThumbOk returns a tuple with the GrandparentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentThumb(v string)`

SetGrandparentThumb sets GrandparentThumb field to given value.

### HasGrandparentThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentThumb() bool`

HasGrandparentThumb returns a boolean if a field has been set.

### GetGrandparentTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentTitle() string`

GetGrandparentTitle returns the GrandparentTitle field if non-nil, zero value otherwise.

### GetGrandparentTitleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGrandparentTitleOk() (*string, bool)`

GetGrandparentTitleOk returns a tuple with the GrandparentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGrandparentTitle(v string)`

SetGrandparentTitle sets GrandparentTitle field to given value.

### HasGrandparentTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGrandparentTitle() bool`

HasGrandparentTitle returns a boolean if a field has been set.

### GetGuidValue

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetUpperGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUpperGuid() []ExternalGuid`

GetUpperGuid returns the UpperGuid field if non-nil, zero value otherwise.

### GetUpperGuidOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUpperGuidOk() (*[]ExternalGuid, bool)`

GetUpperGuidOk returns a tuple with the UpperGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetUpperGuid(v []ExternalGuid)`

SetUpperGuid sets UpperGuid field to given value.

### HasUpperGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasUpperGuid() bool`

HasUpperGuid returns a boolean if a field has been set.

### GetHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetHero() string`

GetHero returns the Hero field if non-nil, zero value otherwise.

### GetHeroOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetHeroOk() (*string, bool)`

GetHeroOk returns a tuple with the Hero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetHero(v string)`

SetHero sets Hero field to given value.

### HasHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasHero() bool`

HasHero returns a boolean if a field has been set.

### GetImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetImage() []Image`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetImageOk() (*[]Image, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetImage(v []Image)`

SetImage sets Image field to given value.

### HasImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageOverride

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLanguageOverride() string`

GetLanguageOverride returns the LanguageOverride field if non-nil, zero value otherwise.

### GetLanguageOverrideOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLanguageOverrideOk() (*string, bool)`

GetLanguageOverrideOk returns a tuple with the LanguageOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageOverride

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetLanguageOverride(v string)`

SetLanguageOverride sets LanguageOverride field to given value.

### HasLanguageOverride

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasLanguageOverride() bool`

HasLanguageOverride returns a boolean if a field has been set.

### GetLastRatedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLastRatedAt() int32`

GetLastRatedAt returns the LastRatedAt field if non-nil, zero value otherwise.

### GetLastRatedAtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLastRatedAtOk() (*int32, bool)`

GetLastRatedAtOk returns a tuple with the LastRatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRatedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetLastRatedAt(v int32)`

SetLastRatedAt sets LastRatedAt field to given value.

### HasLastRatedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasLastRatedAt() bool`

HasLastRatedAt returns a boolean if a field has been set.

### GetLastViewedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLastViewedAt() interface{}`

GetLastViewedAt returns the LastViewedAt field if non-nil, zero value otherwise.

### GetLastViewedAtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLastViewedAtOk() (*interface{}, bool)`

GetLastViewedAtOk returns a tuple with the LastViewedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastViewedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetLastViewedAt(v interface{})`

SetLastViewedAt sets LastViewedAt field to given value.

### HasLastViewedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasLastViewedAt() bool`

HasLastViewedAt returns a boolean if a field has been set.

### GetLeafCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLeafCount() int32`

GetLeafCount returns the LeafCount field if non-nil, zero value otherwise.

### GetLeafCountOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLeafCountOk() (*int32, bool)`

GetLeafCountOk returns a tuple with the LeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeafCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetLeafCount(v int32)`

SetLeafCount sets LeafCount field to given value.

### HasLeafCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasLeafCount() bool`

HasLeafCount returns a boolean if a field has been set.

### GetOriginallyAvailableAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetOriginallyAvailableAt() string`

GetOriginallyAvailableAt returns the OriginallyAvailableAt field if non-nil, zero value otherwise.

### GetOriginallyAvailableAtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetOriginallyAvailableAtOk() (*string, bool)`

GetOriginallyAvailableAtOk returns a tuple with the OriginallyAvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginallyAvailableAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetOriginallyAvailableAt(v string)`

SetOriginallyAvailableAt sets OriginallyAvailableAt field to given value.

### HasOriginallyAvailableAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasOriginallyAvailableAt() bool`

HasOriginallyAvailableAt returns a boolean if a field has been set.

### GetOriginalTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetOriginalTitle() string`

GetOriginalTitle returns the OriginalTitle field if non-nil, zero value otherwise.

### GetOriginalTitleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetOriginalTitleOk() (*string, bool)`

GetOriginalTitleOk returns a tuple with the OriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetOriginalTitle(v string)`

SetOriginalTitle sets OriginalTitle field to given value.

### HasOriginalTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasOriginalTitle() bool`

HasOriginalTitle returns a boolean if a field has been set.

### GetParentGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentGuid() string`

GetParentGuid returns the ParentGuid field if non-nil, zero value otherwise.

### GetParentGuidOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentGuidOk() (*string, bool)`

GetParentGuidOk returns a tuple with the ParentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentGuid(v string)`

SetParentGuid sets ParentGuid field to given value.

### HasParentGuid

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentGuid() bool`

HasParentGuid returns a boolean if a field has been set.

### GetParentHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentHero() string`

GetParentHero returns the ParentHero field if non-nil, zero value otherwise.

### GetParentHeroOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentHeroOk() (*string, bool)`

GetParentHeroOk returns a tuple with the ParentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentHero(v string)`

SetParentHero sets ParentHero field to given value.

### HasParentHero

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentHero() bool`

HasParentHero returns a boolean if a field has been set.

### GetParentIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentIndex() int32`

GetParentIndex returns the ParentIndex field if non-nil, zero value otherwise.

### GetParentIndexOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentIndexOk() (*int32, bool)`

GetParentIndexOk returns a tuple with the ParentIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentIndex(v int32)`

SetParentIndex sets ParentIndex field to given value.

### HasParentIndex

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentIndex() bool`

HasParentIndex returns a boolean if a field has been set.

### GetParentKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentKey() string`

GetParentKey returns the ParentKey field if non-nil, zero value otherwise.

### GetParentKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentKeyOk() (*string, bool)`

GetParentKeyOk returns a tuple with the ParentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentKey(v string)`

SetParentKey sets ParentKey field to given value.

### HasParentKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentKey() bool`

HasParentKey returns a boolean if a field has been set.

### GetParentRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentRatingKey() string`

GetParentRatingKey returns the ParentRatingKey field if non-nil, zero value otherwise.

### GetParentRatingKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentRatingKeyOk() (*string, bool)`

GetParentRatingKeyOk returns a tuple with the ParentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentRatingKey(v string)`

SetParentRatingKey sets ParentRatingKey field to given value.

### HasParentRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentRatingKey() bool`

HasParentRatingKey returns a boolean if a field has been set.

### GetParentThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentThumb() string`

GetParentThumb returns the ParentThumb field if non-nil, zero value otherwise.

### GetParentThumbOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentThumbOk() (*string, bool)`

GetParentThumbOk returns a tuple with the ParentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentThumb(v string)`

SetParentThumb sets ParentThumb field to given value.

### HasParentThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentThumb() bool`

HasParentThumb returns a boolean if a field has been set.

### GetParentTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentTitle() string`

GetParentTitle returns the ParentTitle field if non-nil, zero value otherwise.

### GetParentTitleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetParentTitleOk() (*string, bool)`

GetParentTitleOk returns a tuple with the ParentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetParentTitle(v string)`

SetParentTitle sets ParentTitle field to given value.

### HasParentTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasParentTitle() bool`

HasParentTitle returns a boolean if a field has been set.

### GetPlaylistItemID

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetPlaylistItemID() int32`

GetPlaylistItemID returns the PlaylistItemID field if non-nil, zero value otherwise.

### GetPlaylistItemIDOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetPlaylistItemIDOk() (*int32, bool)`

GetPlaylistItemIDOk returns a tuple with the PlaylistItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylistItemID

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetPlaylistItemID(v int32)`

SetPlaylistItemID sets PlaylistItemID field to given value.

### HasPlaylistItemID

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasPlaylistItemID() bool`

HasPlaylistItemID returns a boolean if a field has been set.

### GetPrimaryExtraKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetPrimaryExtraKey() string`

GetPrimaryExtraKey returns the PrimaryExtraKey field if non-nil, zero value otherwise.

### GetPrimaryExtraKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetPrimaryExtraKeyOk() (*string, bool)`

GetPrimaryExtraKeyOk returns a tuple with the PrimaryExtraKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryExtraKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetPrimaryExtraKey(v string)`

SetPrimaryExtraKey sets PrimaryExtraKey field to given value.

### HasPrimaryExtraKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasPrimaryExtraKey() bool`

HasPrimaryExtraKey returns a boolean if a field has been set.

### GetPrompt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetPrompt() string`

GetPrompt returns the Prompt field if non-nil, zero value otherwise.

### GetPromptOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetPromptOk() (*string, bool)`

GetPromptOk returns a tuple with the Prompt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrompt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetPrompt(v string)`

SetPrompt sets Prompt field to given value.

### HasPrompt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasPrompt() bool`

HasPrompt returns a boolean if a field has been set.

### GetRatingCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingCount() int32`

GetRatingCount returns the RatingCount field if non-nil, zero value otherwise.

### GetRatingCountOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingCountOk() (*int32, bool)`

GetRatingCountOk returns a tuple with the RatingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetRatingCount(v int32)`

SetRatingCount sets RatingCount field to given value.

### HasRatingCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasRatingCount() bool`

HasRatingCount returns a boolean if a field has been set.

### GetRatingImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingImage() string`

GetRatingImage returns the RatingImage field if non-nil, zero value otherwise.

### GetRatingImageOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingImageOk() (*string, bool)`

GetRatingImageOk returns a tuple with the RatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetRatingImage(v string)`

SetRatingImage sets RatingImage field to given value.

### HasRatingImage

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasRatingImage() bool`

HasRatingImage returns a boolean if a field has been set.

### GetRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetSort

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSort() []Sort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSortOk() (*[]Sort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSort(v []Sort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetSearch

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSearch() bool`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSearchOk() (*bool, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSearch(v bool)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSearch() bool`

HasSearch returns a boolean if a field has been set.

### GetSecondary

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSecondary() bool`

GetSecondary returns the Secondary field if non-nil, zero value otherwise.

### GetSecondaryOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSecondaryOk() (*bool, bool)`

GetSecondaryOk returns a tuple with the Secondary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondary

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSecondary(v bool)`

SetSecondary sets Secondary field to given value.

### HasSecondary

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSecondary() bool`

HasSecondary returns a boolean if a field has been set.

### GetSkipChildren

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSkipChildren() MetaItemSkipChildren`

GetSkipChildren returns the SkipChildren field if non-nil, zero value otherwise.

### GetSkipChildrenOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSkipChildrenOk() (*MetaItemSkipChildren, bool)`

GetSkipChildrenOk returns a tuple with the SkipChildren field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipChildren

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSkipChildren(v MetaItemSkipChildren)`

SetSkipChildren sets SkipChildren field to given value.

### HasSkipChildren

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSkipChildren() bool`

HasSkipChildren returns a boolean if a field has been set.

### GetSkipParent

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSkipParent() MetaItemSkipParent`

GetSkipParent returns the SkipParent field if non-nil, zero value otherwise.

### GetSkipParentOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSkipParentOk() (*MetaItemSkipParent, bool)`

GetSkipParentOk returns a tuple with the SkipParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipParent

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSkipParent(v MetaItemSkipParent)`

SetSkipParent sets SkipParent field to given value.

### HasSkipParent

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSkipParent() bool`

HasSkipParent returns a boolean if a field has been set.

### GetSlug

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetSourceURI

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSourceURI() string`

GetSourceURI returns the SourceURI field if non-nil, zero value otherwise.

### GetSourceURIOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSourceURIOk() (*string, bool)`

GetSourceURIOk returns a tuple with the SourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceURI

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSourceURI(v string)`

SetSourceURI sets SourceURI field to given value.

### HasSourceURI

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSourceURI() bool`

HasSourceURI returns a boolean if a field has been set.

### GetStudio

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetStudio() string`

GetStudio returns the Studio field if non-nil, zero value otherwise.

### GetStudioOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetStudioOk() (*string, bool)`

GetStudioOk returns a tuple with the Studio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStudio

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetStudio(v string)`

SetStudio sets Studio field to given value.

### HasStudio

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasStudio() bool`

HasStudio returns a boolean if a field has been set.

### GetSubtype

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetSummary

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTagline

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetTheme

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTheme() string`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetThemeOk() (*string, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetTheme(v string)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetThumbBlurHash

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetThumbBlurHash() string`

GetThumbBlurHash returns the ThumbBlurHash field if non-nil, zero value otherwise.

### GetThumbBlurHashOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetThumbBlurHashOk() (*string, bool)`

GetThumbBlurHashOk returns a tuple with the ThumbBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbBlurHash

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetThumbBlurHash(v string)`

SetThumbBlurHash sets ThumbBlurHash field to given value.

### HasThumbBlurHash

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasThumbBlurHash() bool`

HasThumbBlurHash returns a boolean if a field has been set.

### GetTitleSort

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTitleSort() string`

GetTitleSort returns the TitleSort field if non-nil, zero value otherwise.

### GetTitleSortOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetTitleSortOk() (*string, bool)`

GetTitleSortOk returns a tuple with the TitleSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSort

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetTitleSort(v string)`

SetTitleSort sets TitleSort field to given value.

### HasTitleSort

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasTitleSort() bool`

HasTitleSort returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUseOriginalTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUseOriginalTitle() MetaItemUseOriginalTitle`

GetUseOriginalTitle returns the UseOriginalTitle field if non-nil, zero value otherwise.

### GetUseOriginalTitleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUseOriginalTitleOk() (*MetaItemUseOriginalTitle, bool)`

GetUseOriginalTitleOk returns a tuple with the UseOriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseOriginalTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetUseOriginalTitle(v MetaItemUseOriginalTitle)`

SetUseOriginalTitle sets UseOriginalTitle field to given value.

### HasUseOriginalTitle

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasUseOriginalTitle() bool`

HasUseOriginalTitle returns a boolean if a field has been set.

### GetUserRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUserRating() float32`

GetUserRating returns the UserRating field if non-nil, zero value otherwise.

### GetUserRatingOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUserRatingOk() (*float32, bool)`

GetUserRatingOk returns a tuple with the UserRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetUserRating(v float32)`

SetUserRating sets UserRating field to given value.

### HasUserRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasUserRating() bool`

HasUserRating returns a boolean if a field has been set.

### GetViewCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetViewCount() int32`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetViewCountOk() (*int32, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetViewCount(v int32)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### GetViewedLeafCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetViewedLeafCount() int32`

GetViewedLeafCount returns the ViewedLeafCount field if non-nil, zero value otherwise.

### GetViewedLeafCountOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetViewedLeafCountOk() (*int32, bool)`

GetViewedLeafCountOk returns a tuple with the ViewedLeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewedLeafCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetViewedLeafCount(v int32)`

SetViewedLeafCount sets ViewedLeafCount field to given value.

### HasViewedLeafCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasViewedLeafCount() bool`

HasViewedLeafCount returns a boolean if a field has been set.

### GetViewOffset

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetViewOffset() int32`

GetViewOffset returns the ViewOffset field if non-nil, zero value otherwise.

### GetViewOffsetOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetViewOffsetOk() (*int32, bool)`

GetViewOffsetOk returns a tuple with the ViewOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewOffset

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetViewOffset(v int32)`

SetViewOffset sets ViewOffset field to given value.

### HasViewOffset

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasViewOffset() bool`

HasViewOffset returns a boolean if a field has been set.

### GetYear

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetYear(v int32)`

SetYear sets Year field to given value.

### HasYear

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasYear() bool`

HasYear returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLibrarySectionID() int64`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetLibrarySectionIDOk() (*int64, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetLibrarySectionID(v int64)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetSkipCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSkipCount() int32`

GetSkipCount returns the SkipCount field if non-nil, zero value otherwise.

### GetSkipCountOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetSkipCountOk() (*int32, bool)`

GetSkipCountOk returns a tuple with the SkipCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetSkipCount(v int32)`

SetSkipCount sets SkipCount field to given value.

### HasSkipCount

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasSkipCount() bool`

HasSkipCount returns a boolean if a field has been set.

### GetMusicAnalysisVersion

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetMusicAnalysisVersion() int32`

GetMusicAnalysisVersion returns the MusicAnalysisVersion field if non-nil, zero value otherwise.

### GetMusicAnalysisVersionOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetMusicAnalysisVersionOk() (*int32, bool)`

GetMusicAnalysisVersionOk returns a tuple with the MusicAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysisVersion

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetMusicAnalysisVersion(v int32)`

SetMusicAnalysisVersion sets MusicAnalysisVersion field to given value.

### HasMusicAnalysisVersion

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasMusicAnalysisVersion() bool`

HasMusicAnalysisVersion returns a boolean if a field has been set.

### GetAutotag

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAutotag() []Tag`

GetAutotag returns the Autotag field if non-nil, zero value otherwise.

### GetAutotagOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetAutotagOk() (*[]Tag, bool)`

GetAutotagOk returns a tuple with the Autotag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutotag

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetAutotag(v []Tag)`

SetAutotag sets Autotag field to given value.

### HasAutotag

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasAutotag() bool`

HasAutotag returns a boolean if a field has been set.

### GetCountry

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetCountry() []Tag`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetCountryOk() (*[]Tag, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetCountry(v []Tag)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetDirector

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetDirector() []Tag`

GetDirector returns the Director field if non-nil, zero value otherwise.

### GetDirectorOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetDirectorOk() (*[]Tag, bool)`

GetDirectorOk returns a tuple with the Director field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirector

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetDirector(v []Tag)`

SetDirector sets Director field to given value.

### HasDirector

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasDirector() bool`

HasDirector returns a boolean if a field has been set.

### GetGenre

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGenre() []Tag`

GetGenre returns the Genre field if non-nil, zero value otherwise.

### GetGenreOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetGenreOk() (*[]Tag, bool)`

GetGenreOk returns a tuple with the Genre field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenre

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetGenre(v []Tag)`

SetGenre sets Genre field to given value.

### HasGenre

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasGenre() bool`

HasGenre returns a boolean if a field has been set.

### GetMedia

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetMedia() []Media`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetMediaOk() (*[]Media, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetMedia(v []Media)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetRatingValue

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingValue() float32`

GetRatingValue returns the RatingValue field if non-nil, zero value otherwise.

### GetRatingValueOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRatingValueOk() (*float32, bool)`

GetRatingValueOk returns a tuple with the RatingValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingValue

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetRatingValue(v float32)`

SetRatingValue sets RatingValue field to given value.

### HasRatingValue

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasRatingValue() bool`

HasRatingValue returns a boolean if a field has been set.

### GetUpperRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUpperRating() []Tag`

GetUpperRating returns the UpperRating field if non-nil, zero value otherwise.

### GetUpperRatingOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetUpperRatingOk() (*[]Tag, bool)`

GetUpperRatingOk returns a tuple with the UpperRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetUpperRating(v []Tag)`

SetUpperRating sets UpperRating field to given value.

### HasUpperRating

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasUpperRating() bool`

HasUpperRating returns a boolean if a field has been set.

### GetRole

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRole() []Tag`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetRoleOk() (*[]Tag, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetRole(v []Tag)`

SetRole sets Role field to given value.

### HasRole

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetWriter

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetWriter() []Tag`

GetWriter returns the Writer field if non-nil, zero value otherwise.

### GetWriterOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetWriterOk() (*[]Tag, bool)`

GetWriterOk returns a tuple with the Writer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriter

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetWriter(v []Tag)`

SetWriter sets Writer field to given value.

### HasWriter

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasWriter() bool`

HasWriter returns a boolean if a field has been set.

### GetProcessingState

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetProcessingState() GeneratorProcessingState`

GetProcessingState returns the ProcessingState field if non-nil, zero value otherwise.

### GetProcessingStateOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetProcessingStateOk() (*GeneratorProcessingState, bool)`

GetProcessingStateOk returns a tuple with the ProcessingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessingState

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetProcessingState(v GeneratorProcessingState)`

SetProcessingState sets ProcessingState field to given value.

### HasProcessingState

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasProcessingState() bool`

HasProcessingState returns a boolean if a field has been set.

### GetProcessingStateContext

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetProcessingStateContext() GeneratorProcessingStateContext`

GetProcessingStateContext returns the ProcessingStateContext field if non-nil, zero value otherwise.

### GetProcessingStateContextOk

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) GetProcessingStateContextOk() (*GeneratorProcessingStateContext, bool)`

GetProcessingStateContextOk returns a tuple with the ProcessingStateContext field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessingStateContext

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) SetProcessingStateContext(v GeneratorProcessingStateContext)`

SetProcessingStateContext sets ProcessingStateContext field to given value.

### HasProcessingStateContext

`func (o *GeneratorItemsResponseMediaContainerAllOfMetadata) HasProcessingStateContext() bool`

HasProcessingStateContext returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


