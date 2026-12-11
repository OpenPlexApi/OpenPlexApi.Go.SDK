# ActivePlaybackMetadata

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
**Autotag** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Country** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Director** | Pointer to [**[]SessionTag**](SessionTag.md) |  | [optional] 
**Genre** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Media** | Pointer to [**[]SessionMedia**](SessionMedia.md) |  | [optional] 
**RatingValue** | Pointer to **float32** | When present, the rating for the item. The exact meaning and representation depends on where the rating was sourced from. | [optional] 
**UpperRating** | Pointer to [**[]SessionRating**](SessionRating.md) |  | [optional] 
**Role** | Pointer to [**[]SessionTag**](SessionTag.md) |  | [optional] 
**Writer** | Pointer to [**[]SessionTag**](SessionTag.md) |  | [optional] 
**Player** | Pointer to [**Player**](Player.md) |  | [optional] 
**Session** | Pointer to [**Session**](Session.md) |  | [optional] 
**User** | Pointer to [**User**](User.md) |  | [optional] 
**LibrarySectionID** | Pointer to [**SessionLibrarySectionId**](SessionLibrarySectionId.md) |  | [optional] 
**SkipCount** | Pointer to [**SessionSkipCount**](SessionSkipCount.md) |  | [optional] 
**SessionKey** | Pointer to **string** | Identifier of the active playback session. | [optional] 
**TranscodeSession** | Pointer to [**TranscodeSession**](TranscodeSession.md) |  | [optional] 
**LibrarySectionKey** | Pointer to **string** | Request path of the library section containing the metadata item. | [optional] 
**LibrarySectionTitle** | Pointer to **string** | Display title of the library section. | [optional] 
**GrandparentSlug** | Pointer to **string** | Slug of the item&#39;s grandparent metadata. | [optional] 
**Producer** | Pointer to [**[]SessionTag**](SessionTag.md) |  | [optional] 
**UltraBlurColors** | Pointer to [**[]UltraBlurColors**](UltraBlurColors.md) |  | [optional] 
**MusicAnalysisVersion** | Pointer to **int32** | Analysis version for music items. | [optional] 

## Methods

### NewActivePlaybackMetadata

`func NewActivePlaybackMetadata() *ActivePlaybackMetadata`

NewActivePlaybackMetadata instantiates a new ActivePlaybackMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivePlaybackMetadataWithDefaults

`func NewActivePlaybackMetadataWithDefaults() *ActivePlaybackMetadata`

NewActivePlaybackMetadataWithDefaults instantiates a new ActivePlaybackMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ActivePlaybackMetadata) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ActivePlaybackMetadata) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ActivePlaybackMetadata) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ActivePlaybackMetadata) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *ActivePlaybackMetadata) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ActivePlaybackMetadata) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ActivePlaybackMetadata) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ActivePlaybackMetadata) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAbsoluteIndex

`func (o *ActivePlaybackMetadata) GetAbsoluteIndex() int32`

GetAbsoluteIndex returns the AbsoluteIndex field if non-nil, zero value otherwise.

### GetAbsoluteIndexOk

`func (o *ActivePlaybackMetadata) GetAbsoluteIndexOk() (*int32, bool)`

GetAbsoluteIndexOk returns a tuple with the AbsoluteIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbsoluteIndex

`func (o *ActivePlaybackMetadata) SetAbsoluteIndex(v int32)`

SetAbsoluteIndex sets AbsoluteIndex field to given value.

### HasAbsoluteIndex

`func (o *ActivePlaybackMetadata) HasAbsoluteIndex() bool`

HasAbsoluteIndex returns a boolean if a field has been set.

### GetAddedAt

`func (o *ActivePlaybackMetadata) GetAddedAt() int64`

GetAddedAt returns the AddedAt field if non-nil, zero value otherwise.

### GetAddedAtOk

`func (o *ActivePlaybackMetadata) GetAddedAtOk() (*int64, bool)`

GetAddedAtOk returns a tuple with the AddedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedAt

`func (o *ActivePlaybackMetadata) SetAddedAt(v int64)`

SetAddedAt sets AddedAt field to given value.

### HasAddedAt

`func (o *ActivePlaybackMetadata) HasAddedAt() bool`

HasAddedAt returns a boolean if a field has been set.

### GetArt

`func (o *ActivePlaybackMetadata) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *ActivePlaybackMetadata) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *ActivePlaybackMetadata) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *ActivePlaybackMetadata) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetArtBlurHash

`func (o *ActivePlaybackMetadata) GetArtBlurHash() string`

GetArtBlurHash returns the ArtBlurHash field if non-nil, zero value otherwise.

### GetArtBlurHashOk

`func (o *ActivePlaybackMetadata) GetArtBlurHashOk() (*string, bool)`

GetArtBlurHashOk returns a tuple with the ArtBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtBlurHash

`func (o *ActivePlaybackMetadata) SetArtBlurHash(v string)`

SetArtBlurHash sets ArtBlurHash field to given value.

### HasArtBlurHash

`func (o *ActivePlaybackMetadata) HasArtBlurHash() bool`

HasArtBlurHash returns a boolean if a field has been set.

### GetAudienceRating

`func (o *ActivePlaybackMetadata) GetAudienceRating() float32`

GetAudienceRating returns the AudienceRating field if non-nil, zero value otherwise.

### GetAudienceRatingOk

`func (o *ActivePlaybackMetadata) GetAudienceRatingOk() (*float32, bool)`

GetAudienceRatingOk returns a tuple with the AudienceRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRating

`func (o *ActivePlaybackMetadata) SetAudienceRating(v float32)`

SetAudienceRating sets AudienceRating field to given value.

### HasAudienceRating

`func (o *ActivePlaybackMetadata) HasAudienceRating() bool`

HasAudienceRating returns a boolean if a field has been set.

### GetAudienceRatingImage

`func (o *ActivePlaybackMetadata) GetAudienceRatingImage() string`

GetAudienceRatingImage returns the AudienceRatingImage field if non-nil, zero value otherwise.

### GetAudienceRatingImageOk

`func (o *ActivePlaybackMetadata) GetAudienceRatingImageOk() (*string, bool)`

GetAudienceRatingImageOk returns a tuple with the AudienceRatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRatingImage

`func (o *ActivePlaybackMetadata) SetAudienceRatingImage(v string)`

SetAudienceRatingImage sets AudienceRatingImage field to given value.

### HasAudienceRatingImage

`func (o *ActivePlaybackMetadata) HasAudienceRatingImage() bool`

HasAudienceRatingImage returns a boolean if a field has been set.

### GetBanner

`func (o *ActivePlaybackMetadata) GetBanner() string`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *ActivePlaybackMetadata) GetBannerOk() (*string, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *ActivePlaybackMetadata) SetBanner(v string)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *ActivePlaybackMetadata) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### GetChapterSource

`func (o *ActivePlaybackMetadata) GetChapterSource() string`

GetChapterSource returns the ChapterSource field if non-nil, zero value otherwise.

### GetChapterSourceOk

`func (o *ActivePlaybackMetadata) GetChapterSourceOk() (*string, bool)`

GetChapterSourceOk returns a tuple with the ChapterSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChapterSource

`func (o *ActivePlaybackMetadata) SetChapterSource(v string)`

SetChapterSource sets ChapterSource field to given value.

### HasChapterSource

`func (o *ActivePlaybackMetadata) HasChapterSource() bool`

HasChapterSource returns a boolean if a field has been set.

### GetChildCount

`func (o *ActivePlaybackMetadata) GetChildCount() int32`

GetChildCount returns the ChildCount field if non-nil, zero value otherwise.

### GetChildCountOk

`func (o *ActivePlaybackMetadata) GetChildCountOk() (*int32, bool)`

GetChildCountOk returns a tuple with the ChildCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildCount

`func (o *ActivePlaybackMetadata) SetChildCount(v int32)`

SetChildCount sets ChildCount field to given value.

### HasChildCount

`func (o *ActivePlaybackMetadata) HasChildCount() bool`

HasChildCount returns a boolean if a field has been set.

### GetComposite

`func (o *ActivePlaybackMetadata) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *ActivePlaybackMetadata) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *ActivePlaybackMetadata) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *ActivePlaybackMetadata) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetContentRating

`func (o *ActivePlaybackMetadata) GetContentRating() string`

GetContentRating returns the ContentRating field if non-nil, zero value otherwise.

### GetContentRatingOk

`func (o *ActivePlaybackMetadata) GetContentRatingOk() (*string, bool)`

GetContentRatingOk returns a tuple with the ContentRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRating

`func (o *ActivePlaybackMetadata) SetContentRating(v string)`

SetContentRating sets ContentRating field to given value.

### HasContentRating

`func (o *ActivePlaybackMetadata) HasContentRating() bool`

HasContentRating returns a boolean if a field has been set.

### GetDistance

`func (o *ActivePlaybackMetadata) GetDistance() int32`

GetDistance returns the Distance field if non-nil, zero value otherwise.

### GetDistanceOk

`func (o *ActivePlaybackMetadata) GetDistanceOk() (*int32, bool)`

GetDistanceOk returns a tuple with the Distance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistance

`func (o *ActivePlaybackMetadata) SetDistance(v int32)`

SetDistance sets Distance field to given value.

### HasDistance

`func (o *ActivePlaybackMetadata) HasDistance() bool`

HasDistance returns a boolean if a field has been set.

### GetDuration

`func (o *ActivePlaybackMetadata) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ActivePlaybackMetadata) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ActivePlaybackMetadata) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ActivePlaybackMetadata) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEditionTitle

`func (o *ActivePlaybackMetadata) GetEditionTitle() string`

GetEditionTitle returns the EditionTitle field if non-nil, zero value otherwise.

### GetEditionTitleOk

`func (o *ActivePlaybackMetadata) GetEditionTitleOk() (*string, bool)`

GetEditionTitleOk returns a tuple with the EditionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditionTitle

`func (o *ActivePlaybackMetadata) SetEditionTitle(v string)`

SetEditionTitle sets EditionTitle field to given value.

### HasEditionTitle

`func (o *ActivePlaybackMetadata) HasEditionTitle() bool`

HasEditionTitle returns a boolean if a field has been set.

### GetEnableCreditsMarkerGeneration

`func (o *ActivePlaybackMetadata) GetEnableCreditsMarkerGeneration() bool`

GetEnableCreditsMarkerGeneration returns the EnableCreditsMarkerGeneration field if non-nil, zero value otherwise.

### GetEnableCreditsMarkerGenerationOk

`func (o *ActivePlaybackMetadata) GetEnableCreditsMarkerGenerationOk() (*bool, bool)`

GetEnableCreditsMarkerGenerationOk returns a tuple with the EnableCreditsMarkerGeneration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCreditsMarkerGeneration

`func (o *ActivePlaybackMetadata) SetEnableCreditsMarkerGeneration(v bool)`

SetEnableCreditsMarkerGeneration sets EnableCreditsMarkerGeneration field to given value.

### HasEnableCreditsMarkerGeneration

`func (o *ActivePlaybackMetadata) HasEnableCreditsMarkerGeneration() bool`

HasEnableCreditsMarkerGeneration returns a boolean if a field has been set.

### GetFilter

`func (o *ActivePlaybackMetadata) GetFilter() []Filter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *ActivePlaybackMetadata) GetFilterOk() (*[]Filter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *ActivePlaybackMetadata) SetFilter(v []Filter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *ActivePlaybackMetadata) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGrandparentArt

`func (o *ActivePlaybackMetadata) GetGrandparentArt() string`

GetGrandparentArt returns the GrandparentArt field if non-nil, zero value otherwise.

### GetGrandparentArtOk

`func (o *ActivePlaybackMetadata) GetGrandparentArtOk() (*string, bool)`

GetGrandparentArtOk returns a tuple with the GrandparentArt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentArt

`func (o *ActivePlaybackMetadata) SetGrandparentArt(v string)`

SetGrandparentArt sets GrandparentArt field to given value.

### HasGrandparentArt

`func (o *ActivePlaybackMetadata) HasGrandparentArt() bool`

HasGrandparentArt returns a boolean if a field has been set.

### GetGrandparentGuid

`func (o *ActivePlaybackMetadata) GetGrandparentGuid() string`

GetGrandparentGuid returns the GrandparentGuid field if non-nil, zero value otherwise.

### GetGrandparentGuidOk

`func (o *ActivePlaybackMetadata) GetGrandparentGuidOk() (*string, bool)`

GetGrandparentGuidOk returns a tuple with the GrandparentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentGuid

`func (o *ActivePlaybackMetadata) SetGrandparentGuid(v string)`

SetGrandparentGuid sets GrandparentGuid field to given value.

### HasGrandparentGuid

`func (o *ActivePlaybackMetadata) HasGrandparentGuid() bool`

HasGrandparentGuid returns a boolean if a field has been set.

### GetGrandparentHero

`func (o *ActivePlaybackMetadata) GetGrandparentHero() string`

GetGrandparentHero returns the GrandparentHero field if non-nil, zero value otherwise.

### GetGrandparentHeroOk

`func (o *ActivePlaybackMetadata) GetGrandparentHeroOk() (*string, bool)`

GetGrandparentHeroOk returns a tuple with the GrandparentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentHero

`func (o *ActivePlaybackMetadata) SetGrandparentHero(v string)`

SetGrandparentHero sets GrandparentHero field to given value.

### HasGrandparentHero

`func (o *ActivePlaybackMetadata) HasGrandparentHero() bool`

HasGrandparentHero returns a boolean if a field has been set.

### GetGrandparentKey

