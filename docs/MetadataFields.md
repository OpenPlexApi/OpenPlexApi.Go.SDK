# MetadataFields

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

## Methods

### NewMetadataFields

`func NewMetadataFields() *MetadataFields`

NewMetadataFields instantiates a new MetadataFields object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetadataFieldsWithDefaults

`func NewMetadataFieldsWithDefaults() *MetadataFields`

NewMetadataFieldsWithDefaults instantiates a new MetadataFields object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *MetadataFields) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MetadataFields) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MetadataFields) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MetadataFields) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *MetadataFields) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetadataFields) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetadataFields) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *MetadataFields) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAbsoluteIndex

`func (o *MetadataFields) GetAbsoluteIndex() int32`

GetAbsoluteIndex returns the AbsoluteIndex field if non-nil, zero value otherwise.

### GetAbsoluteIndexOk

`func (o *MetadataFields) GetAbsoluteIndexOk() (*int32, bool)`

GetAbsoluteIndexOk returns a tuple with the AbsoluteIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbsoluteIndex

`func (o *MetadataFields) SetAbsoluteIndex(v int32)`

SetAbsoluteIndex sets AbsoluteIndex field to given value.

### HasAbsoluteIndex

`func (o *MetadataFields) HasAbsoluteIndex() bool`

HasAbsoluteIndex returns a boolean if a field has been set.

### GetAddedAt

`func (o *MetadataFields) GetAddedAt() int64`

GetAddedAt returns the AddedAt field if non-nil, zero value otherwise.

### GetAddedAtOk

`func (o *MetadataFields) GetAddedAtOk() (*int64, bool)`

GetAddedAtOk returns a tuple with the AddedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedAt

`func (o *MetadataFields) SetAddedAt(v int64)`

SetAddedAt sets AddedAt field to given value.

### HasAddedAt

`func (o *MetadataFields) HasAddedAt() bool`

HasAddedAt returns a boolean if a field has been set.

### GetArt

`func (o *MetadataFields) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *MetadataFields) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *MetadataFields) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *MetadataFields) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetArtBlurHash

`func (o *MetadataFields) GetArtBlurHash() string`

GetArtBlurHash returns the ArtBlurHash field if non-nil, zero value otherwise.

### GetArtBlurHashOk

`func (o *MetadataFields) GetArtBlurHashOk() (*string, bool)`

GetArtBlurHashOk returns a tuple with the ArtBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtBlurHash

`func (o *MetadataFields) SetArtBlurHash(v string)`

SetArtBlurHash sets ArtBlurHash field to given value.

### HasArtBlurHash

`func (o *MetadataFields) HasArtBlurHash() bool`

HasArtBlurHash returns a boolean if a field has been set.

### GetAudienceRating

`func (o *MetadataFields) GetAudienceRating() float32`

GetAudienceRating returns the AudienceRating field if non-nil, zero value otherwise.

### GetAudienceRatingOk

`func (o *MetadataFields) GetAudienceRatingOk() (*float32, bool)`

GetAudienceRatingOk returns a tuple with the AudienceRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRating

`func (o *MetadataFields) SetAudienceRating(v float32)`

SetAudienceRating sets AudienceRating field to given value.

### HasAudienceRating

`func (o *MetadataFields) HasAudienceRating() bool`

HasAudienceRating returns a boolean if a field has been set.

### GetAudienceRatingImage

`func (o *MetadataFields) GetAudienceRatingImage() string`

GetAudienceRatingImage returns the AudienceRatingImage field if non-nil, zero value otherwise.

### GetAudienceRatingImageOk

`func (o *MetadataFields) GetAudienceRatingImageOk() (*string, bool)`

GetAudienceRatingImageOk returns a tuple with the AudienceRatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRatingImage

`func (o *MetadataFields) SetAudienceRatingImage(v string)`

SetAudienceRatingImage sets AudienceRatingImage field to given value.

### HasAudienceRatingImage

`func (o *MetadataFields) HasAudienceRatingImage() bool`

HasAudienceRatingImage returns a boolean if a field has been set.

### GetBanner

`func (o *MetadataFields) GetBanner() string`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *MetadataFields) GetBannerOk() (*string, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *MetadataFields) SetBanner(v string)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *MetadataFields) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### GetChapterSource

`func (o *MetadataFields) GetChapterSource() string`

GetChapterSource returns the ChapterSource field if non-nil, zero value otherwise.

### GetChapterSourceOk

`func (o *MetadataFields) GetChapterSourceOk() (*string, bool)`

GetChapterSourceOk returns a tuple with the ChapterSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChapterSource

`func (o *MetadataFields) SetChapterSource(v string)`

SetChapterSource sets ChapterSource field to given value.

### HasChapterSource

`func (o *MetadataFields) HasChapterSource() bool`

HasChapterSource returns a boolean if a field has been set.

### GetChildCount

`func (o *MetadataFields) GetChildCount() int32`

GetChildCount returns the ChildCount field if non-nil, zero value otherwise.

### GetChildCountOk

`func (o *MetadataFields) GetChildCountOk() (*int32, bool)`

GetChildCountOk returns a tuple with the ChildCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildCount

`func (o *MetadataFields) SetChildCount(v int32)`

SetChildCount sets ChildCount field to given value.

### HasChildCount

`func (o *MetadataFields) HasChildCount() bool`

HasChildCount returns a boolean if a field has been set.

### GetComposite

`func (o *MetadataFields) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *MetadataFields) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *MetadataFields) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *MetadataFields) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetContentRating

