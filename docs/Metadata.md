# Metadata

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

## Methods

### NewMetadata

`func NewMetadata() *Metadata`

NewMetadata instantiates a new Metadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataWithDefaults

`func NewMetadataWithDefaults() *Metadata`

NewMetadataWithDefaults instantiates a new Metadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *Metadata) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Metadata) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Metadata) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Metadata) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *Metadata) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Metadata) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Metadata) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Metadata) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAbsoluteIndex

`func (o *Metadata) GetAbsoluteIndex() int32`

GetAbsoluteIndex returns the AbsoluteIndex field if non-nil, zero value otherwise.

### GetAbsoluteIndexOk

`func (o *Metadata) GetAbsoluteIndexOk() (*int32, bool)`

GetAbsoluteIndexOk returns a tuple with the AbsoluteIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbsoluteIndex

`func (o *Metadata) SetAbsoluteIndex(v int32)`

SetAbsoluteIndex sets AbsoluteIndex field to given value.

### HasAbsoluteIndex

`func (o *Metadata) HasAbsoluteIndex() bool`

HasAbsoluteIndex returns a boolean if a field has been set.

### GetAddedAt

`func (o *Metadata) GetAddedAt() int64`

GetAddedAt returns the AddedAt field if non-nil, zero value otherwise.

### GetAddedAtOk

`func (o *Metadata) GetAddedAtOk() (*int64, bool)`

GetAddedAtOk returns a tuple with the AddedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedAt

`func (o *Metadata) SetAddedAt(v int64)`

SetAddedAt sets AddedAt field to given value.

### HasAddedAt

`func (o *Metadata) HasAddedAt() bool`

HasAddedAt returns a boolean if a field has been set.

### GetArt

`func (o *Metadata) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *Metadata) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *Metadata) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *Metadata) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetArtBlurHash

`func (o *Metadata) GetArtBlurHash() string`

GetArtBlurHash returns the ArtBlurHash field if non-nil, zero value otherwise.

### GetArtBlurHashOk

`func (o *Metadata) GetArtBlurHashOk() (*string, bool)`

GetArtBlurHashOk returns a tuple with the ArtBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtBlurHash

`func (o *Metadata) SetArtBlurHash(v string)`

SetArtBlurHash sets ArtBlurHash field to given value.

### HasArtBlurHash

`func (o *Metadata) HasArtBlurHash() bool`

HasArtBlurHash returns a boolean if a field has been set.

### GetAudienceRating

`func (o *Metadata) GetAudienceRating() float32`

GetAudienceRating returns the AudienceRating field if non-nil, zero value otherwise.

### GetAudienceRatingOk

`func (o *Metadata) GetAudienceRatingOk() (*float32, bool)`

GetAudienceRatingOk returns a tuple with the AudienceRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRating

`func (o *Metadata) SetAudienceRating(v float32)`

SetAudienceRating sets AudienceRating field to given value.

### HasAudienceRating

`func (o *Metadata) HasAudienceRating() bool`

HasAudienceRating returns a boolean if a field has been set.

### GetAudienceRatingImage

`func (o *Metadata) GetAudienceRatingImage() string`

GetAudienceRatingImage returns the AudienceRatingImage field if non-nil, zero value otherwise.

### GetAudienceRatingImageOk

`func (o *Metadata) GetAudienceRatingImageOk() (*string, bool)`

GetAudienceRatingImageOk returns a tuple with the AudienceRatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRatingImage

`func (o *Metadata) SetAudienceRatingImage(v string)`

SetAudienceRatingImage sets AudienceRatingImage field to given value.

### HasAudienceRatingImage

`func (o *Metadata) HasAudienceRatingImage() bool`

HasAudienceRatingImage returns a boolean if a field has been set.

### GetBanner

`func (o *Metadata) GetBanner() string`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *Metadata) GetBannerOk() (*string, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *Metadata) SetBanner(v string)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *Metadata) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### GetChapterSource

`func (o *Metadata) GetChapterSource() string`

GetChapterSource returns the ChapterSource field if non-nil, zero value otherwise.

### GetChapterSourceOk

`func (o *Metadata) GetChapterSourceOk() (*string, bool)`

GetChapterSourceOk returns a tuple with the ChapterSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChapterSource

`func (o *Metadata) SetChapterSource(v string)`

SetChapterSource sets ChapterSource field to given value.

### HasChapterSource

`func (o *Metadata) HasChapterSource() bool`

HasChapterSource returns a boolean if a field has been set.

### GetChildCount

`func (o *Metadata) GetChildCount() int32`

GetChildCount returns the ChildCount field if non-nil, zero value otherwise.

### GetChildCountOk

`func (o *Metadata) GetChildCountOk() (*int32, bool)`

GetChildCountOk returns a tuple with the ChildCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildCount

`func (o *Metadata) SetChildCount(v int32)`

SetChildCount sets ChildCount field to given value.

### HasChildCount

`func (o *Metadata) HasChildCount() bool`

HasChildCount returns a boolean if a field has been set.

### GetComposite

`func (o *Metadata) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *Metadata) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *Metadata) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *Metadata) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetContentRating

`func (o *Metadata) GetContentRating() string`

GetContentRating returns the ContentRating field if non-nil, zero value otherwise.

### GetContentRatingOk

`func (o *Metadata) GetContentRatingOk() (*string, bool)`

GetContentRatingOk returns a tuple with the ContentRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRating

`func (o *Metadata) SetContentRating(v string)`

SetContentRating sets ContentRating field to given value.

### HasContentRating

`func (o *Metadata) HasContentRating() bool`

HasContentRating returns a boolean if a field has been set.

### GetDistance

`func (o *Metadata) GetDistance() int32`

GetDistance returns the Distance field if non-nil, zero value otherwise.

### GetDistanceOk

`func (o *Metadata) GetDistanceOk() (*int32, bool)`

GetDistanceOk returns a tuple with the Distance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistance

`func (o *Metadata) SetDistance(v int32)`

SetDistance sets Distance field to given value.

### HasDistance

`func (o *Metadata) HasDistance() bool`

HasDistance returns a boolean if a field has been set.

### GetDuration

`func (o *Metadata) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *Metadata) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *Metadata) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *Metadata) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEditionTitle

`func (o *Metadata) GetEditionTitle() string`

GetEditionTitle returns the EditionTitle field if non-nil, zero value otherwise.

### GetEditionTitleOk

`func (o *Metadata) GetEditionTitleOk() (*string, bool)`

GetEditionTitleOk returns a tuple with the EditionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditionTitle

`func (o *Metadata) SetEditionTitle(v string)`

SetEditionTitle sets EditionTitle field to given value.

### HasEditionTitle

`func (o *Metadata) HasEditionTitle() bool`

HasEditionTitle returns a boolean if a field has been set.

### GetEnableCreditsMarkerGeneration

`func (o *Metadata) GetEnableCreditsMarkerGeneration() bool`

GetEnableCreditsMarkerGeneration returns the EnableCreditsMarkerGeneration field if non-nil, zero value otherwise.

### GetEnableCreditsMarkerGenerationOk

`func (o *Metadata) GetEnableCreditsMarkerGenerationOk() (*bool, bool)`

GetEnableCreditsMarkerGenerationOk returns a tuple with the EnableCreditsMarkerGeneration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCreditsMarkerGeneration

`func (o *Metadata) SetEnableCreditsMarkerGeneration(v bool)`

SetEnableCreditsMarkerGeneration sets EnableCreditsMarkerGeneration field to given value.

### HasEnableCreditsMarkerGeneration

`func (o *Metadata) HasEnableCreditsMarkerGeneration() bool`

HasEnableCreditsMarkerGeneration returns a boolean if a field has been set.

### GetFilter

`func (o *Metadata) GetFilter() []Filter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *Metadata) GetFilterOk() (*[]Filter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *Metadata) SetFilter(v []Filter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *Metadata) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGrandparentArt

`func (o *Metadata) GetGrandparentArt() string`

GetGrandparentArt returns the GrandparentArt field if non-nil, zero value otherwise.

### GetGrandparentArtOk

`func (o *Metadata) GetGrandparentArtOk() (*string, bool)`

GetGrandparentArtOk returns a tuple with the GrandparentArt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentArt

`func (o *Metadata) SetGrandparentArt(v string)`

SetGrandparentArt sets GrandparentArt field to given value.

### HasGrandparentArt

`func (o *Metadata) HasGrandparentArt() bool`

HasGrandparentArt returns a boolean if a field has been set.

### GetGrandparentGuid

`func (o *Metadata) GetGrandparentGuid() string`

GetGrandparentGuid returns the GrandparentGuid field if non-nil, zero value otherwise.

### GetGrandparentGuidOk

`func (o *Metadata) GetGrandparentGuidOk() (*string, bool)`

GetGrandparentGuidOk returns a tuple with the GrandparentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentGuid

`func (o *Metadata) SetGrandparentGuid(v string)`

SetGrandparentGuid sets GrandparentGuid field to given value.

### HasGrandparentGuid

`func (o *Metadata) HasGrandparentGuid() bool`

HasGrandparentGuid returns a boolean if a field has been set.

### GetGrandparentHero

`func (o *Metadata) GetGrandparentHero() string`

GetGrandparentHero returns the GrandparentHero field if non-nil, zero value otherwise.

### GetGrandparentHeroOk

`func (o *Metadata) GetGrandparentHeroOk() (*string, bool)`

GetGrandparentHeroOk returns a tuple with the GrandparentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentHero

`func (o *Metadata) SetGrandparentHero(v string)`

SetGrandparentHero sets GrandparentHero field to given value.

### HasGrandparentHero

`func (o *Metadata) HasGrandparentHero() bool`

HasGrandparentHero returns a boolean if a field has been set.