`func (o *ActivePlaybackMetadata) GetGrandparentKey() string`

GetGrandparentKey returns the GrandparentKey field if non-nil, zero value otherwise.

### GetGrandparentKeyOk

`func (o *ActivePlaybackMetadata) GetGrandparentKeyOk() (*string, bool)`

GetGrandparentKeyOk returns a tuple with the GrandparentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentKey

`func (o *ActivePlaybackMetadata) SetGrandparentKey(v string)`

SetGrandparentKey sets GrandparentKey field to given value.

### HasGrandparentKey

`func (o *ActivePlaybackMetadata) HasGrandparentKey() bool`

HasGrandparentKey returns a boolean if a field has been set.

### GetGrandparentRatingKey

`func (o *ActivePlaybackMetadata) GetGrandparentRatingKey() string`

GetGrandparentRatingKey returns the GrandparentRatingKey field if non-nil, zero value otherwise.

### GetGrandparentRatingKeyOk

`func (o *ActivePlaybackMetadata) GetGrandparentRatingKeyOk() (*string, bool)`

GetGrandparentRatingKeyOk returns a tuple with the GrandparentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentRatingKey

`func (o *ActivePlaybackMetadata) SetGrandparentRatingKey(v string)`

SetGrandparentRatingKey sets GrandparentRatingKey field to given value.

### HasGrandparentRatingKey

`func (o *ActivePlaybackMetadata) HasGrandparentRatingKey() bool`

HasGrandparentRatingKey returns a boolean if a field has been set.

### GetGrandparentTheme

`func (o *ActivePlaybackMetadata) GetGrandparentTheme() string`

GetGrandparentTheme returns the GrandparentTheme field if non-nil, zero value otherwise.

### GetGrandparentThemeOk

`func (o *ActivePlaybackMetadata) GetGrandparentThemeOk() (*string, bool)`

GetGrandparentThemeOk returns a tuple with the GrandparentTheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTheme

`func (o *ActivePlaybackMetadata) SetGrandparentTheme(v string)`

SetGrandparentTheme sets GrandparentTheme field to given value.

### HasGrandparentTheme

`func (o *ActivePlaybackMetadata) HasGrandparentTheme() bool`

HasGrandparentTheme returns a boolean if a field has been set.

### GetGrandparentThumb

`func (o *ActivePlaybackMetadata) GetGrandparentThumb() string`

GetGrandparentThumb returns the GrandparentThumb field if non-nil, zero value otherwise.

### GetGrandparentThumbOk

`func (o *ActivePlaybackMetadata) GetGrandparentThumbOk() (*string, bool)`

GetGrandparentThumbOk returns a tuple with the GrandparentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentThumb

`func (o *ActivePlaybackMetadata) SetGrandparentThumb(v string)`

SetGrandparentThumb sets GrandparentThumb field to given value.

### HasGrandparentThumb

`func (o *ActivePlaybackMetadata) HasGrandparentThumb() bool`

HasGrandparentThumb returns a boolean if a field has been set.

### GetGrandparentTitle

`func (o *ActivePlaybackMetadata) GetGrandparentTitle() string`

GetGrandparentTitle returns the GrandparentTitle field if non-nil, zero value otherwise.

### GetGrandparentTitleOk

`func (o *ActivePlaybackMetadata) GetGrandparentTitleOk() (*string, bool)`

GetGrandparentTitleOk returns a tuple with the GrandparentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTitle

`func (o *ActivePlaybackMetadata) SetGrandparentTitle(v string)`

SetGrandparentTitle sets GrandparentTitle field to given value.

### HasGrandparentTitle

`func (o *ActivePlaybackMetadata) HasGrandparentTitle() bool`

HasGrandparentTitle returns a boolean if a field has been set.

### GetGuidValue

`func (o *ActivePlaybackMetadata) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *ActivePlaybackMetadata) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *ActivePlaybackMetadata) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *ActivePlaybackMetadata) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetUpperGuid

`func (o *ActivePlaybackMetadata) GetUpperGuid() []ExternalGuid`

GetUpperGuid returns the UpperGuid field if non-nil, zero value otherwise.

### GetUpperGuidOk

`func (o *ActivePlaybackMetadata) GetUpperGuidOk() (*[]ExternalGuid, bool)`

GetUpperGuidOk returns a tuple with the UpperGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperGuid

`func (o *ActivePlaybackMetadata) SetUpperGuid(v []ExternalGuid)`

SetUpperGuid sets UpperGuid field to given value.

### HasUpperGuid

`func (o *ActivePlaybackMetadata) HasUpperGuid() bool`

HasUpperGuid returns a boolean if a field has been set.

### GetHero

`func (o *ActivePlaybackMetadata) GetHero() string`

GetHero returns the Hero field if non-nil, zero value otherwise.

### GetHeroOk

`func (o *ActivePlaybackMetadata) GetHeroOk() (*string, bool)`

GetHeroOk returns a tuple with the Hero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHero

`func (o *ActivePlaybackMetadata) SetHero(v string)`

SetHero sets Hero field to given value.

### HasHero

`func (o *ActivePlaybackMetadata) HasHero() bool`

HasHero returns a boolean if a field has been set.

### GetImage

`func (o *ActivePlaybackMetadata) GetImage() []Image`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *ActivePlaybackMetadata) GetImageOk() (*[]Image, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *ActivePlaybackMetadata) SetImage(v []Image)`

SetImage sets Image field to given value.

### HasImage

`func (o *ActivePlaybackMetadata) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetIndex

`func (o *ActivePlaybackMetadata) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *ActivePlaybackMetadata) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *ActivePlaybackMetadata) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *ActivePlaybackMetadata) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetKey

`func (o *ActivePlaybackMetadata) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ActivePlaybackMetadata) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ActivePlaybackMetadata) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ActivePlaybackMetadata) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageOverride

`func (o *ActivePlaybackMetadata) GetLanguageOverride() string`

GetLanguageOverride returns the LanguageOverride field if non-nil, zero value otherwise.

### GetLanguageOverrideOk

`func (o *ActivePlaybackMetadata) GetLanguageOverrideOk() (*string, bool)`

GetLanguageOverrideOk returns a tuple with the LanguageOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageOverride

`func (o *ActivePlaybackMetadata) SetLanguageOverride(v string)`

SetLanguageOverride sets LanguageOverride field to given value.

### HasLanguageOverride

`func (o *ActivePlaybackMetadata) HasLanguageOverride() bool`

HasLanguageOverride returns a boolean if a field has been set.

### GetLastRatedAt

`func (o *ActivePlaybackMetadata) GetLastRatedAt() int32`

GetLastRatedAt returns the LastRatedAt field if non-nil, zero value otherwise.

### GetLastRatedAtOk

`func (o *ActivePlaybackMetadata) GetLastRatedAtOk() (*int32, bool)`

GetLastRatedAtOk returns a tuple with the LastRatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRatedAt

`func (o *ActivePlaybackMetadata) SetLastRatedAt(v int32)`

SetLastRatedAt sets LastRatedAt field to given value.

### HasLastRatedAt

`func (o *ActivePlaybackMetadata) HasLastRatedAt() bool`

HasLastRatedAt returns a boolean if a field has been set.

### GetLastViewedAt

`func (o *ActivePlaybackMetadata) GetLastViewedAt() interface{}`

GetLastViewedAt returns the LastViewedAt field if non-nil, zero value otherwise.

### GetLastViewedAtOk

`func (o *ActivePlaybackMetadata) GetLastViewedAtOk() (*interface{}, bool)`

GetLastViewedAtOk returns a tuple with the LastViewedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastViewedAt

`func (o *ActivePlaybackMetadata) SetLastViewedAt(v interface{})`

SetLastViewedAt sets LastViewedAt field to given value.

### HasLastViewedAt

`func (o *ActivePlaybackMetadata) HasLastViewedAt() bool`

HasLastViewedAt returns a boolean if a field has been set.

### GetLeafCount

`func (o *ActivePlaybackMetadata) GetLeafCount() int32`

GetLeafCount returns the LeafCount field if non-nil, zero value otherwise.

### GetLeafCountOk

`func (o *ActivePlaybackMetadata) GetLeafCountOk() (*int32, bool)`

GetLeafCountOk returns a tuple with the LeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeafCount

`func (o *ActivePlaybackMetadata) SetLeafCount(v int32)`

SetLeafCount sets LeafCount field to given value.

### HasLeafCount

`func (o *ActivePlaybackMetadata) HasLeafCount() bool`

HasLeafCount returns a boolean if a field has been set.

### GetOriginallyAvailableAt

`func (o *ActivePlaybackMetadata) GetOriginallyAvailableAt() string`

GetOriginallyAvailableAt returns the OriginallyAvailableAt field if non-nil, zero value otherwise.

### GetOriginallyAvailableAtOk

`func (o *ActivePlaybackMetadata) GetOriginallyAvailableAtOk() (*string, bool)`

GetOriginallyAvailableAtOk returns a tuple with the OriginallyAvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginallyAvailableAt

`func (o *ActivePlaybackMetadata) SetOriginallyAvailableAt(v string)`

SetOriginallyAvailableAt sets OriginallyAvailableAt field to given value.

### HasOriginallyAvailableAt

`func (o *ActivePlaybackMetadata) HasOriginallyAvailableAt() bool`

HasOriginallyAvailableAt returns a boolean if a field has been set.

### GetOriginalTitle

`func (o *ActivePlaybackMetadata) GetOriginalTitle() string`

GetOriginalTitle returns the OriginalTitle field if non-nil, zero value otherwise.

### GetOriginalTitleOk

`func (o *ActivePlaybackMetadata) GetOriginalTitleOk() (*string, bool)`

GetOriginalTitleOk returns a tuple with the OriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTitle

`func (o *ActivePlaybackMetadata) SetOriginalTitle(v string)`

SetOriginalTitle sets OriginalTitle field to given value.

### HasOriginalTitle

`func (o *ActivePlaybackMetadata) HasOriginalTitle() bool`

HasOriginalTitle returns a boolean if a field has been set.

### GetParentGuid

`func (o *ActivePlaybackMetadata) GetParentGuid() string`

GetParentGuid returns the ParentGuid field if non-nil, zero value otherwise.

### GetParentGuidOk

`func (o *ActivePlaybackMetadata) GetParentGuidOk() (*string, bool)`

GetParentGuidOk returns a tuple with the ParentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentGuid

`func (o *ActivePlaybackMetadata) SetParentGuid(v string)`

SetParentGuid sets ParentGuid field to given value.

### HasParentGuid

`func (o *ActivePlaybackMetadata) HasParentGuid() bool`

HasParentGuid returns a boolean if a field has been set.

### GetParentHero

`func (o *ActivePlaybackMetadata) GetParentHero() string`

GetParentHero returns the ParentHero field if non-nil, zero value otherwise.

### GetParentHeroOk

`func (o *ActivePlaybackMetadata) GetParentHeroOk() (*string, bool)`

GetParentHeroOk returns a tuple with the ParentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentHero

`func (o *ActivePlaybackMetadata) SetParentHero(v string)`

SetParentHero sets ParentHero field to given value.

### HasParentHero

`func (o *ActivePlaybackMetadata) HasParentHero() bool`

HasParentHero returns a boolean if a field has been set.

### GetParentIndex

`func (o *ActivePlaybackMetadata) GetParentIndex() int32`

GetParentIndex returns the ParentIndex field if non-nil, zero value otherwise.

### GetParentIndexOk

`func (o *ActivePlaybackMetadata) GetParentIndexOk() (*int32, bool)`

GetParentIndexOk returns a tuple with the ParentIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentIndex

`func (o *ActivePlaybackMetadata) SetParentIndex(v int32)`

SetParentIndex sets ParentIndex field to given value.

### HasParentIndex

`func (o *ActivePlaybackMetadata) HasParentIndex() bool`

HasParentIndex returns a boolean if a field has been set.

### GetParentKey

`func (o *ActivePlaybackMetadata) GetParentKey() string`

GetParentKey returns the ParentKey field if non-nil, zero value otherwise.

### GetParentKeyOk

`func (o *ActivePlaybackMetadata) GetParentKeyOk() (*string, bool)`

GetParentKeyOk returns a tuple with the ParentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentKey

`func (o *ActivePlaybackMetadata) SetParentKey(v string)`

SetParentKey sets ParentKey field to given value.

### HasParentKey

`func (o *ActivePlaybackMetadata) HasParentKey() bool`

HasParentKey returns a boolean if a field has been set.

### GetParentRatingKey

`func (o *ActivePlaybackMetadata) GetParentRatingKey() string`

GetParentRatingKey returns the ParentRatingKey field if non-nil, zero value otherwise.

### GetParentRatingKeyOk

`func (o *ActivePlaybackMetadata) GetParentRatingKeyOk() (*string, bool)`

GetParentRatingKeyOk returns a tuple with the ParentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentRatingKey

`func (o *ActivePlaybackMetadata) SetParentRatingKey(v string)`

SetParentRatingKey sets ParentRatingKey field to given value.

### HasParentRatingKey

`func (o *ActivePlaybackMetadata) HasParentRatingKey() bool`

HasParentRatingKey returns a boolean if a field has been set.

### GetParentThumb

`func (o *ActivePlaybackMetadata) GetParentThumb() string`

GetParentThumb returns the ParentThumb field if non-nil, zero value otherwise.

### GetParentThumbOk

`func (o *ActivePlaybackMetadata) GetParentThumbOk() (*string, bool)`

GetParentThumbOk returns a tuple with the ParentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentThumb

`func (o *ActivePlaybackMetadata) SetParentThumb(v string)`

SetParentThumb sets ParentThumb field to given value.

### HasParentThumb

`func (o *ActivePlaybackMetadata) HasParentThumb() bool`

HasParentThumb returns a boolean if a field has been set.

### GetParentTitle

`func (o *ActivePlaybackMetadata) GetParentTitle() string`

GetParentTitle returns the ParentTitle field if non-nil, zero value otherwise.

### GetParentTitleOk

`func (o *ActivePlaybackMetadata) GetParentTitleOk() (*string, bool)`

GetParentTitleOk returns a tuple with the ParentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentTitle

`func (o *ActivePlaybackMetadata) SetParentTitle(v string)`

SetParentTitle sets ParentTitle field to given value.

### HasParentTitle

`func (o *ActivePlaybackMetadata) HasParentTitle() bool`

HasParentTitle returns a boolean if a field has been set.

### GetPlaylistItemID

`func (o *ActivePlaybackMetadata) GetPlaylistItemID() int32`

GetPlaylistItemID returns the PlaylistItemID field if non-nil, zero value otherwise.

### GetPlaylistItemIDOk

`func (o *ActivePlaybackMetadata) GetPlaylistItemIDOk() (*int32, bool)`

GetPlaylistItemIDOk returns a tuple with the PlaylistItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylistItemID

`func (o *ActivePlaybackMetadata) SetPlaylistItemID(v int32)`

SetPlaylistItemID sets PlaylistItemID field to given value.

### HasPlaylistItemID

`func (o *ActivePlaybackMetadata) HasPlaylistItemID() bool`

HasPlaylistItemID returns a boolean if a field has been set.

### GetPrimaryExtraKey

`func (o *ActivePlaybackMetadata) GetPrimaryExtraKey() string`

GetPrimaryExtraKey returns the PrimaryExtraKey field if non-nil, zero value otherwise.

### GetPrimaryExtraKeyOk

`func (o *ActivePlaybackMetadata) GetPrimaryExtraKeyOk() (*string, bool)`

GetPrimaryExtraKeyOk returns a tuple with the PrimaryExtraKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryExtraKey

`func (o *ActivePlaybackMetadata) SetPrimaryExtraKey(v string)`

SetPrimaryExtraKey sets PrimaryExtraKey field to given value.

### HasPrimaryExtraKey

`func (o *ActivePlaybackMetadata) HasPrimaryExtraKey() bool`

HasPrimaryExtraKey returns a boolean if a field has been set.

### GetPrompt

`func (o *ActivePlaybackMetadata) GetPrompt() string`

GetPrompt returns the Prompt field if non-nil, zero value otherwise.

### GetPromptOk

`func (o *ActivePlaybackMetadata) GetPromptOk() (*string, bool)`

GetPromptOk returns a tuple with the Prompt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrompt

`func (o *ActivePlaybackMetadata) SetPrompt(v string)`

SetPrompt sets Prompt field to given value.

### HasPrompt

`func (o *ActivePlaybackMetadata) HasPrompt() bool`

HasPrompt returns a boolean if a field has been set.

### GetRatingCount

`func (o *ActivePlaybackMetadata) GetRatingCount() int32`

GetRatingCount returns the RatingCount field if non-nil, zero value otherwise.

### GetRatingCountOk

`func (o *ActivePlaybackMetadata) GetRatingCountOk() (*int32, bool)`

GetRatingCountOk returns a tuple with the RatingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingCount

`func (o *ActivePlaybackMetadata) SetRatingCount(v int32)`

SetRatingCount sets RatingCount field to given value.

### HasRatingCount

`func (o *ActivePlaybackMetadata) HasRatingCount() bool`

HasRatingCount returns a boolean if a field has been set.

### GetRatingImage

`func (o *ActivePlaybackMetadata) GetRatingImage() string`

GetRatingImage returns the RatingImage field if non-nil, zero value otherwise.

### GetRatingImageOk

`func (o *ActivePlaybackMetadata) GetRatingImageOk() (*string, bool)`

GetRatingImageOk returns a tuple with the RatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingImage

`func (o *ActivePlaybackMetadata) SetRatingImage(v string)`

SetRatingImage sets RatingImage field to given value.

### HasRatingImage

`func (o *ActivePlaybackMetadata) HasRatingImage() bool`

HasRatingImage returns a boolean if a field has been set.

### GetRatingKey

`func (o *ActivePlaybackMetadata) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *ActivePlaybackMetadata) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *ActivePlaybackMetadata) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *ActivePlaybackMetadata) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetSort

`func (o *ActivePlaybackMetadata) GetSort() []Sort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *ActivePlaybackMetadata) GetSortOk() (*[]Sort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *ActivePlaybackMetadata) SetSort(v []Sort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *ActivePlaybackMetadata) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetSearch

`func (o *ActivePlaybackMetadata) GetSearch() bool`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *ActivePlaybackMetadata) GetSearchOk() (*bool, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *ActivePlaybackMetadata) SetSearch(v bool)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *ActivePlaybackMetadata) HasSearch() bool`

HasSearch returns a boolean if a field has been set.

### GetSecondary

`func (o *ActivePlaybackMetadata) GetSecondary() bool`

GetSecondary returns the Secondary field if non-nil, zero value otherwise.

### GetSecondaryOk

`func (o *ActivePlaybackMetadata) GetSecondaryOk() (*bool, bool)`

GetSecondaryOk returns a tuple with the Secondary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondary

`func (o *ActivePlaybackMetadata) SetSecondary(v bool)`

SetSecondary sets Secondary field to given value.

### HasSecondary

`func (o *ActivePlaybackMetadata) HasSecondary() bool`

HasSecondary returns a boolean if a field has been set.

### GetSkipChildren

`func (o *ActivePlaybackMetadata) GetSkipChildren() MetaItemSkipChildren`

GetSkipChildren returns the SkipChildren field if non-nil, zero value otherwise.

### GetSkipChildrenOk

`func (o *ActivePlaybackMetadata) GetSkipChildrenOk() (*MetaItemSkipChildren, bool)`

GetSkipChildrenOk returns a tuple with the SkipChildren field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipChildren

`func (o *ActivePlaybackMetadata) SetSkipChildren(v MetaItemSkipChildren)`

SetSkipChildren sets SkipChildren field to given value.

### HasSkipChildren

`func (o *ActivePlaybackMetadata) HasSkipChildren() bool`

HasSkipChildren returns a boolean if a field has been set.

### GetSkipParent

`func (o *ActivePlaybackMetadata) GetSkipParent() MetaItemSkipParent`

GetSkipParent returns the SkipParent field if non-nil, zero value otherwise.

### GetSkipParentOk

`func (o *ActivePlaybackMetadata) GetSkipParentOk() (*MetaItemSkipParent, bool)`

GetSkipParentOk returns a tuple with the SkipParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipParent

`func (o *ActivePlaybackMetadata) SetSkipParent(v MetaItemSkipParent)`

