# CommonMetadataFields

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

## Methods

### NewCommonMetadataFields

`func NewCommonMetadataFields() *CommonMetadataFields`

NewCommonMetadataFields instantiates a new CommonMetadataFields object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommonMetadataFieldsWithDefaults

`func NewCommonMetadataFieldsWithDefaults() *CommonMetadataFields`

NewCommonMetadataFieldsWithDefaults instantiates a new CommonMetadataFields object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *CommonMetadataFields) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CommonMetadataFields) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CommonMetadataFields) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *CommonMetadataFields) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *CommonMetadataFields) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CommonMetadataFields) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CommonMetadataFields) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CommonMetadataFields) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAbsoluteIndex

`func (o *CommonMetadataFields) GetAbsoluteIndex() int32`

GetAbsoluteIndex returns the AbsoluteIndex field if non-nil, zero value otherwise.

### GetAbsoluteIndexOk

`func (o *CommonMetadataFields) GetAbsoluteIndexOk() (*int32, bool)`

GetAbsoluteIndexOk returns a tuple with the AbsoluteIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbsoluteIndex

`func (o *CommonMetadataFields) SetAbsoluteIndex(v int32)`

SetAbsoluteIndex sets AbsoluteIndex field to given value.

### HasAbsoluteIndex

`func (o *CommonMetadataFields) HasAbsoluteIndex() bool`

HasAbsoluteIndex returns a boolean if a field has been set.

### GetAddedAt

`func (o *CommonMetadataFields) GetAddedAt() int64`

GetAddedAt returns the AddedAt field if non-nil, zero value otherwise.

### GetAddedAtOk

`func (o *CommonMetadataFields) GetAddedAtOk() (*int64, bool)`

GetAddedAtOk returns a tuple with the AddedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedAt

`func (o *CommonMetadataFields) SetAddedAt(v int64)`

SetAddedAt sets AddedAt field to given value.

### HasAddedAt

`func (o *CommonMetadataFields) HasAddedAt() bool`

HasAddedAt returns a boolean if a field has been set.

### GetArt

`func (o *CommonMetadataFields) GetArt() string`

GetArt returns the Art field if non-nil, zero value otherwise.

### GetArtOk

`func (o *CommonMetadataFields) GetArtOk() (*string, bool)`

GetArtOk returns a tuple with the Art field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArt

`func (o *CommonMetadataFields) SetArt(v string)`

SetArt sets Art field to given value.

### HasArt

`func (o *CommonMetadataFields) HasArt() bool`

HasArt returns a boolean if a field has been set.

### GetArtBlurHash

`func (o *CommonMetadataFields) GetArtBlurHash() string`

GetArtBlurHash returns the ArtBlurHash field if non-nil, zero value otherwise.

### GetArtBlurHashOk

`func (o *CommonMetadataFields) GetArtBlurHashOk() (*string, bool)`

GetArtBlurHashOk returns a tuple with the ArtBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArtBlurHash

`func (o *CommonMetadataFields) SetArtBlurHash(v string)`

SetArtBlurHash sets ArtBlurHash field to given value.

### HasArtBlurHash

`func (o *CommonMetadataFields) HasArtBlurHash() bool`

HasArtBlurHash returns a boolean if a field has been set.

### GetAudienceRating

`func (o *CommonMetadataFields) GetAudienceRating() float32`

GetAudienceRating returns the AudienceRating field if non-nil, zero value otherwise.

### GetAudienceRatingOk

`func (o *CommonMetadataFields) GetAudienceRatingOk() (*float32, bool)`

GetAudienceRatingOk returns a tuple with the AudienceRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRating

`func (o *CommonMetadataFields) SetAudienceRating(v float32)`

SetAudienceRating sets AudienceRating field to given value.

### HasAudienceRating

`func (o *CommonMetadataFields) HasAudienceRating() bool`

HasAudienceRating returns a boolean if a field has been set.

### GetAudienceRatingImage

`func (o *CommonMetadataFields) GetAudienceRatingImage() string`

GetAudienceRatingImage returns the AudienceRatingImage field if non-nil, zero value otherwise.

### GetAudienceRatingImageOk

`func (o *CommonMetadataFields) GetAudienceRatingImageOk() (*string, bool)`

GetAudienceRatingImageOk returns a tuple with the AudienceRatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudienceRatingImage

`func (o *CommonMetadataFields) SetAudienceRatingImage(v string)`

SetAudienceRatingImage sets AudienceRatingImage field to given value.

### HasAudienceRatingImage

`func (o *CommonMetadataFields) HasAudienceRatingImage() bool`

HasAudienceRatingImage returns a boolean if a field has been set.

### GetBanner

`func (o *CommonMetadataFields) GetBanner() string`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *CommonMetadataFields) GetBannerOk() (*string, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *CommonMetadataFields) SetBanner(v string)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *CommonMetadataFields) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### GetChapterSource

`func (o *CommonMetadataFields) GetChapterSource() string`

GetChapterSource returns the ChapterSource field if non-nil, zero value otherwise.

### GetChapterSourceOk