`func (o *MetadataFields) GetContentRating() string`

GetContentRating returns the ContentRating field if non-nil, zero value otherwise.

### GetContentRatingOk

`func (o *MetadataFields) GetContentRatingOk() (*string, bool)`

GetContentRatingOk returns a tuple with the ContentRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRating

`func (o *MetadataFields) SetContentRating(v string)`

SetContentRating sets ContentRating field to given value.

### HasContentRating

`func (o *MetadataFields) HasContentRating() bool`

HasContentRating returns a boolean if a field has been set.

### GetDistance

`func (o *MetadataFields) GetDistance() int32`

GetDistance returns the Distance field if non-nil, zero value otherwise.

### GetDistanceOk

`func (o *MetadataFields) GetDistanceOk() (*int32, bool)`

GetDistanceOk returns a tuple with the Distance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistance

`func (o *MetadataFields) SetDistance(v int32)`

SetDistance sets Distance field to given value.

### HasDistance

`func (o *MetadataFields) HasDistance() bool`

HasDistance returns a boolean if a field has been set.

### GetDuration

`func (o *MetadataFields) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *MetadataFields) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *MetadataFields) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *MetadataFields) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEditionTitle

`func (o *MetadataFields) GetEditionTitle() string`

GetEditionTitle returns the EditionTitle field if non-nil, zero value otherwise.

### GetEditionTitleOk

`func (o *MetadataFields) GetEditionTitleOk() (*string, bool)`

GetEditionTitleOk returns a tuple with the EditionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditionTitle

`func (o *MetadataFields) SetEditionTitle(v string)`

SetEditionTitle sets EditionTitle field to given value.

### HasEditionTitle

`func (o *MetadataFields) HasEditionTitle() bool`

HasEditionTitle returns a boolean if a field has been set.

### GetEnableCreditsMarkerGeneration

`func (o *MetadataFields) GetEnableCreditsMarkerGeneration() bool`

GetEnableCreditsMarkerGeneration returns the EnableCreditsMarkerGeneration field if non-nil, zero value otherwise.

### GetEnableCreditsMarkerGenerationOk

`func (o *MetadataFields) GetEnableCreditsMarkerGenerationOk() (*bool, bool)`

GetEnableCreditsMarkerGenerationOk returns a tuple with the EnableCreditsMarkerGeneration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCreditsMarkerGeneration

`func (o *MetadataFields) SetEnableCreditsMarkerGeneration(v bool)`

SetEnableCreditsMarkerGeneration sets EnableCreditsMarkerGeneration field to given value.

### HasEnableCreditsMarkerGeneration

`func (o *MetadataFields) HasEnableCreditsMarkerGeneration() bool`

HasEnableCreditsMarkerGeneration returns a boolean if a field has been set.

### GetFilter

`func (o *MetadataFields) GetFilter() []Filter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *MetadataFields) GetFilterOk() (*[]Filter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *MetadataFields) SetFilter(v []Filter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *MetadataFields) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGrandparentArt

`func (o *MetadataFields) GetGrandparentArt() string`

GetGrandparentArt returns the GrandparentArt field if non-nil, zero value otherwise.

### GetGrandparentArtOk

`func (o *MetadataFields) GetGrandparentArtOk() (*string, bool)`

GetGrandparentArtOk returns a tuple with the GrandparentArt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentArt

`func (o *MetadataFields) SetGrandparentArt(v string)`

SetGrandparentArt sets GrandparentArt field to given value.

### HasGrandparentArt

`func (o *MetadataFields) HasGrandparentArt() bool`

HasGrandparentArt returns a boolean if a field has been set.

### GetGrandparentGuid

`func (o *MetadataFields) GetGrandparentGuid() string`

GetGrandparentGuid returns the GrandparentGuid field if non-nil, zero value otherwise.

### GetGrandparentGuidOk

`func (o *MetadataFields) GetGrandparentGuidOk() (*string, bool)`