SetSkipParent sets SkipParent field to given value.

### HasSkipParent

`func (o *ActivePlaybackMetadata) HasSkipParent() bool`

HasSkipParent returns a boolean if a field has been set.

### GetSlug

`func (o *ActivePlaybackMetadata) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *ActivePlaybackMetadata) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *ActivePlaybackMetadata) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *ActivePlaybackMetadata) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetSourceURI

`func (o *ActivePlaybackMetadata) GetSourceURI() string`

GetSourceURI returns the SourceURI field if non-nil, zero value otherwise.

### GetSourceURIOk

`func (o *ActivePlaybackMetadata) GetSourceURIOk() (*string, bool)`

GetSourceURIOk returns a tuple with the SourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceURI

`func (o *ActivePlaybackMetadata) SetSourceURI(v string)`

SetSourceURI sets SourceURI field to given value.

### HasSourceURI

`func (o *ActivePlaybackMetadata) HasSourceURI() bool`

HasSourceURI returns a boolean if a field has been set.

### GetStudio

`func (o *ActivePlaybackMetadata) GetStudio() string`

GetStudio returns the Studio field if non-nil, zero value otherwise.

### GetStudioOk

`func (o *ActivePlaybackMetadata) GetStudioOk() (*string, bool)`

GetStudioOk returns a tuple with the Studio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStudio

`func (o *ActivePlaybackMetadata) SetStudio(v string)`

SetStudio sets Studio field to given value.

### HasStudio

`func (o *ActivePlaybackMetadata) HasStudio() bool`

HasStudio returns a boolean if a field has been set.

### GetSubtype

`func (o *ActivePlaybackMetadata) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *ActivePlaybackMetadata) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *ActivePlaybackMetadata) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *ActivePlaybackMetadata) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetSummary

`func (o *ActivePlaybackMetadata) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ActivePlaybackMetadata) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ActivePlaybackMetadata) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *ActivePlaybackMetadata) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTagline

`func (o *ActivePlaybackMetadata) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *ActivePlaybackMetadata) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *ActivePlaybackMetadata) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *ActivePlaybackMetadata) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetTheme

`func (o *ActivePlaybackMetadata) GetTheme() string`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *ActivePlaybackMetadata) GetThemeOk() (*string, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *ActivePlaybackMetadata) SetTheme(v string)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *ActivePlaybackMetadata) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetThumb

`func (o *ActivePlaybackMetadata) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *ActivePlaybackMetadata) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *ActivePlaybackMetadata) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *ActivePlaybackMetadata) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetThumbBlurHash

`func (o *ActivePlaybackMetadata) GetThumbBlurHash() string`

GetThumbBlurHash returns the ThumbBlurHash field if non-nil, zero value otherwise.

### GetThumbBlurHashOk

`func (o *ActivePlaybackMetadata) GetThumbBlurHashOk() (*string, bool)`

GetThumbBlurHashOk returns a tuple with the ThumbBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbBlurHash

`func (o *ActivePlaybackMetadata) SetThumbBlurHash(v string)`

SetThumbBlurHash sets ThumbBlurHash field to given value.

### HasThumbBlurHash

`func (o *ActivePlaybackMetadata) HasThumbBlurHash() bool`

HasThumbBlurHash returns a boolean if a field has been set.

### GetTitleSort

`func (o *ActivePlaybackMetadata) GetTitleSort() string`

GetTitleSort returns the TitleSort field if non-nil, zero value otherwise.

### GetTitleSortOk

`func (o *ActivePlaybackMetadata) GetTitleSortOk() (*string, bool)`

GetTitleSortOk returns a tuple with the TitleSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSort

`func (o *ActivePlaybackMetadata) SetTitleSort(v string)`

SetTitleSort sets TitleSort field to given value.

### HasTitleSort

`func (o *ActivePlaybackMetadata) HasTitleSort() bool`

HasTitleSort returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ActivePlaybackMetadata) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ActivePlaybackMetadata) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ActivePlaybackMetadata) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ActivePlaybackMetadata) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUseOriginalTitle

`func (o *ActivePlaybackMetadata) GetUseOriginalTitle() MetaItemUseOriginalTitle`

GetUseOriginalTitle returns the UseOriginalTitle field if non-nil, zero value otherwise.

### GetUseOriginalTitleOk

`func (o *ActivePlaybackMetadata) GetUseOriginalTitleOk() (*MetaItemUseOriginalTitle, bool)`

GetUseOriginalTitleOk returns a tuple with the UseOriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseOriginalTitle

`func (o *ActivePlaybackMetadata) SetUseOriginalTitle(v MetaItemUseOriginalTitle)`

SetUseOriginalTitle sets UseOriginalTitle field to given value.

### HasUseOriginalTitle

`func (o *ActivePlaybackMetadata) HasUseOriginalTitle() bool`

HasUseOriginalTitle returns a boolean if a field has been set.

### GetUserRating

`func (o *ActivePlaybackMetadata) GetUserRating() float32`

GetUserRating returns the UserRating field if non-nil, zero value otherwise.

### GetUserRatingOk

`func (o *ActivePlaybackMetadata) GetUserRatingOk() (*float32, bool)`

GetUserRatingOk returns a tuple with the UserRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRating

`func (o *ActivePlaybackMetadata) SetUserRating(v float32)`

SetUserRating sets UserRating field to given value.

### HasUserRating

`func (o *ActivePlaybackMetadata) HasUserRating() bool`

HasUserRating returns a boolean if a field has been set.

### GetViewCount

`func (o *ActivePlaybackMetadata) GetViewCount() int32`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *ActivePlaybackMetadata) GetViewCountOk() (*int32, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *ActivePlaybackMetadata) SetViewCount(v int32)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *ActivePlaybackMetadata) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### GetViewedLeafCount

`func (o *ActivePlaybackMetadata) GetViewedLeafCount() int32`

GetViewedLeafCount returns the ViewedLeafCount field if non-nil, zero value otherwise.

### GetViewedLeafCountOk

`func (o *ActivePlaybackMetadata) GetViewedLeafCountOk() (*int32, bool)`

GetViewedLeafCountOk returns a tuple with the ViewedLeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewedLeafCount

`func (o *ActivePlaybackMetadata) SetViewedLeafCount(v int32)`

SetViewedLeafCount sets ViewedLeafCount field to given value.

### HasViewedLeafCount

`func (o *ActivePlaybackMetadata) HasViewedLeafCount() bool`

HasViewedLeafCount returns a boolean if a field has been set.

### GetViewOffset

`func (o *ActivePlaybackMetadata) GetViewOffset() int32`

GetViewOffset returns the ViewOffset field if non-nil, zero value otherwise.

### GetViewOffsetOk

`func (o *ActivePlaybackMetadata) GetViewOffsetOk() (*int32, bool)`

GetViewOffsetOk returns a tuple with the ViewOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewOffset

`func (o *ActivePlaybackMetadata) SetViewOffset(v int32)`

SetViewOffset sets ViewOffset field to given value.

### HasViewOffset

`func (o *ActivePlaybackMetadata) HasViewOffset() bool`

HasViewOffset returns a boolean if a field has been set.

### GetYear

`func (o *ActivePlaybackMetadata) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *ActivePlaybackMetadata) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *ActivePlaybackMetadata) SetYear(v int32)`

SetYear sets Year field to given value.

### HasYear

`func (o *ActivePlaybackMetadata) HasYear() bool`

HasYear returns a boolean if a field has been set.

### GetAutotag

`func (o *ActivePlaybackMetadata) GetAutotag() []Tag`

GetAutotag returns the Autotag field if non-nil, zero value otherwise.

### GetAutotagOk

`func (o *ActivePlaybackMetadata) GetAutotagOk() (*[]Tag, bool)`

GetAutotagOk returns a tuple with the Autotag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutotag

`func (o *ActivePlaybackMetadata) SetAutotag(v []Tag)`

SetAutotag sets Autotag field to given value.

### HasAutotag

`func (o *ActivePlaybackMetadata) HasAutotag() bool`

HasAutotag returns a boolean if a field has been set.

### GetCountry

`func (o *ActivePlaybackMetadata) GetCountry() []Tag`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *ActivePlaybackMetadata) GetCountryOk() (*[]Tag, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *ActivePlaybackMetadata) SetCountry(v []Tag)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *ActivePlaybackMetadata) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetDirector

`func (o *ActivePlaybackMetadata) GetDirector() []SessionTag`

GetDirector returns the Director field if non-nil, zero value otherwise.

### GetDirectorOk

`func (o *ActivePlaybackMetadata) GetDirectorOk() (*[]SessionTag, bool)`

GetDirectorOk returns a tuple with the Director field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirector

`func (o *ActivePlaybackMetadata) SetDirector(v []SessionTag)`

SetDirector sets Director field to given value.

### HasDirector

`func (o *ActivePlaybackMetadata) HasDirector() bool`

HasDirector returns a boolean if a field has been set.

### GetGenre

`func (o *ActivePlaybackMetadata) GetGenre() []Tag`

GetGenre returns the Genre field if non-nil, zero value otherwise.

### GetGenreOk

`func (o *ActivePlaybackMetadata) GetGenreOk() (*[]Tag, bool)`

GetGenreOk returns a tuple with the Genre field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenre

`func (o *ActivePlaybackMetadata) SetGenre(v []Tag)`

SetGenre sets Genre field to given value.

### HasGenre

`func (o *ActivePlaybackMetadata) HasGenre() bool`

HasGenre returns a boolean if a field has been set.

### GetMedia

`func (o *ActivePlaybackMetadata) GetMedia() []SessionMedia`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *ActivePlaybackMetadata) GetMediaOk() (*[]SessionMedia, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *ActivePlaybackMetadata) SetMedia(v []SessionMedia)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *ActivePlaybackMetadata) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetRatingValue

`func (o *ActivePlaybackMetadata) GetRatingValue() float32`

GetRatingValue returns the RatingValue field if non-nil, zero value otherwise.

### GetRatingValueOk

`func (o *ActivePlaybackMetadata) GetRatingValueOk() (*float32, bool)`

GetRatingValueOk returns a tuple with the RatingValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingValue

`func (o *ActivePlaybackMetadata) SetRatingValue(v float32)`

SetRatingValue sets RatingValue field to given value.

### HasRatingValue

`func (o *ActivePlaybackMetadata) HasRatingValue() bool`

HasRatingValue returns a boolean if a field has been set.

### GetUpperRating

`func (o *ActivePlaybackMetadata) GetUpperRating() []SessionRating`

GetUpperRating returns the UpperRating field if non-nil, zero value otherwise.

### GetUpperRatingOk

`func (o *ActivePlaybackMetadata) GetUpperRatingOk() (*[]SessionRating, bool)`

GetUpperRatingOk returns a tuple with the UpperRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperRating

`func (o *ActivePlaybackMetadata) SetUpperRating(v []SessionRating)`

SetUpperRating sets UpperRating field to given value.

### HasUpperRating

`func (o *ActivePlaybackMetadata) HasUpperRating() bool`

HasUpperRating returns a boolean if a field has been set.

### GetRole

`func (o *ActivePlaybackMetadata) GetRole() []SessionTag`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *ActivePlaybackMetadata) GetRoleOk() (*[]SessionTag, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *ActivePlaybackMetadata) SetRole(v []SessionTag)`

SetRole sets Role field to given value.

### HasRole

`func (o *ActivePlaybackMetadata) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetWriter

`func (o *ActivePlaybackMetadata) GetWriter() []SessionTag`

GetWriter returns the Writer field if non-nil, zero value otherwise.

### GetWriterOk

`func (o *ActivePlaybackMetadata) GetWriterOk() (*[]SessionTag, bool)`

GetWriterOk returns a tuple with the Writer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriter

`func (o *ActivePlaybackMetadata) SetWriter(v []SessionTag)`

SetWriter sets Writer field to given value.

### HasWriter

`func (o *ActivePlaybackMetadata) HasWriter() bool`

HasWriter returns a boolean if a field has been set.

### GetPlayer

`func (o *ActivePlaybackMetadata) GetPlayer() Player`

GetPlayer returns the Player field if non-nil, zero value otherwise.

### GetPlayerOk

`func (o *ActivePlaybackMetadata) GetPlayerOk() (*Player, bool)`

GetPlayerOk returns a tuple with the Player field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlayer

`func (o *ActivePlaybackMetadata) SetPlayer(v Player)`

SetPlayer sets Player field to given value.

### HasPlayer

`func (o *ActivePlaybackMetadata) HasPlayer() bool`

HasPlayer returns a boolean if a field has been set.

### GetSession

`func (o *ActivePlaybackMetadata) GetSession() Session`

GetSession returns the Session field if non-nil, zero value otherwise.

### GetSessionOk

`func (o *ActivePlaybackMetadata) GetSessionOk() (*Session, bool)`

GetSessionOk returns a tuple with the Session field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSession

`func (o *ActivePlaybackMetadata) SetSession(v Session)`

SetSession sets Session field to given value.

### HasSession

`func (o *ActivePlaybackMetadata) HasSession() bool`

HasSession returns a boolean if a field has been set.

### GetUser

`func (o *ActivePlaybackMetadata) GetUser() User`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *ActivePlaybackMetadata) GetUserOk() (*User, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *ActivePlaybackMetadata) SetUser(v User)`

SetUser sets User field to given value.

### HasUser

`func (o *ActivePlaybackMetadata) HasUser() bool`