### GetGrandparentKey

`func (o *Metadata) GetGrandparentKey() string`

GetGrandparentKey returns the GrandparentKey field if non-nil, zero value otherwise.

### GetGrandparentKeyOk

`func (o *Metadata) GetGrandparentKeyOk() (*string, bool)`

GetGrandparentKeyOk returns a tuple with the GrandparentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentKey

`func (o *Metadata) SetGrandparentKey(v string)`

SetGrandparentKey sets GrandparentKey field to given value.

### HasGrandparentKey

`func (o *Metadata) HasGrandparentKey() bool`

HasGrandparentKey returns a boolean if a field has been set.

### GetGrandparentRatingKey

`func (o *Metadata) GetGrandparentRatingKey() string`

GetGrandparentRatingKey returns the GrandparentRatingKey field if non-nil, zero value otherwise.

### GetGrandparentRatingKeyOk

`func (o *Metadata) GetGrandparentRatingKeyOk() (*string, bool)`

GetGrandparentRatingKeyOk returns a tuple with the GrandparentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentRatingKey

`func (o *Metadata) SetGrandparentRatingKey(v string)`

SetGrandparentRatingKey sets GrandparentRatingKey field to given value.

### HasGrandparentRatingKey

`func (o *Metadata) HasGrandparentRatingKey() bool`

HasGrandparentRatingKey returns a boolean if a field has been set.

### GetGrandparentTheme

`func (o *Metadata) GetGrandparentTheme() string`

GetGrandparentTheme returns the GrandparentTheme field if non-nil, zero value otherwise.

### GetGrandparentThemeOk

`func (o *Metadata) GetGrandparentThemeOk() (*string, bool)`

GetGrandparentThemeOk returns a tuple with the GrandparentTheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTheme

`func (o *Metadata) SetGrandparentTheme(v string)`

SetGrandparentTheme sets GrandparentTheme field to given value.

### HasGrandparentTheme

`func (o *Metadata) HasGrandparentTheme() bool`

HasGrandparentTheme returns a boolean if a field has been set.

### GetGrandparentThumb

`func (o *Metadata) GetGrandparentThumb() string`

GetGrandparentThumb returns the GrandparentThumb field if non-nil, zero value otherwise.

### GetGrandparentThumbOk

`func (o *Metadata) GetGrandparentThumbOk() (*string, bool)`

GetGrandparentThumbOk returns a tuple with the GrandparentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentThumb

`func (o *Metadata) SetGrandparentThumb(v string)`

SetGrandparentThumb sets GrandparentThumb field to given value.

### HasGrandparentThumb

`func (o *Metadata) HasGrandparentThumb() bool`

HasGrandparentThumb returns a boolean if a field has been set.

### GetGrandparentTitle

`func (o *Metadata) GetGrandparentTitle() string`

GetGrandparentTitle returns the GrandparentTitle field if non-nil, zero value otherwise.

### GetGrandparentTitleOk

`func (o *Metadata) GetGrandparentTitleOk() (*string, bool)`

GetGrandparentTitleOk returns a tuple with the GrandparentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTitle

`func (o *Metadata) SetGrandparentTitle(v string)`

SetGrandparentTitle sets GrandparentTitle field to given value.

### HasGrandparentTitle

`func (o *Metadata) HasGrandparentTitle() bool`

HasGrandparentTitle returns a boolean if a field has been set.

### GetGuidValue

`func (o *Metadata) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *Metadata) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *Metadata) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *Metadata) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetUpperGuid

`func (o *Metadata) GetUpperGuid() []ExternalGuid`

GetUpperGuid returns the UpperGuid field if non-nil, zero value otherwise.

### GetUpperGuidOk

`func (o *Metadata) GetUpperGuidOk() (*[]ExternalGuid, bool)`

GetUpperGuidOk returns a tuple with the UpperGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperGuid

`func (o *Metadata) SetUpperGuid(v []ExternalGuid)`

SetUpperGuid sets UpperGuid field to given value.

### HasUpperGuid

`func (o *Metadata) HasUpperGuid() bool`

HasUpperGuid returns a boolean if a field has been set.

### GetHero

`func (o *Metadata) GetHero() string`

GetHero returns the Hero field if non-nil, zero value otherwise.

### GetHeroOk

`func (o *Metadata) GetHeroOk() (*string, bool)`

GetHeroOk returns a tuple with the Hero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHero

`func (o *Metadata) SetHero(v string)`

SetHero sets Hero field to given value.

### HasHero

`func (o *Metadata) HasHero() bool`

HasHero returns a boolean if a field has been set.

### GetImage

`func (o *Metadata) GetImage() []Image`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *Metadata) GetImageOk() (*[]Image, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *Metadata) SetImage(v []Image)`

SetImage sets Image field to given value.

### HasImage

`func (o *Metadata) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetIndex

`func (o *Metadata) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *Metadata) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *Metadata) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *Metadata) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetKey

`func (o *Metadata) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *Metadata) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *Metadata) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *Metadata) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageOverride

`func (o *Metadata) GetLanguageOverride() string`

GetLanguageOverride returns the LanguageOverride field if non-nil, zero value otherwise.

### GetLanguageOverrideOk

`func (o *Metadata) GetLanguageOverrideOk() (*string, bool)`

GetLanguageOverrideOk returns a tuple with the LanguageOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageOverride

`func (o *Metadata) SetLanguageOverride(v string)`

SetLanguageOverride sets LanguageOverride field to given value.

### HasLanguageOverride

`func (o *Metadata) HasLanguageOverride() bool`

HasLanguageOverride returns a boolean if a field has been set.

### GetLastRatedAt

`func (o *Metadata) GetLastRatedAt() int32`

GetLastRatedAt returns the LastRatedAt field if non-nil, zero value otherwise.

### GetLastRatedAtOk

`func (o *Metadata) GetLastRatedAtOk() (*int32, bool)`

GetLastRatedAtOk returns a tuple with the LastRatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRatedAt

`func (o *Metadata) SetLastRatedAt(v int32)`

SetLastRatedAt sets LastRatedAt field to given value.

### HasLastRatedAt

`func (o *Metadata) HasLastRatedAt() bool`

HasLastRatedAt returns a boolean if a field has been set.

### GetLastViewedAt

`func (o *Metadata) GetLastViewedAt() interface{}`

GetLastViewedAt returns the LastViewedAt field if non-nil, zero value otherwise.

### GetLastViewedAtOk

`func (o *Metadata) GetLastViewedAtOk() (*interface{}, bool)`

GetLastViewedAtOk returns a tuple with the LastViewedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastViewedAt

`func (o *Metadata) SetLastViewedAt(v interface{})`

SetLastViewedAt sets LastViewedAt field to given value.

### HasLastViewedAt

`func (o *Metadata) HasLastViewedAt() bool`

HasLastViewedAt returns a boolean if a field has been set.

### GetLeafCount

`func (o *Metadata) GetLeafCount() int32`

GetLeafCount returns the LeafCount field if non-nil, zero value otherwise.

### GetLeafCountOk

`func (o *Metadata) GetLeafCountOk() (*int32, bool)`

GetLeafCountOk returns a tuple with the LeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeafCount

`func (o *Metadata) SetLeafCount(v int32)`

SetLeafCount sets LeafCount field to given value.

### HasLeafCount

`func (o *Metadata) HasLeafCount() bool`

HasLeafCount returns a boolean if a field has been set.

### GetOriginallyAvailableAt

`func (o *Metadata) GetOriginallyAvailableAt() string`

GetOriginallyAvailableAt returns the OriginallyAvailableAt field if non-nil, zero value otherwise.

### GetOriginallyAvailableAtOk

`func (o *Metadata) GetOriginallyAvailableAtOk() (*string, bool)`

GetOriginallyAvailableAtOk returns a tuple with the OriginallyAvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginallyAvailableAt

`func (o *Metadata) SetOriginallyAvailableAt(v string)`

SetOriginallyAvailableAt sets OriginallyAvailableAt field to given value.

### HasOriginallyAvailableAt

`func (o *Metadata) HasOriginallyAvailableAt() bool`

HasOriginallyAvailableAt returns a boolean if a field has been set.

### GetOriginalTitle

`func (o *Metadata) GetOriginalTitle() string`

GetOriginalTitle returns the OriginalTitle field if non-nil, zero value otherwise.

### GetOriginalTitleOk

`func (o *Metadata) GetOriginalTitleOk() (*string, bool)`

GetOriginalTitleOk returns a tuple with the OriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTitle

`func (o *Metadata) SetOriginalTitle(v string)`

SetOriginalTitle sets OriginalTitle field to given value.

### HasOriginalTitle

`func (o *Metadata) HasOriginalTitle() bool`

HasOriginalTitle returns a boolean if a field has been set.

### GetParentGuid

`func (o *Metadata) GetParentGuid() string`

GetParentGuid returns the ParentGuid field if non-nil, zero value otherwise.

### GetParentGuidOk

`func (o *Metadata) GetParentGuidOk() (*string, bool)`

GetParentGuidOk returns a tuple with the ParentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentGuid

`func (o *Metadata) SetParentGuid(v string)`

SetParentGuid sets ParentGuid field to given value.

### HasParentGuid

`func (o *Metadata) HasParentGuid() bool`

HasParentGuid returns a boolean if a field has been set.

### GetParentHero

`func (o *Metadata) GetParentHero() string`

GetParentHero returns the ParentHero field if non-nil, zero value otherwise.

### GetParentHeroOk

`func (o *Metadata) GetParentHeroOk() (*string, bool)`

GetParentHeroOk returns a tuple with the ParentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentHero

`func (o *Metadata) SetParentHero(v string)`

SetParentHero sets ParentHero field to given value.

### HasParentHero

`func (o *Metadata) HasParentHero() bool`

HasParentHero returns a boolean if a field has been set.

### GetParentIndex

`func (o *Metadata) GetParentIndex() int32`

GetParentIndex returns the ParentIndex field if non-nil, zero value otherwise.

### GetParentIndexOk

`func (o *Metadata) GetParentIndexOk() (*int32, bool)`

GetParentIndexOk returns a tuple with the ParentIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentIndex

`func (o *Metadata) SetParentIndex(v int32)`

SetParentIndex sets ParentIndex field to given value.

### HasParentIndex

`func (o *Metadata) HasParentIndex() bool`

HasParentIndex returns a boolean if a field has been set.

### GetParentKey

`func (o *Metadata) GetParentKey() string`

GetParentKey returns the ParentKey field if non-nil, zero value otherwise.

### GetParentKeyOk

`func (o *Metadata) GetParentKeyOk() (*string, bool)`

GetParentKeyOk returns a tuple with the ParentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentKey

`func (o *Metadata) SetParentKey(v string)`

SetParentKey sets ParentKey field to given value.

### HasParentKey

`func (o *Metadata) HasParentKey() bool`

HasParentKey returns a boolean if a field has been set.

### GetParentRatingKey

`func (o *Metadata) GetParentRatingKey() string`

GetParentRatingKey returns the ParentRatingKey field if non-nil, zero value otherwise.

### GetParentRatingKeyOk

`func (o *Metadata) GetParentRatingKeyOk() (*string, bool)`

GetParentRatingKeyOk returns a tuple with the ParentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentRatingKey

`func (o *Metadata) SetParentRatingKey(v string)`

SetParentRatingKey sets ParentRatingKey field to given value.

### HasParentRatingKey

`func (o *Metadata) HasParentRatingKey() bool`

HasParentRatingKey returns a boolean if a field has been set.

### GetParentThumb

`func (o *Metadata) GetParentThumb() string`

GetParentThumb returns the ParentThumb field if non-nil, zero value otherwise.

### GetParentThumbOk

`func (o *Metadata) GetParentThumbOk() (*string, bool)`

GetParentThumbOk returns a tuple with the ParentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentThumb

`func (o *Metadata) SetParentThumb(v string)`

SetParentThumb sets ParentThumb field to given value.

### HasParentThumb

`func (o *Metadata) HasParentThumb() bool`

HasParentThumb returns a boolean if a field has been set.

### GetParentTitle

`func (o *Metadata) GetParentTitle() string`

GetParentTitle returns the ParentTitle field if non-nil, zero value otherwise.

### GetParentTitleOk

`func (o *Metadata) GetParentTitleOk() (*string, bool)`

GetParentTitleOk returns a tuple with the ParentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentTitle

`func (o *Metadata) SetParentTitle(v string)`

SetParentTitle sets ParentTitle field to given value.

### HasParentTitle

`func (o *Metadata) HasParentTitle() bool`

HasParentTitle returns a boolean if a field has been set.

### GetPlaylistItemID

`func (o *Metadata) GetPlaylistItemID() int32`

GetPlaylistItemID returns the PlaylistItemID field if non-nil, zero value otherwise.

### GetPlaylistItemIDOk

`func (o *Metadata) GetPlaylistItemIDOk() (*int32, bool)`

GetPlaylistItemIDOk returns a tuple with the PlaylistItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylistItemID

`func (o *Metadata) SetPlaylistItemID(v int32)`

SetPlaylistItemID sets PlaylistItemID field to given value.

### HasPlaylistItemID

`func (o *Metadata) HasPlaylistItemID() bool`

HasPlaylistItemID returns a boolean if a field has been set.

### GetPrimaryExtraKey

`func (o *Metadata) GetPrimaryExtraKey() string`

GetPrimaryExtraKey returns the PrimaryExtraKey field if non-nil, zero value otherwise.

### GetPrimaryExtraKeyOk

`func (o *Metadata) GetPrimaryExtraKeyOk() (*string, bool)`

GetPrimaryExtraKeyOk returns a tuple with the PrimaryExtraKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryExtraKey

`func (o *Metadata) SetPrimaryExtraKey(v string)`

SetPrimaryExtraKey sets PrimaryExtraKey field to given value.

### HasPrimaryExtraKey

`func (o *Metadata) HasPrimaryExtraKey() bool`

HasPrimaryExtraKey returns a boolean if a field has been set.

### GetPrompt

`func (o *Metadata) GetPrompt() string`

GetPrompt returns the Prompt field if non-nil, zero value otherwise.

### GetPromptOk

`func (o *Metadata) GetPromptOk() (*string, bool)`

GetPromptOk returns a tuple with the Prompt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrompt

`func (o *Metadata) SetPrompt(v string)`

SetPrompt sets Prompt field to given value.

### HasPrompt

`func (o *Metadata) HasPrompt() bool`

HasPrompt returns a boolean if a field has been set.

### GetRatingCount

`func (o *Metadata) GetRatingCount() int32`

GetRatingCount returns the RatingCount field if non-nil, zero value otherwise.

### GetRatingCountOk

`func (o *Metadata) GetRatingCountOk() (*int32, bool)`

GetRatingCountOk returns a tuple with the RatingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingCount

`func (o *Metadata) SetRatingCount(v int32)`

SetRatingCount sets RatingCount field to given value.

### HasRatingCount

`func (o *Metadata) HasRatingCount() bool`

HasRatingCount returns a boolean if a field has been set.

### GetRatingImage

`func (o *Metadata) GetRatingImage() string`

GetRatingImage returns the RatingImage field if non-nil, zero value otherwise.

### GetRatingImageOk

`func (o *Metadata) GetRatingImageOk() (*string, bool)`

GetRatingImageOk returns a tuple with the RatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingImage

`func (o *Metadata) SetRatingImage(v string)`

SetRatingImage sets RatingImage field to given value.

### HasRatingImage

`func (o *Metadata) HasRatingImage() bool`

HasRatingImage returns a boolean if a field has been set.

### GetRatingKey

`func (o *Metadata) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *Metadata) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *Metadata) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *Metadata) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetSort

`func (o *Metadata) GetSort() []Sort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *Metadata) GetSortOk() (*[]Sort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *Metadata) SetSort(v []Sort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *Metadata) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetSearch

`func (o *Metadata) GetSearch() bool`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *Metadata) GetSearchOk() (*bool, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *Metadata) SetSearch(v bool)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *Metadata) HasSearch() bool`

HasSearch returns a boolean if a field has been set.

### GetSecondary

`func (o *Metadata) GetSecondary() bool`

GetSecondary returns the Secondary field if non-nil, zero value otherwise.

### GetSecondaryOk

`func (o *Metadata) GetSecondaryOk() (*bool, bool)`

GetSecondaryOk returns a tuple with the Secondary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondary

`func (o *Metadata) SetSecondary(v bool)`

SetSecondary sets Secondary field to given value.

### HasSecondary

`func (o *Metadata) HasSecondary() bool`

HasSecondary returns a boolean if a field has been set.

### GetSkipChildren

`func (o *Metadata) GetSkipChildren() MetaItemSkipChildren`

GetSkipChildren returns the SkipChildren field if non-nil, zero value otherwise.

### GetSkipChildrenOk

`func (o *Metadata) GetSkipChildrenOk() (*MetaItemSkipChildren, bool)`

GetSkipChildrenOk returns a tuple with the SkipChildren field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipChildren

`func (o *Metadata) SetSkipChildren(v MetaItemSkipChildren)`

SetSkipChildren sets SkipChildren field to given value.

### HasSkipChildren

`func (o *Metadata) HasSkipChildren() bool`

HasSkipChildren returns a boolean if a field has been set.

### GetSkipParent

`func (o *Metadata) GetSkipParent() MetaItemSkipParent`

GetSkipParent returns the SkipParent field if non-nil, zero value otherwise.

### GetSkipParentOk

`func (o *Metadata) GetSkipParentOk() (*MetaItemSkipParent, bool)`

GetSkipParentOk returns a tuple with the SkipParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipParent

`func (o *Metadata) SetSkipParent(v MetaItemSkipParent)`

SetSkipParent sets SkipParent field to given value.

### HasSkipParent

`func (o *Metadata) HasSkipParent() bool`

HasSkipParent returns a boolean if a field has been set.

### GetSlug

`func (o *Metadata) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *Metadata) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *Metadata) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *Metadata) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetSourceURI

`func (o *Metadata) GetSourceURI() string`

GetSourceURI returns the SourceURI field if non-nil, zero value otherwise.

### GetSourceURIOk

`func (o *Metadata) GetSourceURIOk() (*string, bool)`

GetSourceURIOk returns a tuple with the SourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceURI

`func (o *Metadata) SetSourceURI(v string)`

SetSourceURI sets SourceURI field to given value.

### HasSourceURI

`func (o *Metadata) HasSourceURI() bool`

HasSourceURI returns a boolean if a field has been set.

### GetStudio

`func (o *Metadata) GetStudio() string`

GetStudio returns the Studio field if non-nil, zero value otherwise.

### GetStudioOk

`func (o *Metadata) GetStudioOk() (*string, bool)`

GetStudioOk returns a tuple with the Studio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStudio

`func (o *Metadata) SetStudio(v string)`

SetStudio sets Studio field to given value.

### HasStudio

`func (o *Metadata) HasStudio() bool`

HasStudio returns a boolean if a field has been set.

### GetSubtype

`func (o *Metadata) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *Metadata) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *Metadata) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *Metadata) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetSummary

`func (o *Metadata) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *Metadata) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *Metadata) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *Metadata) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTagline

`func (o *Metadata) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *Metadata) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *Metadata) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *Metadata) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetTheme

`func (o *Metadata) GetTheme() string`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *Metadata) GetThemeOk() (*string, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *Metadata) SetTheme(v string)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *Metadata) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetThumb

`func (o *Metadata) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *Metadata) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *Metadata) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *Metadata) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetThumbBlurHash

`func (o *Metadata) GetThumbBlurHash() string`

GetThumbBlurHash returns the ThumbBlurHash field if non-nil, zero value otherwise.

### GetThumbBlurHashOk

`func (o *Metadata) GetThumbBlurHashOk() (*string, bool)`

GetThumbBlurHashOk returns a tuple with the ThumbBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbBlurHash

`func (o *Metadata) SetThumbBlurHash(v string)`

SetThumbBlurHash sets ThumbBlurHash field to given value.

### HasThumbBlurHash

`func (o *Metadata) HasThumbBlurHash() bool`

HasThumbBlurHash returns a boolean if a field has been set.

### GetTitleSort

`func (o *Metadata) GetTitleSort() string`

GetTitleSort returns the TitleSort field if non-nil, zero value otherwise.

### GetTitleSortOk

`func (o *Metadata) GetTitleSortOk() (*string, bool)`

GetTitleSortOk returns a tuple with the TitleSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSort

`func (o *Metadata) SetTitleSort(v string)`

SetTitleSort sets TitleSort field to given value.

### HasTitleSort

`func (o *Metadata) HasTitleSort() bool`

HasTitleSort returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *Metadata) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Metadata) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Metadata) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *Metadata) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUseOriginalTitle

`func (o *Metadata) GetUseOriginalTitle() MetaItemUseOriginalTitle`

GetUseOriginalTitle returns the UseOriginalTitle field if non-nil, zero value otherwise.

### GetUseOriginalTitleOk

`func (o *Metadata) GetUseOriginalTitleOk() (*MetaItemUseOriginalTitle, bool)`

GetUseOriginalTitleOk returns a tuple with the UseOriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseOriginalTitle

`func (o *Metadata) SetUseOriginalTitle(v MetaItemUseOriginalTitle)`

SetUseOriginalTitle sets UseOriginalTitle field to given value.

### HasUseOriginalTitle

`func (o *Metadata) HasUseOriginalTitle() bool`

HasUseOriginalTitle returns a boolean if a field has been set.

### GetUserRating

`func (o *Metadata) GetUserRating() float32`

GetUserRating returns the UserRating field if non-nil, zero value otherwise.

### GetUserRatingOk

`func (o *Metadata) GetUserRatingOk() (*float32, bool)`

GetUserRatingOk returns a tuple with the UserRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRating

`func (o *Metadata) SetUserRating(v float32)`

SetUserRating sets UserRating field to given value.

### HasUserRating

`func (o *Metadata) HasUserRating() bool`

HasUserRating returns a boolean if a field has been set.

### GetViewCount

`func (o *Metadata) GetViewCount() int32`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *Metadata) GetViewCountOk() (*int32, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *Metadata) SetViewCount(v int32)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *Metadata) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### GetViewedLeafCount

`func (o *Metadata) GetViewedLeafCount() int32`

GetViewedLeafCount returns the ViewedLeafCount field if non-nil, zero value otherwise.

### GetViewedLeafCountOk

`func (o *Metadata) GetViewedLeafCountOk() (*int32, bool)`

GetViewedLeafCountOk returns a tuple with the ViewedLeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewedLeafCount

`func (o *Metadata) SetViewedLeafCount(v int32)`

SetViewedLeafCount sets ViewedLeafCount field to given value.

### HasViewedLeafCount

`func (o *Metadata) HasViewedLeafCount() bool`

HasViewedLeafCount returns a boolean if a field has been set.

### GetViewOffset

`func (o *Metadata) GetViewOffset() int32`

GetViewOffset returns the ViewOffset field if non-nil, zero value otherwise.

### GetViewOffsetOk

`func (o *Metadata) GetViewOffsetOk() (*int32, bool)`

GetViewOffsetOk returns a tuple with the ViewOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewOffset

`func (o *Metadata) SetViewOffset(v int32)`

SetViewOffset sets ViewOffset field to given value.

### HasViewOffset

`func (o *Metadata) HasViewOffset() bool`

HasViewOffset returns a boolean if a field has been set.

### GetYear

`func (o *Metadata) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *Metadata) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *Metadata) SetYear(v int32)`

SetYear sets Year field to given value.

### HasYear

`func (o *Metadata) HasYear() bool`

HasYear returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *Metadata) GetLibrarySectionID() int64`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *Metadata) GetLibrarySectionIDOk() (*int64, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *Metadata) SetLibrarySectionID(v int64)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *Metadata) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetSkipCount

`func (o *Metadata) GetSkipCount() int32`

GetSkipCount returns the SkipCount field if non-nil, zero value otherwise.

### GetSkipCountOk

`func (o *Metadata) GetSkipCountOk() (*int32, bool)`