GetGrandparentGuidOk returns a tuple with the GrandparentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentGuid

`func (o *MetadataFields) SetGrandparentGuid(v string)`

SetGrandparentGuid sets GrandparentGuid field to given value.

### HasGrandparentGuid

`func (o *MetadataFields) HasGrandparentGuid() bool`

HasGrandparentGuid returns a boolean if a field has been set.

### GetGrandparentHero

`func (o *MetadataFields) GetGrandparentHero() string`

GetGrandparentHero returns the GrandparentHero field if non-nil, zero value otherwise.

### GetGrandparentHeroOk

`func (o *MetadataFields) GetGrandparentHeroOk() (*string, bool)`

GetGrandparentHeroOk returns a tuple with the GrandparentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentHero

`func (o *MetadataFields) SetGrandparentHero(v string)`

SetGrandparentHero sets GrandparentHero field to given value.

### HasGrandparentHero

`func (o *MetadataFields) HasGrandparentHero() bool`

HasGrandparentHero returns a boolean if a field has been set.

### GetGrandparentKey

`func (o *MetadataFields) GetGrandparentKey() string`

GetGrandparentKey returns the GrandparentKey field if non-nil, zero value otherwise.

### GetGrandparentKeyOk

`func (o *MetadataFields) GetGrandparentKeyOk() (*string, bool)`

GetGrandparentKeyOk returns a tuple with the GrandparentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentKey

`func (o *MetadataFields) SetGrandparentKey(v string)`

SetGrandparentKey sets GrandparentKey field to given value.

### HasGrandparentKey

`func (o *MetadataFields) HasGrandparentKey() bool`

HasGrandparentKey returns a boolean if a field has been set.

### GetGrandparentRatingKey

`func (o *MetadataFields) GetGrandparentRatingKey() string`

GetGrandparentRatingKey returns the GrandparentRatingKey field if non-nil, zero value otherwise.

### GetGrandparentRatingKeyOk

`func (o *MetadataFields) GetGrandparentRatingKeyOk() (*string, bool)`

GetGrandparentRatingKeyOk returns a tuple with the GrandparentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentRatingKey

`func (o *MetadataFields) SetGrandparentRatingKey(v string)`

SetGrandparentRatingKey sets GrandparentRatingKey field to given value.

### HasGrandparentRatingKey

`func (o *MetadataFields) HasGrandparentRatingKey() bool`

HasGrandparentRatingKey returns a boolean if a field has been set.

### GetGrandparentTheme

`func (o *MetadataFields) GetGrandparentTheme() string`

GetGrandparentTheme returns the GrandparentTheme field if non-nil, zero value otherwise.

### GetGrandparentThemeOk

`func (o *MetadataFields) GetGrandparentThemeOk() (*string, bool)`

GetGrandparentThemeOk returns a tuple with the GrandparentTheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTheme

`func (o *MetadataFields) SetGrandparentTheme(v string)`

SetGrandparentTheme sets GrandparentTheme field to given value.

### HasGrandparentTheme

`func (o *MetadataFields) HasGrandparentTheme() bool`

HasGrandparentTheme returns a boolean if a field has been set.

### GetGrandparentThumb

`func (o *MetadataFields) GetGrandparentThumb() string`

GetGrandparentThumb returns the GrandparentThumb field if non-nil, zero value otherwise.

### GetGrandparentThumbOk

`func (o *MetadataFields) GetGrandparentThumbOk() (*string, bool)`

GetGrandparentThumbOk returns a tuple with the GrandparentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentThumb

`func (o *MetadataFields) SetGrandparentThumb(v string)`

SetGrandparentThumb sets GrandparentThumb field to given value.

### HasGrandparentThumb

`func (o *MetadataFields) HasGrandparentThumb() bool`

HasGrandparentThumb returns a boolean if a field has been set.

### GetGrandparentTitle

`func (o *MetadataFields) GetGrandparentTitle() string`

GetGrandparentTitle returns the GrandparentTitle field if non-nil, zero value otherwise.

### GetGrandparentTitleOk

`func (o *MetadataFields) GetGrandparentTitleOk() (*string, bool)`

GetGrandparentTitleOk returns a tuple with the GrandparentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTitle

`func (o *MetadataFields) SetGrandparentTitle(v string)`

SetGrandparentTitle sets GrandparentTitle field to given value.

### HasGrandparentTitle

`func (o *MetadataFields) HasGrandparentTitle() bool`

HasGrandparentTitle returns a boolean if a field has been set.

### GetGuidValue

