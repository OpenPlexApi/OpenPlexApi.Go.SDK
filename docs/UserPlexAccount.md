# UserPlexAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** | The title of the account (username or friendly name) | 
**AdsConsent** | Pointer to **NullableBool** | Unknown | [optional] 
**AdsConsentReminderAt** | Pointer to **NullableInt64** | Ads consent reminder time in Unix seconds, or null. | [optional] 
**AdsConsentSetAt** | Pointer to **NullableInt64** | Time ads consent was set, in Unix seconds, or null. | [optional] 
**Anonymous** | Pointer to **NullableBool** | Unknown | [optional] [default to false]
**AttributionPartner** | Pointer to **NullableString** |  | [optional] 
**AuthToken** | **string** | The account token | 
**BackupCodesCreated** | Pointer to **bool** | If the two-factor authentication backup codes have been created | [optional] [default to false]
**Confirmed** | Pointer to **bool** | If the account has been confirmed | [optional] [default to false]
**Country** | Pointer to **string** | The account country | [optional] 
**Email** | **string** | The account email address | 
**EmailOnlyAuth** | Pointer to **bool** | If login with email only is enabled | [optional] [default to false]
**Entitlements** | Pointer to **[]string** | List of devices your allowed to use with this account | [optional] 
**ExperimentalFeatures** | Pointer to **bool** | If experimental features are enabled | [optional] [default to false]
**FriendlyName** | **string** | Your account full name | 
**Guest** | Pointer to **bool** | If the account is a Plex Home guest user | [optional] [default to false]
**HasPassword** | **bool** | If the account has a password | [default to true]
**Home** | Pointer to **bool** | If the account is a Plex Home user | [optional] [default to false]
**HomeAdmin** | Pointer to **bool** | If the account is the Plex Home admin | [optional] [default to false]
**HomeSize** | Pointer to **int32** | The number of accounts in the Plex Home | [optional] 
**Id** | **int32** | The Plex account ID | 
**JoinedAt** | **int64** | Unix epoch datetime in seconds | 
**Locale** | Pointer to **NullableString** | The account locale | [optional] 
**MailingListActive** | Pointer to **bool** | If you are subscribed to the Plex newsletter | [optional] [default to false]
**MailingListStatus** | Pointer to [**UserPlexAccountMailingListStatus**](UserPlexAccountMailingListStatus.md) |  | [optional] 
**MaxHomeSize** | Pointer to **int32** | The maximum number of accounts allowed in the Plex Home | [optional] 
**Pin** | Pointer to **string** | [Might be removed] The hashed Plex Home PIN | [optional] 
**Profile** | Pointer to [**UserProfile**](UserProfile.md) |  | [optional] 
**Protected** | Pointer to **bool** | If the account has a Plex Home PIN enabled | [optional] [default to false]
**RememberExpiresAt** | Pointer to **int64** | Unix epoch datetime in seconds | [optional] 
**Restricted** | Pointer to **bool** | If the account is a Plex Home managed user | [optional] [default to false]
**Roles** | Pointer to **[]string** | [Might be removed] List of account roles. Plexpass membership listed here | [optional] 
**ScrobbleTypes** | Pointer to **string** | Unknown | [optional] 
**Services** | Pointer to [**[]AccountService**](AccountService.md) |  | [optional] 
**Subscription** | Pointer to [**UserPlexAccountSubscription**](UserPlexAccountSubscription.md) |  | [optional] 
**SubscriptionDescription** | Pointer to **NullableString** | Description of the Plex Pass subscription | [optional] 
**Subscriptions** | Pointer to [**[]UserPlexAccountSubscriptionListItem**](UserPlexAccountSubscriptionListItem.md) |  | [optional] 
**Thumb** | Pointer to **string** | URL of the account thumbnail | [optional] 
**TwoFactorEnabled** | **bool** | If two-factor authentication is enabled | [default to false]
**Username** | **string** | The account username | 
**Uuid** | **string** | The account UUID | 

## Methods

### NewUserPlexAccount

`func NewUserPlexAccount(title string, authToken string, email string, friendlyName string, hasPassword bool, id int32, joinedAt int64, twoFactorEnabled bool, username string, uuid string, ) *UserPlexAccount`