`func (o *CommonMetadataFields) GetChapterSourceOk() (*string, bool)`

GetChapterSourceOk returns a tuple with the ChapterSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChapterSource

`func (o *CommonMetadataFields) SetChapterSource(v string)`

SetChapterSource sets ChapterSource field to given value.

### HasChapterSource

`func (o *CommonMetadataFields) HasChapterSource() bool`

HasChapterSource returns a boolean if a field has been set.

### GetChildCount

`func (o *CommonMetadataFields) GetChildCount() int32`

GetChildCount returns the ChildCount field if non-nil, zero value otherwise.

### GetChildCountOk

`func (o *CommonMetadataFields) GetChildCountOk() (*int32, bool)`

GetChildCountOk returns a tuple with the ChildCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildCount

`func (o *CommonMetadataFields) SetChildCount(v int32)`

SetChildCount sets ChildCount field to given value.

### HasChildCount

`func (o *CommonMetadataFields) HasChildCount() bool`

HasChildCount returns a boolean if a field has been set.

### GetComposite

`func (o *CommonMetadataFields) GetComposite() string`

GetComposite returns the Composite field if non-nil, zero value otherwise.

### GetCompositeOk

`func (o *CommonMetadataFields) GetCompositeOk() (*string, bool)`

GetCompositeOk returns a tuple with the Composite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComposite

`func (o *CommonMetadataFields) SetComposite(v string)`

SetComposite sets Composite field to given value.

### HasComposite

`func (o *CommonMetadataFields) HasComposite() bool`

HasComposite returns a boolean if a field has been set.

### GetContentRating

`func (o *CommonMetadataFields) GetContentRating() string`

GetContentRating returns the ContentRating field if non-nil, zero value otherwise.

### GetContentRatingOk

`func (o *CommonMetadataFields) GetContentRatingOk() (*string, bool)`

GetContentRatingOk returns a tuple with the ContentRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRating

`func (o *CommonMetadataFields) SetContentRating(v string)`

SetContentRating sets ContentRating field to given value.

### HasContentRating

`func (o *CommonMetadataFields) HasContentRating() bool`

HasContentRating returns a boolean if a field has been set.

### GetDistance

`func (o *CommonMetadataFields) GetDistance() int32`

GetDistance returns the Distance field if non-nil, zero value otherwise.

### GetDistanceOk

`func (o *CommonMetadataFields) GetDistanceOk() (*int32, bool)`

GetDistanceOk returns a tuple with the Distance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistance

`func (o *CommonMetadataFields) SetDistance(v int32)`

SetDistance sets Distance field to given value.

### HasDistance

`func (o *CommonMetadataFields) HasDistance() bool`

HasDistance returns a boolean if a field has been set.

### GetDuration

`func (o *CommonMetadataFields) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *CommonMetadataFields) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *CommonMetadataFields) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *CommonMetadataFields) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEditionTitle

`func (o *CommonMetadataFields) GetEditionTitle() string`

GetEditionTitle returns the EditionTitle field if non-nil, zero value otherwise.

### GetEditionTitleOk

`func (o *CommonMetadataFields) GetEditionTitleOk() (*string, bool)`

GetEditionTitleOk returns a tuple with the EditionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditionTitle

`func (o *CommonMetadataFields) SetEditionTitle(v string)`

SetEditionTitle sets EditionTitle field to given value.

### HasEditionTitle

`func (o *CommonMetadataFields) HasEditionTitle() bool`

HasEditionTitle returns a boolean if a field has been set.

### GetEnableCreditsMarkerGeneration

`func (o *CommonMetadataFields) GetEnableCreditsMarkerGeneration() bool`

GetEnableCreditsMarkerGeneration returns the EnableCreditsMarkerGeneration field if non-nil, zero value otherwise.

### GetEnableCreditsMarkerGenerationOk

`func (o *CommonMetadataFields) GetEnableCreditsMarkerGenerationOk() (*bool, bool)`

GetEnableCreditsMarkerGenerationOk returns a tuple with the EnableCreditsMarkerGeneration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCreditsMarkerGeneration

`func (o *CommonMetadataFields) SetEnableCreditsMarkerGeneration(v bool)`

SetEnableCreditsMarkerGeneration sets EnableCreditsMarkerGeneration field to given value.

### HasEnableCreditsMarkerGeneration

`func (o *CommonMetadataFields) HasEnableCreditsMarkerGeneration() bool`

HasEnableCreditsMarkerGeneration returns a boolean if a field has been set.

### GetFilter

`func (o *CommonMetadataFields) GetFilter() []Filter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *CommonMetadataFields) GetFilterOk() (*[]Filter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *CommonMetadataFields) SetFilter(v []Filter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *CommonMetadataFields) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGrandparentArt

`func (o *CommonMetadataFields) GetGrandparentArt() string`

GetGrandparentArt returns the GrandparentArt field if non-nil, zero value otherwise.

### GetGrandparentArtOk

`func (o *CommonMetadataFields) GetGrandparentArtOk() (*string, bool)`