`func (o *MetadataFields) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *MetadataFields) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *MetadataFields) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *MetadataFields) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetUpperGuid

`func (o *MetadataFields) GetUpperGuid() []ExternalGuid`

GetUpperGuid returns the UpperGuid field if non-nil, zero value otherwise.

### GetUpperGuidOk

`func (o *MetadataFields) GetUpperGuidOk() (*[]ExternalGuid, bool)`

GetUpperGuidOk returns a tuple with the UpperGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperGuid

`func (o *MetadataFields) SetUpperGuid(v []ExternalGuid)`

SetUpperGuid sets UpperGuid field to given value.

### HasUpperGuid

`func (o *MetadataFields) HasUpperGuid() bool`

HasUpperGuid returns a boolean if a field has been set.

### GetHero

`func (o *MetadataFields) GetHero() string`

GetHero returns the Hero field if non-nil, zero value otherwise.

### GetHeroOk

`func (o *MetadataFields) GetHeroOk() (*string, bool)`

GetHeroOk returns a tuple with the Hero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHero

`func (o *MetadataFields) SetHero(v string)`

SetHero sets Hero field to given value.

### HasHero

`func (o *MetadataFields) HasHero() bool`

HasHero returns a boolean if a field has been set.

### GetImage

`func (o *MetadataFields) GetImage() []Image`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *MetadataFields) GetImageOk() (*[]Image, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *MetadataFields) SetImage(v []Image)`

SetImage sets Image field to given value.

### HasImage

`func (o *MetadataFields) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetIndex

`func (o *MetadataFields) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *MetadataFields) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *MetadataFields) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *MetadataFields) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetKey

`func (o *MetadataFields) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *MetadataFields) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *MetadataFields) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *MetadataFields) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageOverride

`func (o *MetadataFields) GetLanguageOverride() string`

GetLanguageOverride returns the LanguageOverride field if non-nil, zero value otherwise.

### GetLanguageOverrideOk

`func (o *MetadataFields) GetLanguageOverrideOk() (*string, bool)`

GetLanguageOverrideOk returns a tuple with the LanguageOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageOverride

`func (o *MetadataFields) SetLanguageOverride(v string)`

SetLanguageOverride sets LanguageOverride field to given value.

### HasLanguageOverride

`func (o *MetadataFields) HasLanguageOverride() bool`

HasLanguageOverride returns a boolean if a field has been set.

### GetLastRatedAt

`func (o *MetadataFields) GetLastRatedAt() int32`

GetLastRatedAt returns the LastRatedAt field if non-nil, zero value otherwise.

### GetLastRatedAtOk

`func (o *MetadataFields) GetLastRatedAtOk() (*int32, bool)`

GetLastRatedAtOk returns a tuple with the LastRatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRatedAt

`func (o *MetadataFields) SetLastRatedAt(v int32)`

SetLastRatedAt sets LastRatedAt field to given value.

### HasLastRatedAt

`func (o *MetadataFields) HasLastRatedAt() bool`

HasLastRatedAt returns a boolean if a field has been set.

### GetLastViewedAt

`func (o *MetadataFields) GetLastViewedAt() interface{}`

GetLastViewedAt returns the LastViewedAt field if non-nil, zero value otherwise.

### GetLastViewedAtOk

`func (o *MetadataFields) GetLastViewedAtOk() (*interface{}, bool)`

GetLastViewedAtOk returns a tuple with the LastViewedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastViewedAt

`func (o *MetadataFields) SetLastViewedAt(v interface{})`

SetLastViewedAt sets LastViewedAt field to given value.

### HasLastViewedAt

`func (o *MetadataFields) HasLastViewedAt() bool`

HasLastViewedAt returns a boolean if a field has been set.

### GetLeafCount

`func (o *MetadataFields) GetLeafCount() int32`

GetLeafCount returns the LeafCount field if non-nil, zero value otherwise.

### GetLeafCountOk

`func (o *MetadataFields) GetLeafCountOk() (*int32, bool)`

GetLeafCountOk returns a tuple with the LeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeafCount

`func (o *MetadataFields) SetLeafCount(v int32)`

SetLeafCount sets LeafCount field to given value.

### HasLeafCount

`func (o *MetadataFields) HasLeafCount() bool`

HasLeafCount returns a boolean if a field has been set.

### GetOriginallyAvailableAt

`func (o *MetadataFields) GetOriginallyAvailableAt() string`

GetOriginallyAvailableAt returns the OriginallyAvailableAt field if non-nil, zero value otherwise.

### GetOriginallyAvailableAtOk

`func (o *MetadataFields) GetOriginallyAvailableAtOk() (*string, bool)`

GetOriginallyAvailableAtOk returns a tuple with the OriginallyAvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginallyAvailableAt

`func (o *MetadataFields) SetOriginallyAvailableAt(v string)`

SetOriginallyAvailableAt sets OriginallyAvailableAt field to given value.

### HasOriginallyAvailableAt

`func (o *MetadataFields) HasOriginallyAvailableAt() bool`

HasOriginallyAvailableAt returns a boolean if a field has been set.

### GetOriginalTitle

`func (o *MetadataFields) GetOriginalTitle() string`

GetOriginalTitle returns the OriginalTitle field if non-nil, zero value otherwise.

### GetOriginalTitleOk

`func (o *MetadataFields) GetOriginalTitleOk() (*string, bool)`

GetOriginalTitleOk returns a tuple with the OriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTitle

`func (o *MetadataFields) SetOriginalTitle(v string)`

SetOriginalTitle sets OriginalTitle field to given value.

### HasOriginalTitle

`func (o *MetadataFields) HasOriginalTitle() bool`

HasOriginalTitle returns a boolean if a field has been set.

### GetParentGuid

`func (o *MetadataFields) GetParentGuid() string`

GetParentGuid returns the ParentGuid field if non-nil, zero value otherwise.

### GetParentGuidOk

`func (o *MetadataFields) GetParentGuidOk() (*string, bool)`

GetParentGuidOk returns a tuple with the ParentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentGuid

`func (o *MetadataFields) SetParentGuid(v string)`

SetParentGuid sets ParentGuid field to given value.

### HasParentGuid

`func (o *MetadataFields) HasParentGuid() bool`

HasParentGuid returns a boolean if a field has been set.

### GetParentHero

`func (o *MetadataFields) GetParentHero() string`

GetParentHero returns the ParentHero field if non-nil, zero value otherwise.

### GetParentHeroOk

`func (o *MetadataFields) GetParentHeroOk() (*string, bool)`

GetParentHeroOk returns a tuple with the ParentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentHero

`func (o *MetadataFields) SetParentHero(v string)`

SetParentHero sets ParentHero field to given value.

### HasParentHero

`func (o *MetadataFields) HasParentHero() bool`

HasParentHero returns a boolean if a field has been set.

### GetParentIndex

`func (o *MetadataFields) GetParentIndex() int32`

GetParentIndex returns the ParentIndex field if non-nil, zero value otherwise.

### GetParentIndexOk

`func (o *MetadataFields) GetParentIndexOk() (*int32, bool)`

GetParentIndexOk returns a tuple with the ParentIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentIndex

`func (o *MetadataFields) SetParentIndex(v int32)`

SetParentIndex sets ParentIndex field to given value.

### HasParentIndex

`func (o *MetadataFields) HasParentIndex() bool`

HasParentIndex returns a boolean if a field has been set.

### GetParentKey

`func (o *MetadataFields) GetParentKey() string`

GetParentKey returns the ParentKey field if non-nil, zero value otherwise.

### GetParentKeyOk

`func (o *MetadataFields) GetParentKeyOk() (*string, bool)`

GetParentKeyOk returns a tuple with the ParentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentKey

`func (o *MetadataFields) SetParentKey(v string)`

SetParentKey sets ParentKey field to given value.

### HasParentKey

`func (o *MetadataFields) HasParentKey() bool`

HasParentKey returns a boolean if a field has been set.

### GetParentRatingKey

`func (o *MetadataFields) GetParentRatingKey() string`

GetParentRatingKey returns the ParentRatingKey field if non-nil, zero value otherwise.

### GetParentRatingKeyOk

`func (o *MetadataFields) GetParentRatingKeyOk() (*string, bool)`

GetParentRatingKeyOk returns a tuple with the ParentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentRatingKey

`func (o *MetadataFields) SetParentRatingKey(v string)`

SetParentRatingKey sets ParentRatingKey field to given value.

### HasParentRatingKey

`func (o *MetadataFields) HasParentRatingKey() bool`

HasParentRatingKey returns a boolean if a field has been set.

### GetParentThumb

`func (o *MetadataFields) GetParentThumb() string`

GetParentThumb returns the ParentThumb field if non-nil, zero value otherwise.

### GetParentThumbOk

`func (o *MetadataFields) GetParentThumbOk() (*string, bool)`

GetParentThumbOk returns a tuple with the ParentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentThumb

`func (o *MetadataFields) SetParentThumb(v string)`

SetParentThumb sets ParentThumb field to given value.

### HasParentThumb

`func (o *MetadataFields) HasParentThumb() bool`

HasParentThumb returns a boolean if a field has been set.

### GetParentTitle

`func (o *MetadataFields) GetParentTitle() string`

GetParentTitle returns the ParentTitle field if non-nil, zero value otherwise.

### GetParentTitleOk

`func (o *MetadataFields) GetParentTitleOk() (*string, bool)`

GetParentTitleOk returns a tuple with the ParentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentTitle

`func (o *MetadataFields) SetParentTitle(v string)`

SetParentTitle sets ParentTitle field to given value.

### HasParentTitle

`func (o *MetadataFields) HasParentTitle() bool`

HasParentTitle returns a boolean if a field has been set.

### GetPlaylistItemID

`func (o *MetadataFields) GetPlaylistItemID() int32`

GetPlaylistItemID returns the PlaylistItemID field if non-nil, zero value otherwise.

### GetPlaylistItemIDOk

`func (o *MetadataFields) GetPlaylistItemIDOk() (*int32, bool)`

GetPlaylistItemIDOk returns a tuple with the PlaylistItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylistItemID

`func (o *MetadataFields) SetPlaylistItemID(v int32)`

SetPlaylistItemID sets PlaylistItemID field to given value.

### HasPlaylistItemID

`func (o *MetadataFields) HasPlaylistItemID() bool`

HasPlaylistItemID returns a boolean if a field has been set.

### GetPrimaryExtraKey

`func (o *MetadataFields) GetPrimaryExtraKey() string`

GetPrimaryExtraKey returns the PrimaryExtraKey field if non-nil, zero value otherwise.

### GetPrimaryExtraKeyOk

`func (o *MetadataFields) GetPrimaryExtraKeyOk() (*string, bool)`

GetPrimaryExtraKeyOk returns a tuple with the PrimaryExtraKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryExtraKey

`func (o *MetadataFields) SetPrimaryExtraKey(v string)`

SetPrimaryExtraKey sets PrimaryExtraKey field to given value.

### HasPrimaryExtraKey

`func (o *MetadataFields) HasPrimaryExtraKey() bool`

HasPrimaryExtraKey returns a boolean if a field has been set.

### GetPrompt

`func (o *MetadataFields) GetPrompt() string`

GetPrompt returns the Prompt field if non-nil, zero value otherwise.

### GetPromptOk

`func (o *MetadataFields) GetPromptOk() (*string, bool)`

GetPromptOk returns a tuple with the Prompt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrompt

`func (o *MetadataFields) SetPrompt(v string)`

SetPrompt sets Prompt field to given value.

### HasPrompt

`func (o *MetadataFields) HasPrompt() bool`

HasPrompt returns a boolean if a field has been set.

### GetRatingCount

`func (o *MetadataFields) GetRatingCount() int32`

GetRatingCount returns the RatingCount field if non-nil, zero value otherwise.

### GetRatingCountOk

`func (o *MetadataFields) GetRatingCountOk() (*int32, bool)`

GetRatingCountOk returns a tuple with the RatingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingCount

`func (o *MetadataFields) SetRatingCount(v int32)`

SetRatingCount sets RatingCount field to given value.

### HasRatingCount

`func (o *MetadataFields) HasRatingCount() bool`

HasRatingCount returns a boolean if a field has been set.

### GetRatingImage

`func (o *MetadataFields) GetRatingImage() string`

GetRatingImage returns the RatingImage field if non-nil, zero value otherwise.

### GetRatingImageOk

`func (o *MetadataFields) GetRatingImageOk() (*string, bool)`

GetRatingImageOk returns a tuple with the RatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingImage

`func (o *MetadataFields) SetRatingImage(v string)`

SetRatingImage sets RatingImage field to given value.

### HasRatingImage

`func (o *MetadataFields) HasRatingImage() bool`

HasRatingImage returns a boolean if a field has been set.

### GetRatingKey

`func (o *MetadataFields) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *MetadataFields) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *MetadataFields) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *MetadataFields) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetSort

`func (o *MetadataFields) GetSort() []Sort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *MetadataFields) GetSortOk() (*[]Sort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *MetadataFields) SetSort(v []Sort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *MetadataFields) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetSearch

`func (o *MetadataFields) GetSearch() bool`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *MetadataFields) GetSearchOk() (*bool, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *MetadataFields) SetSearch(v bool)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *MetadataFields) HasSearch() bool`

HasSearch returns a boolean if a field has been set.

### GetSecondary

`func (o *MetadataFields) GetSecondary() bool`

GetSecondary returns the Secondary field if non-nil, zero value otherwise.

### GetSecondaryOk

`func (o *MetadataFields) GetSecondaryOk() (*bool, bool)`

GetSecondaryOk returns a tuple with the Secondary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondary

`func (o *MetadataFields) SetSecondary(v bool)`

SetSecondary sets Secondary field to given value.

### HasSecondary

`func (o *MetadataFields) HasSecondary() bool`

HasSecondary returns a boolean if a field has been set.

### GetSkipChildren

`func (o *MetadataFields) GetSkipChildren() MetaItemSkipChildren`

GetSkipChildren returns the SkipChildren field if non-nil, zero value otherwise.

### GetSkipChildrenOk

`func (o *MetadataFields) GetSkipChildrenOk() (*MetaItemSkipChildren, bool)`