NewUserPlexAccount instantiates a new UserPlexAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserPlexAccountWithDefaults

`func NewUserPlexAccountWithDefaults() *UserPlexAccount`

NewUserPlexAccountWithDefaults instantiates a new UserPlexAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *UserPlexAccount) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *UserPlexAccount) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *UserPlexAccount) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetAdsConsent

`func (o *UserPlexAccount) GetAdsConsent() bool`

GetAdsConsent returns the AdsConsent field if non-nil, zero value otherwise.

### GetAdsConsentOk

`func (o *UserPlexAccount) GetAdsConsentOk() (*bool, bool)`

GetAdsConsentOk returns a tuple with the AdsConsent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdsConsent

`func (o *UserPlexAccount) SetAdsConsent(v bool)`

SetAdsConsent sets AdsConsent field to given value.

### HasAdsConsent

`func (o *UserPlexAccount) HasAdsConsent() bool`

HasAdsConsent returns a boolean if a field has been set.

### SetAdsConsentNil

`func (o *UserPlexAccount) SetAdsConsentNil(b bool)`

 SetAdsConsentNil sets the value for AdsConsent to be an explicit nil

### UnsetAdsConsent
`func (o *UserPlexAccount) UnsetAdsConsent()`

UnsetAdsConsent ensures that no value is present for AdsConsent, not even an explicit nil
### GetAdsConsentReminderAt

`func (o *UserPlexAccount) GetAdsConsentReminderAt() int64`

GetAdsConsentReminderAt returns the AdsConsentReminderAt field if non-nil, zero value otherwise.

### GetAdsConsentReminderAtOk

`func (o *UserPlexAccount) GetAdsConsentReminderAtOk() (*int64, bool)`

GetAdsConsentReminderAtOk returns a tuple with the AdsConsentReminderAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdsConsentReminderAt

`func (o *UserPlexAccount) SetAdsConsentReminderAt(v int64)`

SetAdsConsentReminderAt sets AdsConsentReminderAt field to given value.

### HasAdsConsentReminderAt

`func (o *UserPlexAccount) HasAdsConsentReminderAt() bool`

HasAdsConsentReminderAt returns a boolean if a field has been set.

### SetAdsConsentReminderAtNil

`func (o *UserPlexAccount) SetAdsConsentReminderAtNil(b bool)`

 SetAdsConsentReminderAtNil sets the value for AdsConsentReminderAt to be an explicit nil

### UnsetAdsConsentReminderAt
`func (o *UserPlexAccount) UnsetAdsConsentReminderAt()`

UnsetAdsConsentReminderAt ensures that no value is present for AdsConsentReminderAt, not even an explicit nil
### GetAdsConsentSetAt

`func (o *UserPlexAccount) GetAdsConsentSetAt() int64`

GetAdsConsentSetAt returns the AdsConsentSetAt field if non-nil, zero value otherwise.

### GetAdsConsentSetAtOk

`func (o *UserPlexAccount) GetAdsConsentSetAtOk() (*int64, bool)`

GetAdsConsentSetAtOk returns a tuple with the AdsConsentSetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdsConsentSetAt

`func (o *UserPlexAccount) SetAdsConsentSetAt(v int64)`

SetAdsConsentSetAt sets AdsConsentSetAt field to given value.

### HasAdsConsentSetAt

`func (o *UserPlexAccount) HasAdsConsentSetAt() bool`

HasAdsConsentSetAt returns a boolean if a field has been set.

### SetAdsConsentSetAtNil

`func (o *UserPlexAccount) SetAdsConsentSetAtNil(b bool)`

 SetAdsConsentSetAtNil sets the value for AdsConsentSetAt to be an explicit nil

### UnsetAdsConsentSetAt
`func (o *UserPlexAccount) UnsetAdsConsentSetAt()`

UnsetAdsConsentSetAt ensures that no value is present for AdsConsentSetAt, not even an explicit nil
### GetAnonymous

`func (o *UserPlexAccount) GetAnonymous() bool`

GetAnonymous returns the Anonymous field if non-nil, zero value otherwise.

### GetAnonymousOk