GetGrandparentArtOk returns a tuple with the GrandparentArt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentArt

`func (o *CommonMetadataFields) SetGrandparentArt(v string)`

SetGrandparentArt sets GrandparentArt field to given value.

### HasGrandparentArt

`func (o *CommonMetadataFields) HasGrandparentArt() bool`

HasGrandparentArt returns a boolean if a field has been set.

### GetGrandparentGuid

`func (o *CommonMetadataFields) GetGrandparentGuid() string`

GetGrandparentGuid returns the GrandparentGuid field if non-nil, zero value otherwise.

### GetGrandparentGuidOk

`func (o *CommonMetadataFields) GetGrandparentGuidOk() (*string, bool)`

GetGrandparentGuidOk returns a tuple with the GrandparentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentGuid

`func (o *CommonMetadataFields) SetGrandparentGuid(v string)`

SetGrandparentGuid sets GrandparentGuid field to given value.

### HasGrandparentGuid

`func (o *CommonMetadataFields) HasGrandparentGuid() bool`

HasGrandparentGuid returns a boolean if a field has been set.

### GetGrandparentHero

`func (o *CommonMetadataFields) GetGrandparentHero() string`

GetGrandparentHero returns the GrandparentHero field if non-nil, zero value otherwise.

### GetGrandparentHeroOk

`func (o *CommonMetadataFields) GetGrandparentHeroOk() (*string, bool)`

GetGrandparentHeroOk returns a tuple with the GrandparentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentHero

`func (o *CommonMetadataFields) SetGrandparentHero(v string)`

SetGrandparentHero sets GrandparentHero field to given value.

### HasGrandparentHero

`func (o *CommonMetadataFields) HasGrandparentHero() bool`

HasGrandparentHero returns a boolean if a field has been set.

### GetGrandparentKey

`func (o *CommonMetadataFields) GetGrandparentKey() string`

GetGrandparentKey returns the GrandparentKey field if non-nil, zero value otherwise.

### GetGrandparentKeyOk

`func (o *CommonMetadataFields) GetGrandparentKeyOk() (*string, bool)`

GetGrandparentKeyOk returns a tuple with the GrandparentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentKey

`func (o *CommonMetadataFields) SetGrandparentKey(v string)`

SetGrandparentKey sets GrandparentKey field to given value.

### HasGrandparentKey

`func (o *CommonMetadataFields) HasGrandparentKey() bool`

HasGrandparentKey returns a boolean if a field has been set.

### GetGrandparentRatingKey

`func (o *CommonMetadataFields) GetGrandparentRatingKey() string`

GetGrandparentRatingKey returns the GrandparentRatingKey field if non-nil, zero value otherwise.

### GetGrandparentRatingKeyOk

`func (o *CommonMetadataFields) GetGrandparentRatingKeyOk() (*string, bool)`

GetGrandparentRatingKeyOk returns a tuple with the GrandparentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentRatingKey

`func (o *CommonMetadataFields) SetGrandparentRatingKey(v string)`

SetGrandparentRatingKey sets GrandparentRatingKey field to given value.

### HasGrandparentRatingKey

`func (o *CommonMetadataFields) HasGrandparentRatingKey() bool`

HasGrandparentRatingKey returns a boolean if a field has been set.

### GetGrandparentTheme

`func (o *CommonMetadataFields) GetGrandparentTheme() string`

GetGrandparentTheme returns the GrandparentTheme field if non-nil, zero value otherwise.

### GetGrandparentThemeOk

`func (o *CommonMetadataFields) GetGrandparentThemeOk() (*string, bool)`

GetGrandparentThemeOk returns a tuple with the GrandparentTheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTheme

`func (o *CommonMetadataFields) SetGrandparentTheme(v string)`

SetGrandparentTheme sets GrandparentTheme field to given value.

### HasGrandparentTheme

`func (o *CommonMetadataFields) HasGrandparentTheme() bool`

HasGrandparentTheme returns a boolean if a field has been set.

### GetGrandparentThumb

`func (o *CommonMetadataFields) GetGrandparentThumb() string`

GetGrandparentThumb returns the GrandparentThumb field if non-nil, zero value otherwise.

### GetGrandparentThumbOk

`func (o *CommonMetadataFields) GetGrandparentThumbOk() (*string, bool)`

GetGrandparentThumbOk returns a tuple with the GrandparentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentThumb

`func (o *CommonMetadataFields) SetGrandparentThumb(v string)`

SetGrandparentThumb sets GrandparentThumb field to given value.

### HasGrandparentThumb

`func (o *CommonMetadataFields) HasGrandparentThumb() bool`

HasGrandparentThumb returns a boolean if a field has been set.

### GetGrandparentTitle

`func (o *CommonMetadataFields) GetGrandparentTitle() string`

GetGrandparentTitle returns the GrandparentTitle field if non-nil, zero value otherwise.

### GetGrandparentTitleOk

`func (o *CommonMetadataFields) GetGrandparentTitleOk() (*string, bool)`

GetGrandparentTitleOk returns a tuple with the GrandparentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrandparentTitle

`func (o *CommonMetadataFields) SetGrandparentTitle(v string)`

SetGrandparentTitle sets GrandparentTitle field to given value.

### HasGrandparentTitle

`func (o *CommonMetadataFields) HasGrandparentTitle() bool`

HasGrandparentTitle returns a boolean if a field has been set.

### GetGuidValue

`func (o *CommonMetadataFields) GetGuidValue() string`

GetGuidValue returns the GuidValue field if non-nil, zero value otherwise.

### GetGuidValueOk

`func (o *CommonMetadataFields) GetGuidValueOk() (*string, bool)`

GetGuidValueOk returns a tuple with the GuidValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuidValue

`func (o *CommonMetadataFields) SetGuidValue(v string)`

SetGuidValue sets GuidValue field to given value.

### HasGuidValue

`func (o *CommonMetadataFields) HasGuidValue() bool`

HasGuidValue returns a boolean if a field has been set.

### GetUpperGuid

`func (o *CommonMetadataFields) GetUpperGuid() []ExternalGuid`

GetUpperGuid returns the UpperGuid field if non-nil, zero value otherwise.

### GetUpperGuidOk

`func (o *CommonMetadataFields) GetUpperGuidOk() (*[]ExternalGuid, bool)`

GetUpperGuidOk returns a tuple with the UpperGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperGuid

`func (o *CommonMetadataFields) SetUpperGuid(v []ExternalGuid)`

SetUpperGuid sets UpperGuid field to given value.

### HasUpperGuid

`func (o *CommonMetadataFields) HasUpperGuid() bool`

HasUpperGuid returns a boolean if a field has been set.

### GetHero

`func (o *CommonMetadataFields) GetHero() string`

GetHero returns the Hero field if non-nil, zero value otherwise.

### GetHeroOk

`func (o *CommonMetadataFields) GetHeroOk() (*string, bool)`

GetHeroOk returns a tuple with the Hero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHero

`func (o *CommonMetadataFields) SetHero(v string)`

SetHero sets Hero field to given value.

### HasHero

`func (o *CommonMetadataFields) HasHero() bool`

HasHero returns a boolean if a field has been set.

### GetImage

`func (o *CommonMetadataFields) GetImage() []Image`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *CommonMetadataFields) GetImageOk() (*[]Image, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *CommonMetadataFields) SetImage(v []Image)`

SetImage sets Image field to given value.

### HasImage

`func (o *CommonMetadataFields) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetIndex

`func (o *CommonMetadataFields) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *CommonMetadataFields) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *CommonMetadataFields) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *CommonMetadataFields) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetKey

`func (o *CommonMetadataFields) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *CommonMetadataFields) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *CommonMetadataFields) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *CommonMetadataFields) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetLanguageOverride

`func (o *CommonMetadataFields) GetLanguageOverride() string`

GetLanguageOverride returns the LanguageOverride field if non-nil, zero value otherwise.

### GetLanguageOverrideOk

`func (o *CommonMetadataFields) GetLanguageOverrideOk() (*string, bool)`

GetLanguageOverrideOk returns a tuple with the LanguageOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageOverride

`func (o *CommonMetadataFields) SetLanguageOverride(v string)`

SetLanguageOverride sets LanguageOverride field to given value.

### HasLanguageOverride

`func (o *CommonMetadataFields) HasLanguageOverride() bool`

HasLanguageOverride returns a boolean if a field has been set.

### GetLastRatedAt

`func (o *CommonMetadataFields) GetLastRatedAt() int32`

GetLastRatedAt returns the LastRatedAt field if non-nil, zero value otherwise.

### GetLastRatedAtOk

`func (o *CommonMetadataFields) GetLastRatedAtOk() (*int32, bool)`

GetLastRatedAtOk returns a tuple with the LastRatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRatedAt

`func (o *CommonMetadataFields) SetLastRatedAt(v int32)`

SetLastRatedAt sets LastRatedAt field to given value.

### HasLastRatedAt

`func (o *CommonMetadataFields) HasLastRatedAt() bool`

HasLastRatedAt returns a boolean if a field has been set.

### GetLastViewedAt

`func (o *CommonMetadataFields) GetLastViewedAt() interface{}`

GetLastViewedAt returns the LastViewedAt field if non-nil, zero value otherwise.

### GetLastViewedAtOk

`func (o *CommonMetadataFields) GetLastViewedAtOk() (*interface{}, bool)`

GetLastViewedAtOk returns a tuple with the LastViewedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastViewedAt

`func (o *CommonMetadataFields) SetLastViewedAt(v interface{})`

SetLastViewedAt sets LastViewedAt field to given value.

### HasLastViewedAt

`func (o *CommonMetadataFields) HasLastViewedAt() bool`

HasLastViewedAt returns a boolean if a field has been set.

### GetLeafCount

`func (o *CommonMetadataFields) GetLeafCount() int32`

GetLeafCount returns the LeafCount field if non-nil, zero value otherwise.

### GetLeafCountOk

`func (o *CommonMetadataFields) GetLeafCountOk() (*int32, bool)`