GetSkipChildrenOk returns a tuple with the SkipChildren field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipChildren

`func (o *MetadataFields) SetSkipChildren(v MetaItemSkipChildren)`

SetSkipChildren sets SkipChildren field to given value.

### HasSkipChildren

`func (o *MetadataFields) HasSkipChildren() bool`

HasSkipChildren returns a boolean if a field has been set.

### GetSkipParent

`func (o *MetadataFields) GetSkipParent() MetaItemSkipParent`

GetSkipParent returns the SkipParent field if non-nil, zero value otherwise.

### GetSkipParentOk

`func (o *MetadataFields) GetSkipParentOk() (*MetaItemSkipParent, bool)`

GetSkipParentOk returns a tuple with the SkipParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipParent

`func (o *MetadataFields) SetSkipParent(v MetaItemSkipParent)`

SetSkipParent sets SkipParent field to given value.

### HasSkipParent

`func (o *MetadataFields) HasSkipParent() bool`

HasSkipParent returns a boolean if a field has been set.

### GetSlug

`func (o *MetadataFields) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *MetadataFields) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *MetadataFields) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *MetadataFields) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetSourceURI

`func (o *MetadataFields) GetSourceURI() string`

GetSourceURI returns the SourceURI field if non-nil, zero value otherwise.

### GetSourceURIOk

`func (o *MetadataFields) GetSourceURIOk() (*string, bool)`

GetSourceURIOk returns a tuple with the SourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceURI

`func (o *MetadataFields) SetSourceURI(v string)`

SetSourceURI sets SourceURI field to given value.

### HasSourceURI

`func (o *MetadataFields) HasSourceURI() bool`

HasSourceURI returns a boolean if a field has been set.

### GetStudio

`func (o *MetadataFields) GetStudio() string`

GetStudio returns the Studio field if non-nil, zero value otherwise.

### GetStudioOk

`func (o *MetadataFields) GetStudioOk() (*string, bool)`

GetStudioOk returns a tuple with the Studio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStudio

`func (o *MetadataFields) SetStudio(v string)`

SetStudio sets Studio field to given value.

### HasStudio

`func (o *MetadataFields) HasStudio() bool`

HasStudio returns a boolean if a field has been set.

### GetSubtype

`func (o *MetadataFields) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *MetadataFields) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *MetadataFields) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *MetadataFields) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetSummary

`func (o *MetadataFields) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *MetadataFields) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *MetadataFields) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *MetadataFields) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTagline

`func (o *MetadataFields) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *MetadataFields) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *MetadataFields) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *MetadataFields) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetTheme

`func (o *MetadataFields) GetTheme() string`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *MetadataFields) GetThemeOk() (*string, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *MetadataFields) SetTheme(v string)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *MetadataFields) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetThumb

`func (o *MetadataFields) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *MetadataFields) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *MetadataFields) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *MetadataFields) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetThumbBlurHash

`func (o *MetadataFields) GetThumbBlurHash() string`

GetThumbBlurHash returns the ThumbBlurHash field if non-nil, zero value otherwise.

### GetThumbBlurHashOk

`func (o *MetadataFields) GetThumbBlurHashOk() (*string, bool)`

GetThumbBlurHashOk returns a tuple with the ThumbBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbBlurHash

`func (o *MetadataFields) SetThumbBlurHash(v string)`

SetThumbBlurHash sets ThumbBlurHash field to given value.

### HasThumbBlurHash

`func (o *MetadataFields) HasThumbBlurHash() bool`

HasThumbBlurHash returns a boolean if a field has been set.

### GetTitleSort

`func (o *MetadataFields) GetTitleSort() string`

GetTitleSort returns the TitleSort field if non-nil, zero value otherwise.

### GetTitleSortOk

`func (o *MetadataFields) GetTitleSortOk() (*string, bool)`

GetTitleSortOk returns a tuple with the TitleSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSort

`func (o *MetadataFields) SetTitleSort(v string)`

SetTitleSort sets TitleSort field to given value.

### HasTitleSort

`func (o *MetadataFields) HasTitleSort() bool`

HasTitleSort returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *MetadataFields) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *MetadataFields) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *MetadataFields) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *MetadataFields) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUseOriginalTitle

`func (o *MetadataFields) GetUseOriginalTitle() MetaItemUseOriginalTitle`

GetUseOriginalTitle returns the UseOriginalTitle field if non-nil, zero value otherwise.

### GetUseOriginalTitleOk

`func (o *MetadataFields) GetUseOriginalTitleOk() (*MetaItemUseOriginalTitle, bool)`

GetUseOriginalTitleOk returns a tuple with the UseOriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseOriginalTitle

`func (o *MetadataFields) SetUseOriginalTitle(v MetaItemUseOriginalTitle)`

SetUseOriginalTitle sets UseOriginalTitle field to given value.

### HasUseOriginalTitle

`func (o *MetadataFields) HasUseOriginalTitle() bool`

HasUseOriginalTitle returns a boolean if a field has been set.

### GetUserRating

`func (o *MetadataFields) GetUserRating() float32`

GetUserRating returns the UserRating field if non-nil, zero value otherwise.

### GetUserRatingOk

`func (o *MetadataFields) GetUserRatingOk() (*float32, bool)`

GetUserRatingOk returns a tuple with the UserRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRating

`func (o *MetadataFields) SetUserRating(v float32)`

SetUserRating sets UserRating field to given value.

### HasUserRating

`func (o *MetadataFields) HasUserRating() bool`

HasUserRating returns a boolean if a field has been set.

### GetViewCount

`func (o *MetadataFields) GetViewCount() int32`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *MetadataFields) GetViewCountOk() (*int32, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *MetadataFields) SetViewCount(v int32)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *MetadataFields) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### GetViewedLeafCount

`func (o *MetadataFields) GetViewedLeafCount() int32`

GetViewedLeafCount returns the ViewedLeafCount field if non-nil, zero value otherwise.

### GetViewedLeafCountOk

`func (o *MetadataFields) GetViewedLeafCountOk() (*int32, bool)`

GetViewedLeafCountOk returns a tuple with the ViewedLeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewedLeafCount

`func (o *MetadataFields) SetViewedLeafCount(v int32)`

SetViewedLeafCount sets ViewedLeafCount field to given value.

### HasViewedLeafCount

`func (o *MetadataFields) HasViewedLeafCount() bool`

HasViewedLeafCount returns a boolean if a field has been set.

### GetViewOffset

`func (o *MetadataFields) GetViewOffset() int32`

GetViewOffset returns the ViewOffset field if non-nil, zero value otherwise.

### GetViewOffsetOk

`func (o *MetadataFields) GetViewOffsetOk() (*int32, bool)`

GetViewOffsetOk returns a tuple with the ViewOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewOffset

`func (o *MetadataFields) SetViewOffset(v int32)`

SetViewOffset sets ViewOffset field to given value.

### HasViewOffset

`func (o *MetadataFields) HasViewOffset() bool`

HasViewOffset returns a boolean if a field has been set.

### GetYear

`func (o *MetadataFields) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *MetadataFields) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *MetadataFields) SetYear(v int32)`

SetYear sets Year field to given value.

### HasYear

`func (o *MetadataFields) HasYear() bool`

HasYear returns a boolean if a field has been set.

### GetLibrarySectionID

`func (o *MetadataFields) GetLibrarySectionID() int64`

GetLibrarySectionID returns the LibrarySectionID field if non-nil, zero value otherwise.

### GetLibrarySectionIDOk

`func (o *MetadataFields) GetLibrarySectionIDOk() (*int64, bool)`

GetLibrarySectionIDOk returns a tuple with the LibrarySectionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrarySectionID

`func (o *MetadataFields) SetLibrarySectionID(v int64)`

SetLibrarySectionID sets LibrarySectionID field to given value.

### HasLibrarySectionID

`func (o *MetadataFields) HasLibrarySectionID() bool`

HasLibrarySectionID returns a boolean if a field has been set.

### GetSkipCount

`func (o *MetadataFields) GetSkipCount() int32`

GetSkipCount returns the SkipCount field if non-nil, zero value otherwise.

### GetSkipCountOk

`func (o *MetadataFields) GetSkipCountOk() (*int32, bool)`

GetSkipCountOk returns a tuple with the SkipCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipCount

`func (o *MetadataFields) SetSkipCount(v int32)`

SetSkipCount sets SkipCount field to given value.

### HasSkipCount

`func (o *MetadataFields) HasSkipCount() bool`

HasSkipCount returns a boolean if a field has been set.

### GetMusicAnalysisVersion

`func (o *MetadataFields) GetMusicAnalysisVersion() int32`

GetMusicAnalysisVersion returns the MusicAnalysisVersion field if non-nil, zero value otherwise.

### GetMusicAnalysisVersionOk

`func (o *MetadataFields) GetMusicAnalysisVersionOk() (*int32, bool)`

GetMusicAnalysisVersionOk returns a tuple with the MusicAnalysisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMusicAnalysisVersion

`func (o *MetadataFields) SetMusicAnalysisVersion(v int32)`

SetMusicAnalysisVersion sets MusicAnalysisVersion field to given value.

### HasMusicAnalysisVersion

`func (o *MetadataFields) HasMusicAnalysisVersion() bool`

HasMusicAnalysisVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