`func (o *UserPlexAccount) GetAnonymousOk() (*bool, bool)`

GetAnonymousOk returns a tuple with the Anonymous field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonymous

`func (o *UserPlexAccount) SetAnonymous(v bool)`

SetAnonymous sets Anonymous field to given value.

### HasAnonymous

`func (o *UserPlexAccount) HasAnonymous() bool`

HasAnonymous returns a boolean if a field has been set.

### SetAnonymousNil

`func (o *UserPlexAccount) SetAnonymousNil(b bool)`

 SetAnonymousNil sets the value for Anonymous to be an explicit nil

### UnsetAnonymous
`func (o *UserPlexAccount) UnsetAnonymous()`

UnsetAnonymous ensures that no value is present for Anonymous, not even an explicit nil
### GetAttributionPartner

`func (o *UserPlexAccount) GetAttributionPartner() string`

GetAttributionPartner returns the AttributionPartner field if non-nil, zero value otherwise.

### GetAttributionPartnerOk

`func (o *UserPlexAccount) GetAttributionPartnerOk() (*string, bool)`

GetAttributionPartnerOk returns a tuple with the AttributionPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionPartner

`func (o *UserPlexAccount) SetAttributionPartner(v string)`

SetAttributionPartner sets AttributionPartner field to given value.

### HasAttributionPartner

`func (o *UserPlexAccount) HasAttributionPartner() bool`

HasAttributionPartner returns a boolean if a field has been set.

### SetAttributionPartnerNil

`func (o *UserPlexAccount) SetAttributionPartnerNil(b bool)`

 SetAttributionPartnerNil sets the value for AttributionPartner to be an explicit nil

### UnsetAttributionPartner
`func (o *UserPlexAccount) UnsetAttributionPartner()`

UnsetAttributionPartner ensures that no value is present for AttributionPartner, not even an explicit nil
### GetAuthToken

`func (o *UserPlexAccount) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *UserPlexAccount) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *UserPlexAccount) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.


### GetBackupCodesCreated

`func (o *UserPlexAccount) GetBackupCodesCreated() bool`

GetBackupCodesCreated returns the BackupCodesCreated field if non-nil, zero value otherwise.

### GetBackupCodesCreatedOk

`func (o *UserPlexAccount) GetBackupCodesCreatedOk() (*bool, bool)`

GetBackupCodesCreatedOk returns a tuple with the BackupCodesCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupCodesCreated

`func (o *UserPlexAccount) SetBackupCodesCreated(v bool)`

SetBackupCodesCreated sets BackupCodesCreated field to given value.

### HasBackupCodesCreated

`func (o *UserPlexAccount) HasBackupCodesCreated() bool`

HasBackupCodesCreated returns a boolean if a field has been set.

### GetConfirmed

`func (o *UserPlexAccount) GetConfirmed() bool`

GetConfirmed returns the Confirmed field if non-nil, zero value otherwise.

### GetConfirmedOk

`func (o *UserPlexAccount) GetConfirmedOk() (*bool, bool)`

GetConfirmedOk returns a tuple with the Confirmed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmed

`func (o *UserPlexAccount) SetConfirmed(v bool)`

SetConfirmed sets Confirmed field to given value.

### HasConfirmed

`func (o *UserPlexAccount) HasConfirmed() bool`

HasConfirmed returns a boolean if a field has been set.

### GetCountry

`func (o *UserPlexAccount) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *UserPlexAccount) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *UserPlexAccount) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *UserPlexAccount) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetEmail

`func (o *UserPlexAccount) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *UserPlexAccount) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *UserPlexAccount) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetEmailOnlyAuth

`func (o *UserPlexAccount) GetEmailOnlyAuth() bool`

GetEmailOnlyAuth returns the EmailOnlyAuth field if non-nil, zero value otherwise.

### GetEmailOnlyAuthOk

`func (o *UserPlexAccount) GetEmailOnlyAuthOk() (*bool, bool)`

GetEmailOnlyAuthOk returns a tuple with the EmailOnlyAuth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailOnlyAuth

`func (o *UserPlexAccount) SetEmailOnlyAuth(v bool)`

SetEmailOnlyAuth sets EmailOnlyAuth field to given value.

### HasEmailOnlyAuth

`func (o *UserPlexAccount) HasEmailOnlyAuth() bool`

HasEmailOnlyAuth returns a boolean if a field has been set.

### GetEntitlements

`func (o *UserPlexAccount) GetEntitlements() []string`

GetEntitlements returns the Entitlements field if non-nil, zero value otherwise.

### GetEntitlementsOk

`func (o *UserPlexAccount) GetEntitlementsOk() (*[]string, bool)`

GetEntitlementsOk returns a tuple with the Entitlements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlements

`func (o *UserPlexAccount) SetEntitlements(v []string)`

SetEntitlements sets Entitlements field to given value.

### HasEntitlements

`func (o *UserPlexAccount) HasEntitlements() bool`

HasEntitlements returns a boolean if a field has been set.

### GetExperimentalFeatures

`func (o *UserPlexAccount) GetExperimentalFeatures() bool`

GetExperimentalFeatures returns the ExperimentalFeatures field if non-nil, zero value otherwise.

### GetExperimentalFeaturesOk

`func (o *UserPlexAccount) GetExperimentalFeaturesOk() (*bool, bool)`

GetExperimentalFeaturesOk returns a tuple with the ExperimentalFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExperimentalFeatures

`func (o *UserPlexAccount) SetExperimentalFeatures(v bool)`

SetExperimentalFeatures sets ExperimentalFeatures field to given value.

### HasExperimentalFeatures

`func (o *UserPlexAccount) HasExperimentalFeatures() bool`

HasExperimentalFeatures returns a boolean if a field has been set.

### GetFriendlyName

`func (o *UserPlexAccount) GetFriendlyName() string`

GetFriendlyName returns the FriendlyName field if non-nil, zero value otherwise.

### GetFriendlyNameOk

`func (o *UserPlexAccount) GetFriendlyNameOk() (*string, bool)`

GetFriendlyNameOk returns a tuple with the FriendlyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFriendlyName

`func (o *UserPlexAccount) SetFriendlyName(v string)`

SetFriendlyName sets FriendlyName field to given value.


### GetGuest

`func (o *UserPlexAccount) GetGuest() bool`

GetGuest returns the Guest field if non-nil, zero value otherwise.

### GetGuestOk

`func (o *UserPlexAccount) GetGuestOk() (*bool, bool)`

GetGuestOk returns a tuple with the Guest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuest

`func (o *UserPlexAccount) SetGuest(v bool)`

SetGuest sets Guest field to given value.

### HasGuest

`func (o *UserPlexAccount) HasGuest() bool`

HasGuest returns a boolean if a field has been set.

### GetHasPassword

`func (o *UserPlexAccount) GetHasPassword() bool`

GetHasPassword returns the HasPassword field if non-nil, zero value otherwise.

### GetHasPasswordOk

`func (o *UserPlexAccount) GetHasPasswordOk() (*bool, bool)`

GetHasPasswordOk returns a tuple with the HasPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPassword

`func (o *UserPlexAccount) SetHasPassword(v bool)`

SetHasPassword sets HasPassword field to given value.


### GetHome

`func (o *UserPlexAccount) GetHome() bool`

GetHome returns the Home field if non-nil, zero value otherwise.

### GetHomeOk

`func (o *UserPlexAccount) GetHomeOk() (*bool, bool)`

GetHomeOk returns a tuple with the Home field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHome

`func (o *UserPlexAccount) SetHome(v bool)`

SetHome sets Home field to given value.

### HasHome

`func (o *UserPlexAccount) HasHome() bool`

HasHome returns a boolean if a field has been set.

### GetHomeAdmin

`func (o *UserPlexAccount) GetHomeAdmin() bool`

GetHomeAdmin returns the HomeAdmin field if non-nil, zero value otherwise.

### GetHomeAdminOk

`func (o *UserPlexAccount) GetHomeAdminOk() (*bool, bool)`

GetHomeAdminOk returns a tuple with the HomeAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHomeAdmin

`func (o *UserPlexAccount) SetHomeAdmin(v bool)`

SetHomeAdmin sets HomeAdmin field to given value.

### HasHomeAdmin

`func (o *UserPlexAccount) HasHomeAdmin() bool`

HasHomeAdmin returns a boolean if a field has been set.

### GetHomeSize

`func (o *UserPlexAccount) GetHomeSize() int32`

GetHomeSize returns the HomeSize field if non-nil, zero value otherwise.

### GetHomeSizeOk

`func (o *UserPlexAccount) GetHomeSizeOk() (*int32, bool)`

GetHomeSizeOk returns a tuple with the HomeSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHomeSize

`func (o *UserPlexAccount) SetHomeSize(v int32)`

SetHomeSize sets HomeSize field to given value.

### HasHomeSize

`func (o *UserPlexAccount) HasHomeSize() bool`

HasHomeSize returns a boolean if a field has been set.

### GetId

`func (o *UserPlexAccount) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UserPlexAccount) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UserPlexAccount) SetId(v int32)`

SetId sets Id field to given value.


### GetJoinedAt

`func (o *UserPlexAccount) GetJoinedAt() int64`

GetJoinedAt returns the JoinedAt field if non-nil, zero value otherwise.

### GetJoinedAtOk

`func (o *UserPlexAccount) GetJoinedAtOk() (*int64, bool)`

GetJoinedAtOk returns a tuple with the JoinedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJoinedAt

`func (o *UserPlexAccount) SetJoinedAt(v int64)`

SetJoinedAt sets JoinedAt field to given value.


### GetLocale

`func (o *UserPlexAccount) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *UserPlexAccount) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *UserPlexAccount) SetLocale(v string)`

SetLocale sets Locale field to given value.

### HasLocale

`func (o *UserPlexAccount) HasLocale() bool`

HasLocale returns a boolean if a field has been set.

### SetLocaleNil

`func (o *UserPlexAccount) SetLocaleNil(b bool)`

 SetLocaleNil sets the value for Locale to be an explicit nil

### UnsetLocale
`func (o *UserPlexAccount) UnsetLocale()`

UnsetLocale ensures that no value is present for Locale, not even an explicit nil
### GetMailingListActive

`func (o *UserPlexAccount) GetMailingListActive() bool`

GetMailingListActive returns the MailingListActive field if non-nil, zero value otherwise.

### GetMailingListActiveOk

`func (o *UserPlexAccount) GetMailingListActiveOk() (*bool, bool)`

GetMailingListActiveOk returns a tuple with the MailingListActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailingListActive

`func (o *UserPlexAccount) SetMailingListActive(v bool)`

SetMailingListActive sets MailingListActive field to given value.

### HasMailingListActive

`func (o *UserPlexAccount) HasMailingListActive() bool`

HasMailingListActive returns a boolean if a field has been set.

### GetMailingListStatus

`func (o *UserPlexAccount) GetMailingListStatus() UserPlexAccountMailingListStatus`

GetMailingListStatus returns the MailingListStatus field if non-nil, zero value otherwise.

### GetMailingListStatusOk

`func (o *UserPlexAccount) GetMailingListStatusOk() (*UserPlexAccountMailingListStatus, bool)`

GetMailingListStatusOk returns a tuple with the MailingListStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailingListStatus

`func (o *UserPlexAccount) SetMailingListStatus(v UserPlexAccountMailingListStatus)`

SetMailingListStatus sets MailingListStatus field to given value.

### HasMailingListStatus

`func (o *UserPlexAccount) HasMailingListStatus() bool`

HasMailingListStatus returns a boolean if a field has been set.

### GetMaxHomeSize

`func (o *UserPlexAccount) GetMaxHomeSize() int32`

GetMaxHomeSize returns the MaxHomeSize field if non-nil, zero value otherwise.

### GetMaxHomeSizeOk

`func (o *UserPlexAccount) GetMaxHomeSizeOk() (*int32, bool)`

GetMaxHomeSizeOk returns a tuple with the MaxHomeSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxHomeSize

`func (o *UserPlexAccount) SetMaxHomeSize(v int32)`

SetMaxHomeSize sets MaxHomeSize field to given value.

### HasMaxHomeSize

`func (o *UserPlexAccount) HasMaxHomeSize() bool`

HasMaxHomeSize returns a boolean if a field has been set.

### GetPin

`func (o *UserPlexAccount) GetPin() string`

GetPin returns the Pin field if non-nil, zero value otherwise.

### GetPinOk

`func (o *UserPlexAccount) GetPinOk() (*string, bool)`

GetPinOk returns a tuple with the Pin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPin

`func (o *UserPlexAccount) SetPin(v string)`

SetPin sets Pin field to given value.

### HasPin

`func (o *UserPlexAccount) HasPin() bool`

HasPin returns a boolean if a field has been set.

### GetProfile

`func (o *UserPlexAccount) GetProfile() UserProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *UserPlexAccount) GetProfileOk() (*UserProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *UserPlexAccount) SetProfile(v UserProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *UserPlexAccount) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetProtected

`func (o *UserPlexAccount) GetProtected() bool`

GetProtected returns the Protected field if non-nil, zero value otherwise.

### GetProtectedOk

`func (o *UserPlexAccount) GetProtectedOk() (*bool, bool)`

GetProtectedOk returns a tuple with the Protected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtected

`func (o *UserPlexAccount) SetProtected(v bool)`

SetProtected sets Protected field to given value.

### HasProtected

`func (o *UserPlexAccount) HasProtected() bool`

HasProtected returns a boolean if a field has been set.

### GetRememberExpiresAt

`func (o *UserPlexAccount) GetRememberExpiresAt() int64`

GetRememberExpiresAt returns the RememberExpiresAt field if non-nil, zero value otherwise.

### GetRememberExpiresAtOk

`func (o *UserPlexAccount) GetRememberExpiresAtOk() (*int64, bool)`

GetRememberExpiresAtOk returns a tuple with the RememberExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRememberExpiresAt

`func (o *UserPlexAccount) SetRememberExpiresAt(v int64)`

SetRememberExpiresAt sets RememberExpiresAt field to given value.

### HasRememberExpiresAt

`func (o *UserPlexAccount) HasRememberExpiresAt() bool`

HasRememberExpiresAt returns a boolean if a field has been set.

### GetRestricted