GetLeafCountOk returns a tuple with the LeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeafCount

`func (o *CommonMetadataFields) SetLeafCount(v int32)`

SetLeafCount sets LeafCount field to given value.

### HasLeafCount

`func (o *CommonMetadataFields) HasLeafCount() bool`

HasLeafCount returns a boolean if a field has been set.

### GetOriginallyAvailableAt

`func (o *CommonMetadataFields) GetOriginallyAvailableAt() string`

GetOriginallyAvailableAt returns the OriginallyAvailableAt field if non-nil, zero value otherwise.

### GetOriginallyAvailableAtOk

`func (o *CommonMetadataFields) GetOriginallyAvailableAtOk() (*string, bool)`

GetOriginallyAvailableAtOk returns a tuple with the OriginallyAvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginallyAvailableAt

`func (o *CommonMetadataFields) SetOriginallyAvailableAt(v string)`

SetOriginallyAvailableAt sets OriginallyAvailableAt field to given value.

### HasOriginallyAvailableAt

`func (o *CommonMetadataFields) HasOriginallyAvailableAt() bool`

HasOriginallyAvailableAt returns a boolean if a field has been set.

### GetOriginalTitle

`func (o *CommonMetadataFields) GetOriginalTitle() string`

GetOriginalTitle returns the OriginalTitle field if non-nil, zero value otherwise.

### GetOriginalTitleOk

`func (o *CommonMetadataFields) GetOriginalTitleOk() (*string, bool)`

GetOriginalTitleOk returns a tuple with the OriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTitle

`func (o *CommonMetadataFields) SetOriginalTitle(v string)`

SetOriginalTitle sets OriginalTitle field to given value.

### HasOriginalTitle

`func (o *CommonMetadataFields) HasOriginalTitle() bool`

HasOriginalTitle returns a boolean if a field has been set.

### GetParentGuid

`func (o *CommonMetadataFields) GetParentGuid() string`

GetParentGuid returns the ParentGuid field if non-nil, zero value otherwise.

### GetParentGuidOk

`func (o *CommonMetadataFields) GetParentGuidOk() (*string, bool)`

GetParentGuidOk returns a tuple with the ParentGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentGuid

`func (o *CommonMetadataFields) SetParentGuid(v string)`

SetParentGuid sets ParentGuid field to given value.

### HasParentGuid

`func (o *CommonMetadataFields) HasParentGuid() bool`

HasParentGuid returns a boolean if a field has been set.

### GetParentHero

`func (o *CommonMetadataFields) GetParentHero() string`

GetParentHero returns the ParentHero field if non-nil, zero value otherwise.

### GetParentHeroOk

`func (o *CommonMetadataFields) GetParentHeroOk() (*string, bool)`

GetParentHeroOk returns a tuple with the ParentHero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentHero

`func (o *CommonMetadataFields) SetParentHero(v string)`

SetParentHero sets ParentHero field to given value.

### HasParentHero

`func (o *CommonMetadataFields) HasParentHero() bool`

HasParentHero returns a boolean if a field has been set.

### GetParentIndex

`func (o *CommonMetadataFields) GetParentIndex() int32`

GetParentIndex returns the ParentIndex field if non-nil, zero value otherwise.

### GetParentIndexOk

`func (o *CommonMetadataFields) GetParentIndexOk() (*int32, bool)`

GetParentIndexOk returns a tuple with the ParentIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentIndex

`func (o *CommonMetadataFields) SetParentIndex(v int32)`

SetParentIndex sets ParentIndex field to given value.

### HasParentIndex

`func (o *CommonMetadataFields) HasParentIndex() bool`

HasParentIndex returns a boolean if a field has been set.

### GetParentKey

`func (o *CommonMetadataFields) GetParentKey() string`

GetParentKey returns the ParentKey field if non-nil, zero value otherwise.

### GetParentKeyOk

`func (o *CommonMetadataFields) GetParentKeyOk() (*string, bool)`

GetParentKeyOk returns a tuple with the ParentKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentKey

`func (o *CommonMetadataFields) SetParentKey(v string)`

SetParentKey sets ParentKey field to given value.

### HasParentKey

`func (o *CommonMetadataFields) HasParentKey() bool`

HasParentKey returns a boolean if a field has been set.

### GetParentRatingKey

`func (o *CommonMetadataFields) GetParentRatingKey() string`

GetParentRatingKey returns the ParentRatingKey field if non-nil, zero value otherwise.

### GetParentRatingKeyOk

`func (o *CommonMetadataFields) GetParentRatingKeyOk() (*string, bool)`

GetParentRatingKeyOk returns a tuple with the ParentRatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentRatingKey

`func (o *CommonMetadataFields) SetParentRatingKey(v string)`

SetParentRatingKey sets ParentRatingKey field to given value.

### HasParentRatingKey

`func (o *CommonMetadataFields) HasParentRatingKey() bool`

HasParentRatingKey returns a boolean if a field has been set.

### GetParentThumb

`func (o *CommonMetadataFields) GetParentThumb() string`