GetSkipCountOk returns a tuple with the SkipCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipCount

`func (o *Metadata) SetSkipCount(v int32)`

SetSkipCount sets SkipCount field to given value.

### HasSkipCount

`func (o *Metadata) HasSkipCount() bool`

HasSkipCount returns a boolean if a field has been set.

### GetMusicAnalysisVersion

`func (o *Metadata) GetMusicAnalysisVersion() int32`

GetMusicAnalysisVersion returns the MusicAnalysisVersion field if non-nil, zero value otherwise.

### GetMusicAnalysisVersionOk

`func (o *Metadata) GetMusicAnalysisVersionOk() (*int32, bool)`

GetMusicAnalysisVersionOk returns a tuple with the MusicAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysisVersion

`func (o *Metadata) SetMusicAnalysisVersion(v int32)`

SetMusicAnalysisVersion sets MusicAnalysisVersion field to given value.

### HasMusicAnalysisVersion

`func (o *Metadata) HasMusicAnalysisVersion() bool`

HasMusicAnalysisVersion returns a boolean if a field has been set.

### GetAutotag

`func (o *Metadata) GetAutotag() []Tag`

GetAutotag returns the Autotag field if non-nil, zero value otherwise.

### GetAutotagOk

`func (o *Metadata) GetAutotagOk() (*[]Tag, bool)`

GetAutotagOk returns a tuple with the Autotag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutotag

`func (o *Metadata) SetAutotag(v []Tag)`

SetAutotag sets Autotag field to given value.

### HasAutotag

`func (o *Metadata) HasAutotag() bool`

HasAutotag returns a boolean if a field has been set.

### GetCountry

`func (o *Metadata) GetCountry() []Tag`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *Metadata) GetCountryOk() (*[]Tag, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *Metadata) SetCountry(v []Tag)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *Metadata) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetDirector

`func (o *Metadata) GetDirector() []Tag`

GetDirector returns the Director field if non-nil, zero value otherwise.

### GetDirectorOk

`func (o *Metadata) GetDirectorOk() (*[]Tag, bool)`

GetDirectorOk returns a tuple with the Director field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirector

`func (o *Metadata) SetDirector(v []Tag)`

SetDirector sets Director field to given value.

### HasDirector

`func (o *Metadata) HasDirector() bool`

HasDirector returns a boolean if a field has been set.

### GetGenre

`func (o *Metadata) GetGenre() []Tag`

GetGenre returns the Genre field if non-nil, zero value otherwise.

### GetGenreOk

`func (o *Metadata) GetGenreOk() (*[]Tag, bool)`

GetGenreOk returns a tuple with the Genre field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenre

`func (o *Metadata) SetGenre(v []Tag)`

SetGenre sets Genre field to given value.

### HasGenre

`func (o *Metadata) HasGenre() bool`

HasGenre returns a boolean if a field has been set.

### GetMedia

`func (o *Metadata) GetMedia() []Media`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *Metadata) GetMediaOk() (*[]Media, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *Metadata) SetMedia(v []Media)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *Metadata) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetRatingValue

`func (o *Metadata) GetRatingValue() float32`

GetRatingValue returns the RatingValue field if non-nil, zero value otherwise.

### GetRatingValueOk

`func (o *Metadata) GetRatingValueOk() (*float32, bool)`

GetRatingValueOk returns a tuple with the RatingValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingValue

`func (o *Metadata) SetRatingValue(v float32)`

SetRatingValue sets RatingValue field to given value.

### HasRatingValue

`func (o *Metadata) HasRatingValue() bool`

HasRatingValue returns a boolean if a field has been set.

### GetUpperRating

`func (o *Metadata) GetUpperRating() []Tag`

GetUpperRating returns the UpperRating field if non-nil, zero value otherwise.

### GetUpperRatingOk

`func (o *Metadata) GetUpperRatingOk() (*[]Tag, bool)`

GetUpperRatingOk returns a tuple with the UpperRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperRating

`func (o *Metadata) SetUpperRating(v []Tag)`

SetUpperRating sets UpperRating field to given value.

### HasUpperRating

`func (o *Metadata) HasUpperRating() bool`

HasUpperRating returns a boolean if a field has been set.

### GetRole

`func (o *Metadata) GetRole() []Tag`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *Metadata) GetRoleOk() (*[]Tag, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *Metadata) SetRole(v []Tag)`

SetRole sets Role field to given value.

### HasRole

`func (o *Metadata) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetWriter

`func (o *Metadata) GetWriter() []Tag`

GetWriter returns the Writer field if non-nil, zero value otherwise.

### GetWriterOk

`func (o *Metadata) GetWriterOk() (*[]Tag, bool)`

GetWriterOk returns a tuple with the Writer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriter

`func (o *Metadata) SetWriter(v []Tag)`

SetWriter sets Writer field to given value.

### HasWriter

`func (o *Metadata) HasWriter() bool`

HasWriter returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