`func (o *UserPlexAccount) GetRestricted() bool`

GetRestricted returns the Restricted field if non-nil, zero value otherwise.

### GetRestrictedOk

`func (o *UserPlexAccount) GetRestrictedOk() (*bool, bool)`

GetRestrictedOk returns a tuple with the Restricted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestricted

`func (o *UserPlexAccount) SetRestricted(v bool)`

SetRestricted sets Restricted field to given value.

### HasRestricted

`func (o *UserPlexAccount) HasRestricted() bool`

HasRestricted returns a boolean if a field has been set.

### GetRoles

`func (o *UserPlexAccount) GetRoles() []string`

GetRoles returns the Roles field if non-nil, zero value otherwise.

### GetRolesOk

`func (o *UserPlexAccount) GetRolesOk() (*[]string, bool)`

GetRolesOk returns a tuple with the Roles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoles

`func (o *UserPlexAccount) SetRoles(v []string)`

SetRoles sets Roles field to given value.

### HasRoles

`func (o *UserPlexAccount) HasRoles() bool`

HasRoles returns a boolean if a field has been set.

### GetScrobbleTypes

`func (o *UserPlexAccount) GetScrobbleTypes() string`

GetScrobbleTypes returns the ScrobbleTypes field if non-nil, zero value otherwise.

### GetScrobbleTypesOk

`func (o *UserPlexAccount) GetScrobbleTypesOk() (*string, bool)`

GetScrobbleTypesOk returns a tuple with the ScrobbleTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrobbleTypes

`func (o *UserPlexAccount) SetScrobbleTypes(v string)`

SetScrobbleTypes sets ScrobbleTypes field to given value.

### HasScrobbleTypes

`func (o *UserPlexAccount) HasScrobbleTypes() bool`

HasScrobbleTypes returns a boolean if a field has been set.

### GetServices