GetParentThumb returns the ParentThumb field if non-nil, zero value otherwise.

### GetParentThumbOk

`func (o *CommonMetadataFields) GetParentThumbOk() (*string, bool)`

GetParentThumbOk returns a tuple with the ParentThumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentThumb

`func (o *CommonMetadataFields) SetParentThumb(v string)`

SetParentThumb sets ParentThumb field to given value.

### HasParentThumb

`func (o *CommonMetadataFields) HasParentThumb() bool`

HasParentThumb returns a boolean if a field has been set.

### GetParentTitle

`func (o *CommonMetadataFields) GetParentTitle() string`

GetParentTitle returns the ParentTitle field if non-nil, zero value otherwise.

### GetParentTitleOk

`func (o *CommonMetadataFields) GetParentTitleOk() (*string, bool)`

GetParentTitleOk returns a tuple with the ParentTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentTitle

`func (o *CommonMetadataFields) SetParentTitle(v string)`

SetParentTitle sets ParentTitle field to given value.

### HasParentTitle

`func (o *CommonMetadataFields) HasParentTitle() bool`

HasParentTitle returns a boolean if a field has been set.

### GetPlaylistItemID

`func (o *CommonMetadataFields) GetPlaylistItemID() int32`

GetPlaylistItemID returns the PlaylistItemID field if non-nil, zero value otherwise.

### GetPlaylistItemIDOk

`func (o *CommonMetadataFields) GetPlaylistItemIDOk() (*int32, bool)`

GetPlaylistItemIDOk returns a tuple with the PlaylistItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaylistItemID

`func (o *CommonMetadataFields) SetPlaylistItemID(v int32)`

SetPlaylistItemID sets PlaylistItemID field to given value.

### HasPlaylistItemID

`func (o *CommonMetadataFields) HasPlaylistItemID() bool`

HasPlaylistItemID returns a boolean if a field has been set.

### GetPrimaryExtraKey

`func (o *CommonMetadataFields) GetPrimaryExtraKey() string`

GetPrimaryExtraKey returns the PrimaryExtraKey field if non-nil, zero value otherwise.

### GetPrimaryExtraKeyOk

`func (o *CommonMetadataFields) GetPrimaryExtraKeyOk() (*string, bool)`

GetPrimaryExtraKeyOk returns a tuple with the PrimaryExtraKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryExtraKey

`func (o *CommonMetadataFields) SetPrimaryExtraKey(v string)`

SetPrimaryExtraKey sets PrimaryExtraKey field to given value.

### HasPrimaryExtraKey

`func (o *CommonMetadataFields) HasPrimaryExtraKey() bool`

HasPrimaryExtraKey returns a boolean if a field has been set.

### GetPrompt

`func (o *CommonMetadataFields) GetPrompt() string`

GetPrompt returns the Prompt field if non-nil, zero value otherwise.

### GetPromptOk

`func (o *CommonMetadataFields) GetPromptOk() (*string, bool)`

GetPromptOk returns a tuple with the Prompt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrompt

`func (o *CommonMetadataFields) SetPrompt(v string)`

SetPrompt sets Prompt field to given value.

### HasPrompt

`func (o *CommonMetadataFields) HasPrompt() bool`

HasPrompt returns a boolean if a field has been set.

### GetRatingCount

`func (o *CommonMetadataFields) GetRatingCount() int32`

GetRatingCount returns the RatingCount field if non-nil, zero value otherwise.

### GetRatingCountOk

`func (o *CommonMetadataFields) GetRatingCountOk() (*int32, bool)`

GetRatingCountOk returns a tuple with the RatingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingCount

`func (o *CommonMetadataFields) SetRatingCount(v int32)`

SetRatingCount sets RatingCount field to given value.

### HasRatingCount

`func (o *CommonMetadataFields) HasRatingCount() bool`

HasRatingCount returns a boolean if a field has been set.

### GetRatingImage

`func (o *CommonMetadataFields) GetRatingImage() string`

GetRatingImage returns the RatingImage field if non-nil, zero value otherwise.

### GetRatingImageOk

`func (o *CommonMetadataFields) GetRatingImageOk() (*string, bool)`

GetRatingImageOk returns a tuple with the RatingImage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingImage

`func (o *CommonMetadataFields) SetRatingImage(v string)`

SetRatingImage sets RatingImage field to given value.

### HasRatingImage

`func (o *CommonMetadataFields) HasRatingImage() bool`

HasRatingImage returns a boolean if a field has been set.

### GetRatingKey

`func (o *CommonMetadataFields) GetRatingKey() string`

GetRatingKey returns the RatingKey field if non-nil, zero value otherwise.

### GetRatingKeyOk

`func (o *CommonMetadataFields) GetRatingKeyOk() (*string, bool)`

GetRatingKeyOk returns a tuple with the RatingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRatingKey

`func (o *CommonMetadataFields) SetRatingKey(v string)`

SetRatingKey sets RatingKey field to given value.

### HasRatingKey

`func (o *CommonMetadataFields) HasRatingKey() bool`

HasRatingKey returns a boolean if a field has been set.