HasUser returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *ActivePlaybackMetadata) GetLibrarySectionID() SessionLibrarySectionId`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *ActivePlaybackMetadata) GetLibrarySectionIDOk() (*SessionLibrarySectionId, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *ActivePlaybackMetadata) SetLibrarySectionID(v SessionLibrarySectionId)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *ActivePlaybackMetadata) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetSkipCount

`func (o *ActivePlaybackMetadata) GetSkipCount() SessionSkipCount`

GetSkipCount returns the SkipCount field if non-nil, zero value otherwise.

### GetSkipCountOk

`func (o *ActivePlaybackMetadata) GetSkipCountOk() (*SessionSkipCount, bool)`

GetSkipCountOk returns a tuple with the SkipCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipCount

`func (o *ActivePlaybackMetadata) SetSkipCount(v SessionSkipCount)`

SetSkipCount sets SkipCount field to given value.

### HasSkipCount

`func (o *ActivePlaybackMetadata) HasSkipCount() bool`

HasSkipCount returns a boolean if a field has been set.

### GetSessionKey

`func (o *ActivePlaybackMetadata) GetSessionKey() string`

GetSessionKey returns the SessionKey field if non-nil, zero value otherwise.

### GetSessionKeyOk

`func (o *ActivePlaybackMetadata) GetSessionKeyOk() (*string, bool)`

GetSessionKeyOk returns a tuple with the SessionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionKey

`func (o *ActivePlaybackMetadata) SetSessionKey(v string)`

SetSessionKey sets SessionKey field to given value.

### HasSessionKey

`func (o *ActivePlaybackMetadata) HasSessionKey() bool`

HasSessionKey returns a boolean if a field has been set.

### GetTranscodeSession

`func (o *ActivePlaybackMetadata) GetTranscodeSession() TranscodeSession`

GetTranscodeSession returns the TranscodeSession field if non-nil, zero value otherwise.

### GetTranscodeSessionOk

`func (o *ActivePlaybackMetadata) GetTranscodeSessionOk() (*TranscodeSession, bool)`

GetTranscodeSessionOk returns a tuple with the TranscodeSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranscodeSession

`func (o *ActivePlaybackMetadata) SetTranscodeSession(v TranscodeSession)`

SetTranscodeSession sets TranscodeSession field to given value.

### HasTranscodeSession

`func (o *ActivePlaybackMetadata) HasTranscodeSession() bool`

HasTranscodeSession returns a boolean if a field has been set.

### GetLibrarySectionKey

`func (o *ActivePlaybackMetadata) GetLibrarySectionKey() string`

GetLibrarySectionKey returns the LibrarySectionKey field if non-nil, zero value otherwise.

### GetLibrarySectionKeyOk

`func (o *ActivePlaybackMetadata) GetLibrarySectionKeyOk() (*string, bool)`

GetLibrarySectionKeyOk returns a tuple with the LibrarySectionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionKey

`func (o *ActivePlaybackMetadata) SetLibrarySectionKey(v string)`

SetLibrarySectionKey sets LibrarySectionKey field to given value.

### HasLibrarySectionKey

`func (o *ActivePlaybackMetadata) HasLibrarySectionKey() bool`

HasLibrarySectionKey returns a boolean if a field has been set.

### GetLibrarySectionTitle

`func (o *ActivePlaybackMetadata) GetLibrarySectionTitle() string`

GetLibrarySectionTitle returns the LibrarySectionTitle field if non-nil, zero value otherwise.

### GetLibrarySectionTitleOk

`func (o *ActivePlaybackMetadata) GetLibrarySectionTitleOk() (*string, bool)`

GetLibrarySectionTitleOk returns a tuple with the LibrarySectionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionTitle

`func (o *ActivePlaybackMetadata) SetLibrarySectionTitle(v string)`

SetLibrarySectionTitle sets LibrarySectionTitle field to given value.

### HasLibrarySectionTitle

`func (o *ActivePlaybackMetadata) HasLibrarySectionTitle() bool`

HasLibrarySectionTitle returns a boolean if a field has been set.

### GetGrandparentSlug

`func (o *ActivePlaybackMetadata) GetGrandparentSlug() string`

GetGrandparentSlug returns the GrandparentSlug field if non-nil, zero value otherwise.

### GetGrandparentSlugOk

`func (o *ActivePlaybackMetadata) GetGrandparentSlugOk() (*string, bool)`

GetGrandparentSlugOk returns a tuple with the GrandparentSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentSlug

`func (o *ActivePlaybackMetadata) SetGrandparentSlug(v string)`

SetGrandparentSlug sets GrandparentSlug field to given value.

### HasGrandparentSlug

`func (o *ActivePlaybackMetadata) HasGrandparentSlug() bool`

HasGrandparentSlug returns a boolean if a field has been set.

### GetProducer

`func (o *ActivePlaybackMetadata) GetProducer() []SessionTag`

GetProducer returns the Producer field if non-nil, zero value otherwise.

### GetProducerOk

`func (o *ActivePlaybackMetadata) GetProducerOk() (*[]SessionTag, bool)`

GetProducerOk returns a tuple with the Producer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProducer

`func (o *ActivePlaybackMetadata) SetProducer(v []SessionTag)`

SetProducer sets Producer field to given value.

### HasProducer

`func (o *ActivePlaybackMetadata) HasProducer() bool`

HasProducer returns a boolean if a field has been set.

### GetUltraBlurColors

`func (o *ActivePlaybackMetadata) GetUltraBlurColors() []UltraBlurColors`

GetUltraBlurColors returns the UltraBlurColors field if non-nil, zero value otherwise.

### GetUltraBlurColorsOk

`func (o *ActivePlaybackMetadata) GetUltraBlurColorsOk() (*[]UltraBlurColors, bool)`

GetUltraBlurColorsOk returns a tuple with the UltraBlurColors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUltraBlurColors

`func (o *ActivePlaybackMetadata) SetUltraBlurColors(v []UltraBlurColors)`

SetUltraBlurColors sets UltraBlurColors field to given value.

### HasUltraBlurColors

`func (o *ActivePlaybackMetadata) HasUltraBlurColors() bool`

HasUltraBlurColors returns a boolean if a field has been set.

### GetMusicAnalysisVersion

`func (o *ActivePlaybackMetadata) GetMusicAnalysisVersion() int32`

GetMusicAnalysisVersion returns the MusicAnalysisVersion field if non-nil, zero value otherwise.

### GetMusicAnalysisVersionOk

`func (o *ActivePlaybackMetadata) GetMusicAnalysisVersionOk() (*int32, bool)`

GetMusicAnalysisVersionOk returns a tuple with the MusicAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysisVersion

`func (o *ActivePlaybackMetadata) SetMusicAnalysisVersion(v int32)`

SetMusicAnalysisVersion sets MusicAnalysisVersion field to given value.

### HasMusicAnalysisVersion

`func (o *ActivePlaybackMetadata) HasMusicAnalysisVersion() bool`

HasMusicAnalysisVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