`func (o *UserPlexAccount) GetServices() []AccountService`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *UserPlexAccount) GetServicesOk() (*[]AccountService, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *UserPlexAccount) SetServices(v []AccountService)`

SetServices sets Services field to given value.

### HasServices

`func (o *UserPlexAccount) HasServices() bool`

HasServices returns a boolean if a field has been set.

### GetSubscription

`func (o *UserPlexAccount) GetSubscription() UserPlexAccountSubscription`

GetSubscription returns the Subscription field if non-nil, zero value otherwise.

### GetSubscriptionOk

`func (o *UserPlexAccount) GetSubscriptionOk() (*UserPlexAccountSubscription, bool)`

GetSubscriptionOk returns a tuple with the Subscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscription

`func (o *UserPlexAccount) SetSubscription(v UserPlexAccountSubscription)`

SetSubscription sets Subscription field to given value.

### HasSubscription

`func (o *UserPlexAccount) HasSubscription() bool`

HasSubscription returns a boolean if a field has been set.

### GetSubscriptionDescription

`func (o *UserPlexAccount) GetSubscriptionDescription() string`

GetSubscriptionDescription returns the SubscriptionDescription field if non-nil, zero value otherwise.

### GetSubscriptionDescriptionOk

`func (o *UserPlexAccount) GetSubscriptionDescriptionOk() (*string, bool)`

GetSubscriptionDescriptionOk returns a tuple with the SubscriptionDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionDescription

`func (o *UserPlexAccount) SetSubscriptionDescription(v string)`

SetSubscriptionDescription sets SubscriptionDescription field to given value.

### HasSubscriptionDescription

`func (o *UserPlexAccount) HasSubscriptionDescription() bool`

HasSubscriptionDescription returns a boolean if a field has been set.

### SetSubscriptionDescriptionNil

`func (o *UserPlexAccount) SetSubscriptionDescriptionNil(b bool)`

 SetSubscriptionDescriptionNil sets the value for SubscriptionDescription to be an explicit nil

### UnsetSubscriptionDescription
`func (o *UserPlexAccount) UnsetSubscriptionDescription()`

UnsetSubscriptionDescription ensures that no value is present for SubscriptionDescription, not even an explicit nil
### GetSubscriptions

`func (o *UserPlexAccount) GetSubscriptions() []UserPlexAccountSubscriptionListItem`

GetSubscriptions returns the Subscriptions field if non-nil, zero value otherwise.

### GetSubscriptionsOk

`func (o *UserPlexAccount) GetSubscriptionsOk() (*[]UserPlexAccountSubscriptionListItem, bool)`

GetSubscriptionsOk returns a tuple with the Subscriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptions

`func (o *UserPlexAccount) SetSubscriptions(v []UserPlexAccountSubscriptionListItem)`

SetSubscriptions sets Subscriptions field to given value.

### HasSubscriptions

`func (o *UserPlexAccount) HasSubscriptions() bool`

HasSubscriptions returns a boolean if a field has been set.

### GetThumb

`func (o *UserPlexAccount) GetThumb() string`

GetThumb returns the Thumb field if non-nil, zero value otherwise.

### GetThumbOk

`func (o *UserPlexAccount) GetThumbOk() (*string, bool)`

GetThumbOk returns a tuple with the Thumb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumb

`func (o *UserPlexAccount) SetThumb(v string)`

SetThumb sets Thumb field to given value.

### HasThumb

`func (o *UserPlexAccount) HasThumb() bool`

HasThumb returns a boolean if a field has been set.

### GetTwoFactorEnabled

`func (o *UserPlexAccount) GetTwoFactorEnabled() bool`

GetTwoFactorEnabled returns the TwoFactorEnabled field if non-nil, zero value otherwise.

### GetTwoFactorEnabledOk

`func (o *UserPlexAccount) GetTwoFactorEnabledOk() (*bool, bool)`

GetTwoFactorEnabledOk returns a tuple with the TwoFactorEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwoFactorEnabled

`func (o *UserPlexAccount) SetTwoFactorEnabled(v bool)`

SetTwoFactorEnabled sets TwoFactorEnabled field to given value.


### GetUsername

`func (o *UserPlexAccount) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *UserPlexAccount) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *UserPlexAccount) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetUuid

`func (o *UserPlexAccount) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *UserPlexAccount) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *UserPlexAccount) SetUuid(v string)`

SetUuid sets Uuid field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