### GetSort

`func (o *CommonMetadataFields) GetSort() []Sort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *CommonMetadataFields) GetSortOk() (*[]Sort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *CommonMetadataFields) SetSort(v []Sort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *CommonMetadataFields) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetSearch

`func (o *CommonMetadataFields) GetSearch() bool`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *CommonMetadataFields) GetSearchOk() (*bool, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *CommonMetadataFields) SetSearch(v bool)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *CommonMetadataFields) HasSearch() bool`

HasSearch returns a boolean if a field has been set.

### GetSecondary

`func (o *CommonMetadataFields) GetSecondary() bool`

GetSecondary returns the Secondary field if non-nil, zero value otherwise.

### GetSecondaryOk

`func (o *CommonMetadataFields) GetSecondaryOk() (*bool, bool)`

GetSecondaryOk returns a tuple with the Secondary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondary

`func (o *CommonMetadataFields) SetSecondary(v bool)`

SetSecondary sets Secondary field to given value.

### HasSecondary

`func (o *CommonMetadataFields) HasSecondary() bool`

HasSecondary returns a boolean if a field has been set.

### GetSkipChildren

`func (o *CommonMetadataFields) GetSkipChildren() MetaItemSkipChildren`

GetSkipChildren returns the SkipChildren field if non-nil, zero value otherwise.

### GetSkipChildrenOk

`func (o *CommonMetadataFields) GetSkipChildrenOk() (*MetaItemSkipChildren, bool)`

GetSkipChildrenOk returns a tuple with the SkipChildren field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipChildren

`func (o *CommonMetadataFields) SetSkipChildren(v MetaItemSkipChildren)`

SetSkipChildren sets SkipChildren field to given value.

### HasSkipChildren

`func (o *CommonMetadataFields) HasSkipChildren() bool`

HasSkipChildren returns a boolean if a field has been set.

### GetSkipParent

`func (o *CommonMetadataFields) GetSkipParent() MetaItemSkipParent`

GetSkipParent returns the SkipParent field if non-nil, zero value otherwise.

### GetSkipParentOk

`func (o *CommonMetadataFields) GetSkipParentOk() (*MetaItemSkipParent, bool)`

GetSkipParentOk returns a tuple with the SkipParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipParent

`func (o *CommonMetadataFields) SetSkipParent(v MetaItemSkipParent)`

SetSkipParent sets SkipParent field to given value.

### HasSkipParent

`func (o *CommonMetadataFields) HasSkipParent() bool`

HasSkipParent returns a boolean if a field has been set.

### GetSlug

`func (o *CommonMetadataFields) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *CommonMetadataFields) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *CommonMetadataFields) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *CommonMetadataFields) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetSourceURI

`func (o *CommonMetadataFields) GetSourceURI() string`

GetSourceURI returns the SourceURI field if non-nil, zero value otherwise.

### GetSourceURIOk

`func (o *CommonMetadataFields) GetSourceURIOk() (*string, bool)`

GetSourceURIOk returns a tuple with the SourceURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceURI

`func (o *CommonMetadataFields) SetSourceURI(v string)`

SetSourceURI sets SourceURI field to given value.

### HasSourceURI

`func (o *CommonMetadataFields) HasSourceURI() bool`

HasSourceURI returns a boolean if a field has been set.

### GetStudio

`func (o *CommonMetadataFields) GetStudio() string`

GetStudio returns the Studio field if non-nil, zero value otherwise.

### GetStudioOk

`func (o *CommonMetadataFields) GetStudioOk() (*string, bool)`

GetStudioOk returns a tuple with the Studio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStudio

`func (o *CommonMetadataFields) SetStudio(v string)`

SetStudio sets Studio field to given value.

### HasStudio

`func (o *CommonMetadataFields) HasStudio() bool`

HasStudio returns a boolean if a field has been set.

### GetSubtype

`func (o *CommonMetadataFields) GetSubtype() string`

GetSubtype returns the Subtype field if non-nil, zero value otherwise.

### GetSubtypeOk

`func (o *CommonMetadataFields) GetSubtypeOk() (*string, bool)`

GetSubtypeOk returns a tuple with the Subtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtype

`func (o *CommonMetadataFields) SetSubtype(v string)`

SetSubtype sets Subtype field to given value.

### HasSubtype

`func (o *CommonMetadataFields) HasSubtype() bool`

HasSubtype returns a boolean if a field has been set.

### GetSummary

`func (o *CommonMetadataFields) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *CommonMetadataFields) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *CommonMetadataFields) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *CommonMetadataFields) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTagline

`func (o *CommonMetadataFields) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *CommonMetadataFields) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *CommonMetadataFields) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *CommonMetadataFields) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetTheme

`func (o *CommonMetadataFields) GetTheme() string`

GetTheme returns the Theme field if non-nil, zero value otherwise.

### GetThemeOk

`func (o *CommonMetadataFields) GetThemeOk() (*string, bool)`

GetThemeOk returns a tuple with the Theme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTheme

`func (o *CommonMetadataFields) SetTheme(v string)`

SetTheme sets Theme field to given value.

### HasTheme

`func (o *CommonMetadataFields) HasTheme() bool`

HasTheme returns a boolean if a field has been set.

### GetThumb

`func (o *CommonMetadataFields) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *CommonMetadataFields) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *CommonMetadataFields) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *CommonMetadataFields) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetThumbBlurHash

`func (o *CommonMetadataFields) GetThumbBlurHash() string`

GetThumbBlurHash returns the ThumbBlurHash field if non-nil, zero value otherwise.

### GetThumbBlurHashOk

`func (o *CommonMetadataFields) GetThumbBlurHashOk() (*string, bool)`

GetThumbBlurHashOk returns a tuple with the ThumbBlurHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbBlurHash

`func (o *CommonMetadataFields) SetThumbBlurHash(v string)`

SetThumbBlurHash sets ThumbBlurHash field to given value.

### HasThumbBlurHash

`func (o *CommonMetadataFields) HasThumbBlurHash() bool`

HasThumbBlurHash returns a boolean if a field has been set.

### GetTitleSort

`func (o *CommonMetadataFields) GetTitleSort() string`

GetTitleSort returns the TitleSort field if non-nil, zero value otherwise.

### GetTitleSortOk

`func (o *CommonMetadataFields) GetTitleSortOk() (*string, bool)`

GetTitleSortOk returns a tuple with the TitleSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleSort

`func (o *CommonMetadataFields) SetTitleSort(v string)`

SetTitleSort sets TitleSort field to given value.

### HasTitleSort

`func (o *CommonMetadataFields) HasTitleSort() bool`

HasTitleSort returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *CommonMetadataFields) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CommonMetadataFields) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CommonMetadataFields) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *CommonMetadataFields) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUseOriginalTitle

`func (o *CommonMetadataFields) GetUseOriginalTitle() MetaItemUseOriginalTitle`

GetUseOriginalTitle returns the UseOriginalTitle field if non-nil, zero value otherwise.

### GetUseOriginalTitleOk

`func (o *CommonMetadataFields) GetUseOriginalTitleOk() (*MetaItemUseOriginalTitle, bool)`

GetUseOriginalTitleOk returns a tuple with the UseOriginalTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseOriginalTitle

`func (o *CommonMetadataFields) SetUseOriginalTitle(v MetaItemUseOriginalTitle)`

SetUseOriginalTitle sets UseOriginalTitle field to given value.

### HasUseOriginalTitle

`func (o *CommonMetadataFields) HasUseOriginalTitle() bool`

HasUseOriginalTitle returns a boolean if a field has been set.

### GetUserRating

`func (o *CommonMetadataFields) GetUserRating() float32`

GetUserRating returns the UserRating field if non-nil, zero value otherwise.

### GetUserRatingOk

`func (o *CommonMetadataFields) GetUserRatingOk() (*float32, bool)`

GetUserRatingOk returns a tuple with the UserRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRating

`func (o *CommonMetadataFields) SetUserRating(v float32)`

SetUserRating sets UserRating field to given value.

### HasUserRating

`func (o *CommonMetadataFields) HasUserRating() bool`

HasUserRating returns a boolean if a field has been set.

### GetViewCount

`func (o *CommonMetadataFields) GetViewCount() int32`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *CommonMetadataFields) GetViewCountOk() (*int32, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *CommonMetadataFields) SetViewCount(v int32)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *CommonMetadataFields) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### GetViewedLeafCount

`func (o *CommonMetadataFields) GetViewedLeafCount() int32`

GetViewedLeafCount returns the ViewedLeafCount field if non-nil, zero value otherwise.

### GetViewedLeafCountOk

`func (o *CommonMetadataFields) GetViewedLeafCountOk() (*int32, bool)`

GetViewedLeafCountOk returns a tuple with the ViewedLeafCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewedLeafCount

`func (o *CommonMetadataFields) SetViewedLeafCount(v int32)`

SetViewedLeafCount sets ViewedLeafCount field to given value.

### HasViewedLeafCount

`func (o *CommonMetadataFields) HasViewedLeafCount() bool`

HasViewedLeafCount returns a boolean if a field has been set.

### GetViewOffset

`func (o *CommonMetadataFields) GetViewOffset() int32`

GetViewOffset returns the ViewOffset field if non-nil, zero value otherwise.

### GetViewOffsetOk

`func (o *CommonMetadataFields) GetViewOffsetOk() (*int32, bool)`

GetViewOffsetOk returns a tuple with the ViewOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewOffset

`func (o *CommonMetadataFields) SetViewOffset(v int32)`

SetViewOffset sets ViewOffset field to given value.

### HasViewOffset

`func (o *CommonMetadataFields) HasViewOffset() bool`

HasViewOffset returns a boolean if a field has been set.

### GetYear

`func (o *CommonMetadataFields) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *CommonMetadataFields) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *CommonMetadataFields) SetYear(v int32)`

SetYear sets Year field to given value.

### HasYear

`func (o *CommonMetadataFields) HasYear() bool`

HasYear returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


