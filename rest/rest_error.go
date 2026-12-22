package rest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// JSONErrorCode is the error code returned by the Discord API in the JSON body of an error response.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#json-json-error-codes
type JSONErrorCode int

const (
	// JSONErrorCodeGeneral means: General error (such as a malformed request body, amongst other things).
	JSONErrorCodeGeneral JSONErrorCode = 0

	// Unknown resources

	// JSONErrorCodeUnknownAccount means: Unknown account.
	JSONErrorCodeUnknownAccount JSONErrorCode = 10001
	// JSONErrorCodeUnknownApplication means: Unknown application.
	JSONErrorCodeUnknownApplication JSONErrorCode = 10002
	// JSONErrorCodeUnknownChannel means: Unknown channel.
	JSONErrorCodeUnknownChannel JSONErrorCode = 10003
	// JSONErrorCodeUnknownGuild means: Unknown guild.
	JSONErrorCodeUnknownGuild JSONErrorCode = 10004
	// JSONErrorCodeUnknownIntegration means: Unknown integration.
	JSONErrorCodeUnknownIntegration JSONErrorCode = 10005
	// JSONErrorCodeUnknownInvite means: Unknown invite.
	JSONErrorCodeUnknownInvite JSONErrorCode = 10006
	// JSONErrorCodeUnknownMember means: Unknown member.
	JSONErrorCodeUnknownMember JSONErrorCode = 10007
	// JSONErrorCodeUnknownMessage means: Unknown message.
	JSONErrorCodeUnknownMessage JSONErrorCode = 10008
	// JSONErrorCodeUnknownPermissionOverwrite means: Unknown permission overwrite.
	JSONErrorCodeUnknownPermissionOverwrite JSONErrorCode = 10009
	// JSONErrorCodeUnknownProvider means: Unknown provider.
	JSONErrorCodeUnknownProvider JSONErrorCode = 10010
	// JSONErrorCodeUnknownRole means: Unknown role.
	JSONErrorCodeUnknownRole JSONErrorCode = 10011
	// JSONErrorCodeUnknownToken means: Unknown token.
	JSONErrorCodeUnknownToken JSONErrorCode = 10012
	// JSONErrorCodeUnknownUser means: Unknown user.
	JSONErrorCodeUnknownUser JSONErrorCode = 10013
	// JSONErrorCodeUnknownEmoji means: Unknown emoji.
	JSONErrorCodeUnknownEmoji JSONErrorCode = 10014
	// JSONErrorCodeUnknownWebhook means: Unknown webhook.
	JSONErrorCodeUnknownWebhook JSONErrorCode = 10015
	// JSONErrorCodeUnknownWebhookService means: Unknown webhook service.
	JSONErrorCodeUnknownWebhookService JSONErrorCode = 10016
	// JSONErrorCodeUnknownSession means: Unknown session.
	JSONErrorCodeUnknownSession JSONErrorCode = 10020
	// JSONErrorCodeUnknownAsset means: Unknown Asset.
	JSONErrorCodeUnknownAsset JSONErrorCode = 10021
	// JSONErrorCodeUnknownBan means: Unknown ban.
	JSONErrorCodeUnknownBan JSONErrorCode = 10026
	// JSONErrorCodeUnknownSKU means: Unknown SKU.
	JSONErrorCodeUnknownSKU JSONErrorCode = 10027
	// JSONErrorCodeUnknownStoreListing means: Unknown Store Listing.
	JSONErrorCodeUnknownStoreListing JSONErrorCode = 10028
	// JSONErrorCodeUnknownEntitlement means: Unknown entitlement.
	JSONErrorCodeUnknownEntitlement JSONErrorCode = 10029
	// JSONErrorCodeUnknownBuild means: Unknown build.
	JSONErrorCodeUnknownBuild JSONErrorCode = 10030
	// JSONErrorCodeUnknownLobby means: Unknown lobby.
	JSONErrorCodeUnknownLobby JSONErrorCode = 10031
	// JSONErrorCodeUnknownBranch means: Unknown branch.
	JSONErrorCodeUnknownBranch JSONErrorCode = 10032
	// JSONErrorCodeUnknownStoreDirectoryLayout means: Unknown store directory layout.
	JSONErrorCodeUnknownStoreDirectoryLayout JSONErrorCode = 10033
	// JSONErrorCodeUnknownRedistributable means: Unknown redistributable.
	JSONErrorCodeUnknownRedistributable JSONErrorCode = 10036
	// JSONErrorCodeUnknownGiftCode means: Unknown gift code.
	JSONErrorCodeUnknownGiftCode JSONErrorCode = 10038
	// JSONErrorCodeUnknownStream means: Unknown stream.
	JSONErrorCodeUnknownStream JSONErrorCode = 10049
	// JSONErrorCodeUnknownPremiumServerSubscribeCooldown means: Unknown premium server subscribe cooldown.
	JSONErrorCodeUnknownPremiumServerSubscribeCooldown JSONErrorCode = 10050
	// JSONErrorCodeUnknownGuildTemplate means: Unknown guild template.
	JSONErrorCodeUnknownGuildTemplate JSONErrorCode = 10057
	// JSONErrorCodeUnknownDiscoverableServerCategory means: Unknown discoverable server category.
	JSONErrorCodeUnknownDiscoverableServerCategory JSONErrorCode = 10059
	// JSONErrorCodeUnknownSticker means: Unknown sticker.
	JSONErrorCodeUnknownSticker JSONErrorCode = 10060
	// JSONErrorCodeUnknownStickerPack means: Unknown sticker pack.
	JSONErrorCodeUnknownStickerPack JSONErrorCode = 10061
	// JSONErrorCodeUnknownInteraction means: Unknown interaction.
	JSONErrorCodeUnknownInteraction JSONErrorCode = 10062
	// JSONErrorCodeUnknownApplicationCommand means: Unknown application command.
	JSONErrorCodeUnknownApplicationCommand JSONErrorCode = 10063
	// JSONErrorCodeUnknownVoiceState means: Unknown voice state.
	JSONErrorCodeUnknownVoiceState JSONErrorCode = 10065
	// JSONErrorCodeUnknownApplicationCommandPermissions means: Unknown application command permissions.
	JSONErrorCodeUnknownApplicationCommandPermissions JSONErrorCode = 10066
	// JSONErrorCodeUnknownStageInstance means: Unknown Stage Instance.
	JSONErrorCodeUnknownStageInstance JSONErrorCode = 10067
	// JSONErrorCodeUnknownGuildMemberVerificationForm means: Unknown Guild Member Verification Form.
	JSONErrorCodeUnknownGuildMemberVerificationForm JSONErrorCode = 10068
	// JSONErrorCodeUnknownGuildWelcomeScreen means: Unknown Guild Welcome Screen.
	JSONErrorCodeUnknownGuildWelcomeScreen JSONErrorCode = 10069
	// JSONErrorCodeUnknownGuildScheduledEvent means: Unknown Guild Scheduled Event.
	JSONErrorCodeUnknownGuildScheduledEvent JSONErrorCode = 10070
	// JSONErrorCodeUnknownGuildScheduledEventUser means: Unknown Guild Scheduled Event User.
	JSONErrorCodeUnknownGuildScheduledEventUser JSONErrorCode = 10071
	// JSONErrorCodeUnknownTag means: Unknown Tag.
	JSONErrorCodeUnknownTag JSONErrorCode = 10087
	// JSONErrorCodeUnknownSound means: Unknown sound.
	JSONErrorCodeUnknownSound JSONErrorCode = 10097
	// JSONErrorCodeUnknownInviteTargetUsersJob means: Unknown invite target users job (invite exists but has no target users).
	JSONErrorCodeUnknownInviteTargetUsersJob JSONErrorCode = 10124
	// JSONErrorCodeUnknownInviteTargetUsers means: Unknown invite target users (invite exists but has no target users).
	JSONErrorCodeUnknownInviteTargetUsers JSONErrorCode = 10129

	// Authorization/action errors

	// JSONErrorCodeBotsCannotUseThisEndpoint means: Bots cannot use this endpoint.
	JSONErrorCodeBotsCannotUseThisEndpoint JSONErrorCode = 20001
	// JSONErrorCodeOnlyBotsCanUseThisEndpoint means: Only bots can use this endpoint.
	JSONErrorCodeOnlyBotsCanUseThisEndpoint JSONErrorCode = 20002
	// JSONErrorCodeExplicitContentCannotBeSent means: Explicit content cannot be sent to the desired recipients.
	JSONErrorCodeExplicitContentCannotBeSent JSONErrorCode = 20009
	// JSONErrorCodeNotAuthorizedToPerformThisAction means: You are not authorized to perform this action on this application.
	JSONErrorCodeNotAuthorizedToPerformThisAction JSONErrorCode = 20012
	// JSONErrorCodeThisActionRequiresAPremiumSubscription means: This action requires a premium subscription.
	JSONErrorCodeThisActionRequiresAPremiumSubscription JSONErrorCode = 20015
	// JSONErrorCodeActionCannotBePerformedDueToSlowmode means: This action cannot be performed due to slowmode rate limit.
	JSONErrorCodeActionCannotBePerformedDueToSlowmode JSONErrorCode = 20016
	// JSONErrorCodeOnlyOwnerCanPerformThisAction means: Only the owner of this account can perform this action.
	JSONErrorCodeOnlyOwnerCanPerformThisAction JSONErrorCode = 20018
	// JSONErrorCodeMessageCannotBeEditedDueToAnnouncementLimit means: This message cannot be edited due to announcement rate limits.
	JSONErrorCodeMessageCannotBeEditedDueToAnnouncementLimit JSONErrorCode = 20022
	// JSONErrorCodeUnderMinimumAge means: Under minimum age.
	JSONErrorCodeUnderMinimumAge JSONErrorCode = 20024
	// JSONErrorCodeChannelWriteRateLimit means: The write action you are performing on the channel has hit the write rate limit.
	JSONErrorCodeChannelWriteRateLimit JSONErrorCode = 20028
	// JSONErrorCodeServerWriteRateLimit means: The write action you are performing on the server has hit the write rate limit.
	JSONErrorCodeServerWriteRateLimit JSONErrorCode = 20029
	// JSONErrorCodeStageTopicServerNameOrChannelNamesBlocked means: Your Stage topic, server name, server description, or channel names contain words that are not allowed.
	JSONErrorCodeStageTopicServerNameOrChannelNamesBlocked JSONErrorCode = 20031
	// JSONErrorCodeGuildPremiumSubscriptionLevelTooLow means: Guild premium subscription level too low.
	JSONErrorCodeGuildPremiumSubscriptionLevelTooLow JSONErrorCode = 20035

	// Maximum limits

	// JSONErrorCodeMaximumGuildsReached means: Maximum number of guilds reached (100).
	JSONErrorCodeMaximumGuildsReached JSONErrorCode = 30001
	// JSONErrorCodeMaximumFriendsReached means: Maximum number of friends reached (1000).
	JSONErrorCodeMaximumFriendsReached JSONErrorCode = 30002
	// JSONErrorCodeMaximumPinsReached means: Maximum number of pins reached for the channel (250).
	JSONErrorCodeMaximumPinsReached JSONErrorCode = 30003
	// JSONErrorCodeMaximumRecipientsReached means: Maximum number of recipients reached (10).
	JSONErrorCodeMaximumRecipientsReached JSONErrorCode = 30004
	// JSONErrorCodeMaximumGuildRolesReached means: Maximum number of guild roles reached (250).
	JSONErrorCodeMaximumGuildRolesReached JSONErrorCode = 30005
	// JSONErrorCodeMaximumWebhooksReached means: Maximum number of webhooks reached (15).
	JSONErrorCodeMaximumWebhooksReached JSONErrorCode = 30007
	// JSONErrorCodeMaximumEmojisReached means: Maximum number of emojis reached.
	JSONErrorCodeMaximumEmojisReached JSONErrorCode = 30008
	// JSONErrorCodeMaximumReactionsReached means: Maximum number of reactions reached (20).
	JSONErrorCodeMaximumReactionsReached JSONErrorCode = 30010
	// JSONErrorCodeMaximumGroupDMsReached means: Maximum number of group DMs reached (10).
	JSONErrorCodeMaximumGroupDMsReached JSONErrorCode = 30011
	// JSONErrorCodeMaximumGuildChannelsReached means: Maximum number of guild channels reached (500).
	JSONErrorCodeMaximumGuildChannelsReached JSONErrorCode = 30013
	// JSONErrorCodeMaximumAttachmentsInMessageReached means: Maximum number of attachments in a message reached (10).
	JSONErrorCodeMaximumAttachmentsInMessageReached JSONErrorCode = 30015
	// JSONErrorCodeMaximumInvitesReached means: Maximum number of invites reached (1000).
	JSONErrorCodeMaximumInvitesReached JSONErrorCode = 30016
	// JSONErrorCodeMaximumAnimatedEmojisReached means: Maximum number of animated emojis reached.
	JSONErrorCodeMaximumAnimatedEmojisReached JSONErrorCode = 30018
	// JSONErrorCodeMaximumServerMembersReached means: Maximum number of server members reached.
	JSONErrorCodeMaximumServerMembersReached JSONErrorCode = 30019
	// JSONErrorCodeMaximumServerCategoriesReached means: Maximum number of server categories has been reached (5).
	JSONErrorCodeMaximumServerCategoriesReached JSONErrorCode = 30030
	// JSONErrorCodeGuildAlreadyHasTemplate means: Guild already has a template.
	JSONErrorCodeGuildAlreadyHasTemplate JSONErrorCode = 30031
	// JSONErrorCodeMaximumApplicationCommandsReached means: Maximum number of application commands reached.
	JSONErrorCodeMaximumApplicationCommandsReached JSONErrorCode = 30032
	// JSONErrorCodeMaximumThreadParticipantsReached means: Maximum number of thread participants has been reached (1000).
	JSONErrorCodeMaximumThreadParticipantsReached JSONErrorCode = 30033
	// JSONErrorCodeMaximumDailyApplicationCommandCreatesReached means: Maximum number of daily application command creates has been reached (200).
	JSONErrorCodeMaximumDailyApplicationCommandCreatesReached JSONErrorCode = 30034
	// JSONErrorCodeMaximumBansForNonGuildMembersExceeded means: Maximum number of bans for non-guild members have been exceeded.
	JSONErrorCodeMaximumBansForNonGuildMembersExceeded JSONErrorCode = 30035
	// JSONErrorCodeMaximumBansFetchesReached means: Maximum number of bans fetches has been reached.
	JSONErrorCodeMaximumBansFetchesReached JSONErrorCode = 30037
	// JSONErrorCodeMaximumUncompletedGuildScheduledEventsReached means: Maximum number of uncompleted guild scheduled events reached (100).
	JSONErrorCodeMaximumUncompletedGuildScheduledEventsReached JSONErrorCode = 30038
	// JSONErrorCodeMaximumStickersReached means: Maximum number of stickers reached.
	JSONErrorCodeMaximumStickersReached JSONErrorCode = 30039
	// JSONErrorCodeMaximumPruneRequestsReached means: Maximum number of prune requests has been reached. Try again later.
	JSONErrorCodeMaximumPruneRequestsReached JSONErrorCode = 30040
	// JSONErrorCodeMaximumGuildWidgetSettingsUpdatesReached means: Maximum number of guild widget settings updates has been reached. Try again later.
	JSONErrorCodeMaximumGuildWidgetSettingsUpdatesReached JSONErrorCode = 30042
	// JSONErrorCodeMaximumSoundboardSoundsReached means: Maximum number of soundboard sounds reached.
	JSONErrorCodeMaximumSoundboardSoundsReached JSONErrorCode = 30045
	// JSONErrorCodeMaximumEditsToMessagesOlderThan1HourReached means: Maximum number of edits to messages older than 1 hour reached. Try again later.
	JSONErrorCodeMaximumEditsToMessagesOlderThan1HourReached JSONErrorCode = 30046
	// JSONErrorCodeMaximumPinnedThreadsInForumChannelReached means: Maximum number of pinned threads in a forum channel has been reached.
	JSONErrorCodeMaximumPinnedThreadsInForumChannelReached JSONErrorCode = 30047
	// JSONErrorCodeMaximumTagsInForumChannelReached means: Maximum number of tags in a forum channel has been reached.
	JSONErrorCodeMaximumTagsInForumChannelReached JSONErrorCode = 30048
	// JSONErrorCodeBitrateTooHighForChannelType means: Bitrate is too high for channel of this type.
	JSONErrorCodeBitrateTooHighForChannelType JSONErrorCode = 30052
	// JSONErrorCodeMaximumPremiumEmojisReached means: Maximum number of premium emojis reached (25).
	JSONErrorCodeMaximumPremiumEmojisReached JSONErrorCode = 30056
	// JSONErrorCodeMaximumWebhooksPerGuildReached means: Maximum number of webhooks per guild reached (1000).
	JSONErrorCodeMaximumWebhooksPerGuildReached JSONErrorCode = 30058
	// JSONErrorCodeMaximumChannelPermissionOverwritesReached means: Maximum number of channel permission overwrites reached (1000).
	JSONErrorCodeMaximumChannelPermissionOverwritesReached JSONErrorCode = 30060
	// JSONErrorCodeChannelsForGuildTooLarge means: The channels for this guild are too large.
	JSONErrorCodeChannelsForGuildTooLarge JSONErrorCode = 30061
	// JSONErrorCodeMaximumInviteTargetUsersReached means: Target users limit for this guild reached.
	JSONErrorCodeMaximumInviteTargetUsersReached JSONErrorCode = 30084

	// Temporary/rate limit errors

	// JSONErrorCodeUnauthorized means: Unauthorized. Provide a valid token and try again.
	JSONErrorCodeUnauthorized JSONErrorCode = 40001
	// JSONErrorCodeNeedToVerifyAccount means: You need to verify your account in order to perform this action.
	JSONErrorCodeNeedToVerifyAccount JSONErrorCode = 40002
	// JSONErrorCodeOpeningDirectMessagesTooFast means: You are opening direct messages too fast.
	JSONErrorCodeOpeningDirectMessagesTooFast JSONErrorCode = 40003
	// JSONErrorCodeSendMessagesTemporarilyDisabled means: Send messages has been temporarily disabled.
	JSONErrorCodeSendMessagesTemporarilyDisabled JSONErrorCode = 40004
	// JSONErrorCodeRequestEntityTooLarge means: Request entity too large. Try sending something smaller in size.
	JSONErrorCodeRequestEntityTooLarge JSONErrorCode = 40005
	// JSONErrorCodeFeatureTemporarilyDisabled means: This feature has been temporarily disabled server-side.
	JSONErrorCodeFeatureTemporarilyDisabled JSONErrorCode = 40006
	// JSONErrorCodeUserBannedFromGuild means: The user is banned from this guild.
	JSONErrorCodeUserBannedFromGuild JSONErrorCode = 40007
	// JSONErrorCodeOnlyOneChannelParentIDModifiedAtATime means: Only one channel can have a parent_id modified at a time.
	JSONErrorCodeOnlyOneChannelParentIDModifiedAtATime JSONErrorCode = 40009
	// JSONErrorCodeConnectionRevoked means: Connection has been revoked.
	JSONErrorCodeConnectionRevoked JSONErrorCode = 40012
	// JSONErrorCodeOnlyConsumableSKUsCanBeConsumed means: Only consumable SKUs can be consumed.
	JSONErrorCodeOnlyConsumableSKUsCanBeConsumed JSONErrorCode = 40018
	// JSONErrorCodeCanOnlyDeleteSandboxEntitlements means: You can only delete sandbox entitlements.
	JSONErrorCodeCanOnlyDeleteSandboxEntitlements JSONErrorCode = 40019
	// JSONErrorCodeTargetUserNotConnectedToVoice means: Target user is not connected to voice.
	JSONErrorCodeTargetUserNotConnectedToVoice JSONErrorCode = 40032
	// JSONErrorCodeMessageAlreadyCrossposted means: This message has already been crossposted.
	JSONErrorCodeMessageAlreadyCrossposted JSONErrorCode = 40033
	// JSONErrorCodeApplicationCommandWithNameAlreadyExists means: An application command with that name already exists.
	JSONErrorCodeApplicationCommandWithNameAlreadyExists JSONErrorCode = 40041
	// JSONErrorCodeApplicationInteractionFailedToSend means: Application interaction failed to send.
	JSONErrorCodeApplicationInteractionFailedToSend JSONErrorCode = 40043
	// JSONErrorCodeCannotSendMessageInForumChannel means: Cannot send a message in a forum channel.
	JSONErrorCodeCannotSendMessageInForumChannel JSONErrorCode = 40058
	// JSONErrorCodeInteractionAlreadyAcknowledged means: Interaction has already been acknowledged.
	JSONErrorCodeInteractionAlreadyAcknowledged JSONErrorCode = 40060
	// JSONErrorCodeTagNamesMustBeUnique means: Tag names must be unique.
	JSONErrorCodeTagNamesMustBeUnique JSONErrorCode = 40061
	// JSONErrorCodeServiceResourceRateLimited means: Service resource is being rate limited.
	JSONErrorCodeServiceResourceRateLimited JSONErrorCode = 40062
	// JSONErrorCodeNoTagsAvailableForNonModerators means: There are no tags available that can be set by non-moderators.
	JSONErrorCodeNoTagsAvailableForNonModerators JSONErrorCode = 40066
	// JSONErrorCodeTagRequiredToCreateForumPost means: A tag is required to create a forum post in this channel.
	JSONErrorCodeTagRequiredToCreateForumPost JSONErrorCode = 40067
	// JSONErrorCodeEntitlementAlreadyGrantedForResource means: An entitlement has already been granted for this resource.
	JSONErrorCodeEntitlementAlreadyGrantedForResource JSONErrorCode = 40074
	// JSONErrorCodeInteractionMaxFollowUpMessagesReached means: This interaction has hit the maximum number of follow up messages.
	JSONErrorCodeInteractionMaxFollowUpMessagesReached JSONErrorCode = 40094
	// JSONErrorCodeInviteTargetUsersAlreadyProcessing means: Target users are already being processed for this invite.
	JSONErrorCodeInviteTargetUsersAlreadyProcessing JSONErrorCode = 40114
	// JSONErrorCodeInviteTargetUsersFileNotProcessed means: Target users file has not been processed.
	JSONErrorCodeInviteTargetUsersFileNotProcessed JSONErrorCode = 40115

	// Cloudflare blocking

	// JSONErrorCodeCloudflareBlockingRequest means: Cloudflare is blocking your request. This can often be resolved by setting a proper User Agent.
	JSONErrorCodeCloudflareBlockingRequest JSONErrorCode = 40333

	// Invalid/missing errors

	// JSONErrorCodeMissingAccess means: Missing access.
	JSONErrorCodeMissingAccess JSONErrorCode = 50001
	// JSONErrorCodeInvalidAccountType means: Invalid account type.
	JSONErrorCodeInvalidAccountType JSONErrorCode = 50002
	// JSONErrorCodeCannotExecuteActionOnDMChannel means: Cannot execute action on a DM channel.
	JSONErrorCodeCannotExecuteActionOnDMChannel JSONErrorCode = 50003
	// JSONErrorCodeGuildWidgetDisabled means: Guild widget disabled.
	JSONErrorCodeGuildWidgetDisabled JSONErrorCode = 50004
	// JSONErrorCodeCannotEditMessageAuthoredByAnotherUser means: Cannot edit a message authored by another user.
	JSONErrorCodeCannotEditMessageAuthoredByAnotherUser JSONErrorCode = 50005
	// JSONErrorCodeCannotSendEmptyMessage means: Cannot send an empty message.
	JSONErrorCodeCannotSendEmptyMessage JSONErrorCode = 50006
	// JSONErrorCodeCannotSendMessagesToThisUser means: Cannot send messages to this user.
	JSONErrorCodeCannotSendMessagesToThisUser JSONErrorCode = 50007
	// JSONErrorCodeCannotSendMessagesInNonTextChannel means: Cannot send messages in a non-text channel.
	JSONErrorCodeCannotSendMessagesInNonTextChannel JSONErrorCode = 50008
	// JSONErrorCodeChannelVerificationLevelTooHigh means: Channel verification level is too high for you to gain access.
	JSONErrorCodeChannelVerificationLevelTooHigh JSONErrorCode = 50009
	// JSONErrorCodeOAuth2ApplicationDoesNotHaveBot means: OAuth2 application does not have a bot.
	JSONErrorCodeOAuth2ApplicationDoesNotHaveBot JSONErrorCode = 50010
	// JSONErrorCodeOAuth2ApplicationLimitReached means: OAuth2 application limit reached.
	JSONErrorCodeOAuth2ApplicationLimitReached JSONErrorCode = 50011
	// JSONErrorCodeInvalidOAuth2State means: Invalid OAuth2 state.
	JSONErrorCodeInvalidOAuth2State JSONErrorCode = 50012
	// JSONErrorCodeLackPermissionsToPerformAction means: You lack permissions to perform that action.
	JSONErrorCodeLackPermissionsToPerformAction JSONErrorCode = 50013
	// JSONErrorCodeInvalidAuthenticationToken means: Invalid authentication token provided.
	JSONErrorCodeInvalidAuthenticationToken JSONErrorCode = 50014
	// JSONErrorCodeNoteTooLong means: Note was too long.
	JSONErrorCodeNoteTooLong JSONErrorCode = 50015
	// JSONErrorCodeTooFewOrTooManyMessagesToDelete means: Provided too few or too many messages to delete. Must provide at least 2 and fewer than 100 messages to delete.
	JSONErrorCodeTooFewOrTooManyMessagesToDelete JSONErrorCode = 50016
	// JSONErrorCodeInvalidMFALevel means: Invalid MFA Level.
	JSONErrorCodeInvalidMFALevel JSONErrorCode = 50017
	// JSONErrorCodeMessageCanOnlyBePinnedToOriginalChannel means: A message can only be pinned to the channel it was sent in.
	JSONErrorCodeMessageCanOnlyBePinnedToOriginalChannel JSONErrorCode = 50019
	// JSONErrorCodeInviteCodeInvalidOrTaken means: Invite code was either invalid or taken.
	JSONErrorCodeInviteCodeInvalidOrTaken JSONErrorCode = 50020
	// JSONErrorCodeCannotExecuteActionOnSystemMessage means: Cannot execute action on a system message.
	JSONErrorCodeCannotExecuteActionOnSystemMessage JSONErrorCode = 50021
	// JSONErrorCodeCannotExecuteActionOnThisChannelType means: Cannot execute action on this channel type.
	JSONErrorCodeCannotExecuteActionOnThisChannelType JSONErrorCode = 50024
	// JSONErrorCodeInvalidOAuth2AccessToken means: Invalid OAuth2 access token provided.
	JSONErrorCodeInvalidOAuth2AccessToken JSONErrorCode = 50025
	// JSONErrorCodeMissingRequiredOAuth2Scope means: Missing required OAuth2 scope.
	JSONErrorCodeMissingRequiredOAuth2Scope JSONErrorCode = 50026
	// JSONErrorCodeInvalidWebhookToken means: Invalid webhook token provided.
	JSONErrorCodeInvalidWebhookToken JSONErrorCode = 50027
	// JSONErrorCodeInvalidRole means: Invalid role.
	JSONErrorCodeInvalidRole JSONErrorCode = 50028
	// JSONErrorCodeInvalidRecipients means: Invalid Recipients.
	JSONErrorCodeInvalidRecipients JSONErrorCode = 50033
	// JSONErrorCodeMessageTooOldToBulkDelete means: A message provided was too old to bulk delete.
	JSONErrorCodeMessageTooOldToBulkDelete JSONErrorCode = 50034
	// JSONErrorCodeInvalidFormBody means: Invalid form body (returned for both application/json and multipart/form-data bodies), or invalid Content-Type provided.
	JSONErrorCodeInvalidFormBody JSONErrorCode = 50035
	// JSONErrorCodeInviteAcceptedToGuildBotNotIn means: An invite was accepted to a guild the application's bot is not in.
	JSONErrorCodeInviteAcceptedToGuildBotNotIn JSONErrorCode = 50036
	// JSONErrorCodeInvalidActivityAction means: Invalid Activity Action.
	JSONErrorCodeInvalidActivityAction JSONErrorCode = 50039
	// JSONErrorCodeInvalidAPIVersion means: Invalid API version provided.
	JSONErrorCodeInvalidAPIVersion JSONErrorCode = 50041
	// JSONErrorCodeFileUploadedExceedsMaximumSize means: File uploaded exceeds the maximum size.
	JSONErrorCodeFileUploadedExceedsMaximumSize JSONErrorCode = 50045
	// JSONErrorCodeInvalidFileUploaded means: Invalid file uploaded.
	JSONErrorCodeInvalidFileUploaded JSONErrorCode = 50046
	// JSONErrorCodeCannotSelfRedeemGift means: Cannot self-redeem this gift.
	JSONErrorCodeCannotSelfRedeemGift JSONErrorCode = 50054
	// JSONErrorCodeInvalidGuild means: Invalid Guild.
	JSONErrorCodeInvalidGuild JSONErrorCode = 50055
	// JSONErrorCodeInvalidSKU means: Invalid SKU.
	JSONErrorCodeInvalidSKU JSONErrorCode = 50057
	// JSONErrorCodeInvalidRequestOrigin means: Invalid request origin.
	JSONErrorCodeInvalidRequestOrigin JSONErrorCode = 50067
	// JSONErrorCodeInvalidMessageType means: Invalid message type.
	JSONErrorCodeInvalidMessageType JSONErrorCode = 50068
	// JSONErrorCodePaymentSourceRequiredToRedeemGift means: Payment source required to redeem gift.
	JSONErrorCodePaymentSourceRequiredToRedeemGift JSONErrorCode = 50070
	// JSONErrorCodeCannotModifySystemWebhook means: Cannot modify a system webhook.
	JSONErrorCodeCannotModifySystemWebhook JSONErrorCode = 50073
	// JSONErrorCodeCannotDeleteChannelRequiredForCommunity means: Cannot delete a channel required for Community guilds.
	JSONErrorCodeCannotDeleteChannelRequiredForCommunity JSONErrorCode = 50074
	// JSONErrorCodeCannotEditStickersWithinMessage means: Cannot edit stickers within a message.
	JSONErrorCodeCannotEditStickersWithinMessage JSONErrorCode = 50080
	// JSONErrorCodeInvalidStickerSent means: Invalid sticker sent.
	JSONErrorCodeInvalidStickerSent JSONErrorCode = 50081
	// JSONErrorCodeOperationOnArchivedThread means: Tried to perform an operation on an archived thread, such as editing a message or adding a user to the thread.
	JSONErrorCodeOperationOnArchivedThread JSONErrorCode = 50083
	// JSONErrorCodeInvalidThreadNotificationSettings means: Invalid thread notification settings.
	JSONErrorCodeInvalidThreadNotificationSettings JSONErrorCode = 50084
	// JSONErrorCodeBeforeValueEarlierThanThreadCreation means: before value is earlier than the thread creation date.
	JSONErrorCodeBeforeValueEarlierThanThreadCreation JSONErrorCode = 50085
	// JSONErrorCodeCommunityServerChannelsMustBeText means: Community server channels must be text channels.
	JSONErrorCodeCommunityServerChannelsMustBeText JSONErrorCode = 50086
	// JSONErrorCodeEntityTypeDifferentFromEventEntity means: The entity type of the event is different from the entity you are trying to start the event for.
	JSONErrorCodeEntityTypeDifferentFromEventEntity JSONErrorCode = 50091
	// JSONErrorCodeServerNotAvailableInLocation means: This server is not available in your location.
	JSONErrorCodeServerNotAvailableInLocation JSONErrorCode = 50095
	// JSONErrorCodeServerNeedsMonetizationEnabled means: This server needs monetization enabled in order to perform this action.
	JSONErrorCodeServerNeedsMonetizationEnabled JSONErrorCode = 50097
	// JSONErrorCodeServerNeedsMoreBoosts means: This server needs more boosts to perform this action.
	JSONErrorCodeServerNeedsMoreBoosts JSONErrorCode = 50101
	// JSONErrorCodeRequestBodyContainsInvalidJSON means: The request body contains invalid JSON.
	JSONErrorCodeRequestBodyContainsInvalidJSON JSONErrorCode = 50109
	// JSONErrorCodeProvidedFileInvalid means: The provided file is invalid.
	JSONErrorCodeProvidedFileInvalid JSONErrorCode = 50110
	// JSONErrorCodeProvidedFileTypeInvalid means: The provided file type is invalid.
	JSONErrorCodeProvidedFileTypeInvalid JSONErrorCode = 50123
	// JSONErrorCodeProvidedFileDurationExceedsMaximum means: The provided file duration exceeds maximum of 5.2 seconds.
	JSONErrorCodeProvidedFileDurationExceedsMaximum JSONErrorCode = 50124
	// JSONErrorCodeOwnerCannotBePendingMember means: Owner cannot be pending member.
	JSONErrorCodeOwnerCannotBePendingMember JSONErrorCode = 50131
	// JSONErrorCodeOwnershipCannotBeTransferredToBot means: Ownership cannot be transferred to a bot user.
	JSONErrorCodeOwnershipCannotBeTransferredToBot JSONErrorCode = 50132
	// JSONErrorCodeFailedToResizeAssetBelowMaximumSize means: Failed to resize asset below the maximum size: 262144.
	JSONErrorCodeFailedToResizeAssetBelowMaximumSize JSONErrorCode = 50138
	// JSONErrorCodeCannotMixSubscriptionAndNonSubscriptionRoles means: Cannot mix subscription and non subscription roles for an emoji.
	JSONErrorCodeCannotMixSubscriptionAndNonSubscriptionRoles JSONErrorCode = 50144
	// JSONErrorCodeCannotConvertBetweenPremiumAndNormalEmoji means: Cannot convert between premium emoji and normal emoji.
	JSONErrorCodeCannotConvertBetweenPremiumAndNormalEmoji JSONErrorCode = 50145
	// JSONErrorCodeUploadedFileNotFound means: Uploaded file not found.
	JSONErrorCodeUploadedFileNotFound JSONErrorCode = 50146
	// JSONErrorCodeSpecifiedEmojiInvalid means: The specified emoji is invalid.
	JSONErrorCodeSpecifiedEmojiInvalid JSONErrorCode = 50151
	// JSONErrorCodeVoiceMessagesDoNotSupportAdditionalContent means: Voice messages do not support additional content.
	JSONErrorCodeVoiceMessagesDoNotSupportAdditionalContent JSONErrorCode = 50159
	// JSONErrorCodeVoiceMessagesMustHaveSingleAudioAttachment means: Voice messages must have a single audio attachment.
	JSONErrorCodeVoiceMessagesMustHaveSingleAudioAttachment JSONErrorCode = 50160
	// JSONErrorCodeVoiceMessagesMustHaveSupportingMetadata means: Voice messages must have supporting metadata.
	JSONErrorCodeVoiceMessagesMustHaveSupportingMetadata JSONErrorCode = 50161
	// JSONErrorCodeVoiceMessagesCannotBeEdited means: Voice messages cannot be edited.
	JSONErrorCodeVoiceMessagesCannotBeEdited JSONErrorCode = 50162
	// JSONErrorCodeCannotDeleteGuildSubscriptionIntegration means: Cannot delete guild subscription integration.
	JSONErrorCodeCannotDeleteGuildSubscriptionIntegration JSONErrorCode = 50163
	// JSONErrorCodeCannotSendVoiceEffectWhenUserIsServerMutedDeafenedOrSuppressed means: Cannot send voice effect when user is server muted, deafened, or suppressed.
	JSONErrorCodeCannotSendVoiceEffectWhenUserIsServerMutedDeafenedOrSuppressed JSONErrorCode = 50167
	// JSONErrorCodeCannotSendVoiceMessagesInChannel means: You cannot send voice messages in this channel.
	JSONErrorCodeCannotSendVoiceMessagesInChannel JSONErrorCode = 50173
	// JSONErrorCodeUserAccountMustFirstBeVerified means: The user account must first be verified.
	JSONErrorCodeUserAccountMustFirstBeVerified JSONErrorCode = 50178
	// JSONErrorCodeProvidedFileDoesNotHaveValidDuration means: The provided file does not have a valid duration.
	JSONErrorCodeProvidedFileDoesNotHaveValidDuration JSONErrorCode = 50192
	// JSONErrorCodeInviteIsExpired means: Invite is expired.
	JSONErrorCodeInviteIsExpired JSONErrorCode = 50270
	// JSONErrorCodeCannotSendMessagesToThisUserDueToHavingNoMutualGuilds means: Cannot send messages to this user due to having no mutual guilds.
	JSONErrorCodeCannotSendMessagesToThisUserDueToHavingNoMutualGuilds JSONErrorCode = 50278

	// Permission error

	// JSONErrorCodeNoPermissionToSendSticker means: You do not have permission to send this sticker.
	JSONErrorCodeNoPermissionToSendSticker JSONErrorCode = 50600

	// Two factor required

	// JSONErrorCodeTwoFactorRequired means: Two factor is required for this operation.
	JSONErrorCodeTwoFactorRequired JSONErrorCode = 60003

	// No users with DiscordTag

	// JSONErrorCodeNoUsersWithDiscordTagExist means: No users with DiscordTag exist.
	JSONErrorCodeNoUsersWithDiscordTagExist JSONErrorCode = 80004

	// Reaction errors

	// JSONErrorCodeReactionBlocked means: Reaction was blocked.
	JSONErrorCodeReactionBlocked JSONErrorCode = 90001
	// JSONErrorCodeUserCannotUseBurstReactions means: User cannot use burst reactions.
	JSONErrorCodeUserCannotUseBurstReactions JSONErrorCode = 90002

	// Index not yet available

	// JSONErrorCodeIndexNotYetAvailable means: Index not yet available. Try again later.
	JSONErrorCodeIndexNotYetAvailable JSONErrorCode = 110000

	// Application not available

	// JSONErrorCodeApplicationNotYetAvailable means: Application not yet available. Try again later.
	JSONErrorCodeApplicationNotYetAvailable JSONErrorCode = 110001

	// API overloaded

	// JSONErrorCodeAPIResourceOverloaded means: API resource is currently overloaded. Try again a little later.
	JSONErrorCodeAPIResourceOverloaded JSONErrorCode = 130000

	// Stage already open

	// JSONErrorCodeStageAlreadyOpen means: The Stage is already open.
	JSONErrorCodeStageAlreadyOpen JSONErrorCode = 150006

	// Thread errors

	// JSONErrorCodeCannotReplyWithoutReadMessageHistoryPermission means: Cannot reply without permission to read message history.
	JSONErrorCodeCannotReplyWithoutReadMessageHistoryPermission JSONErrorCode = 160002
	// JSONErrorCodeThreadAlreadyCreatedForMessage means: A thread has already been created for this message.
	JSONErrorCodeThreadAlreadyCreatedForMessage JSONErrorCode = 160004
	// JSONErrorCodeThreadLocked means: Thread is locked.
	JSONErrorCodeThreadLocked JSONErrorCode = 160005
	// JSONErrorCodeMaximumActiveThreadsReached means: Maximum number of active threads reached.
	JSONErrorCodeMaximumActiveThreadsReached JSONErrorCode = 160006
	// JSONErrorCodeMaximumActiveAnnouncementThreadsReached means: Maximum number of active announcement threads reached.
	JSONErrorCodeMaximumActiveAnnouncementThreadsReached JSONErrorCode = 160007

	// Message forwarding errors

	// JSONErrorCodeCannotReferenceAMessageWithoutPermissionToReadMessageHistory means: Cannot reference a message without permission to read message history.
	JSONErrorCodeCannotReferenceAMessageWithoutPermissionToReadMessageHistory JSONErrorCode = 160009
	// JSONErrorCodeNSFWChannelMessageReferenceNotAllowed means: NSFW channel message reference not allowed.
	JSONErrorCodeNSFWChannelMessageReferenceNotAllowed JSONErrorCode = 160010
	// JSONErrorCodeCannotForwardMessageWithUnreadableContent means: You cannot forward a message whose content you cannot read.
	JSONErrorCodeCannotForwardMessageWithUnreadableContent JSONErrorCode = 160014

	// Lottie/sticker errors

	// JSONErrorCodeInvalidJSONForUploadedLottieFile means: Invalid JSON for uploaded Lottie file.
	JSONErrorCodeInvalidJSONForUploadedLottieFile JSONErrorCode = 170001
	// JSONErrorCodeUploadedLottiesCannotContainRasterizedImages means: Uploaded Lotties cannot contain rasterized images such as PNG or JPEG.
	JSONErrorCodeUploadedLottiesCannotContainRasterizedImages JSONErrorCode = 170002
	// JSONErrorCodeStickerMaximumFramerateExceeded means: Sticker maximum framerate exceeded.
	JSONErrorCodeStickerMaximumFramerateExceeded JSONErrorCode = 170003
	// JSONErrorCodeStickerFrameCountExceedsMaximum means: Sticker frame count exceeds maximum of 1000 frames.
	JSONErrorCodeStickerFrameCountExceedsMaximum JSONErrorCode = 170004
	// JSONErrorCodeLottieAnimationMaximumDimensionsExceeded means: Lottie animation maximum dimensions exceeded.
	JSONErrorCodeLottieAnimationMaximumDimensionsExceeded JSONErrorCode = 170005
	// JSONErrorCodeStickerFrameRateTooSmallOrTooLarge means: Sticker frame rate is either too small or too large.
	JSONErrorCodeStickerFrameRateTooSmallOrTooLarge JSONErrorCode = 170006
	// JSONErrorCodeStickerAnimationDurationExceedsMaximum means: Sticker animation duration exceeds maximum of 5 seconds.
	JSONErrorCodeStickerAnimationDurationExceedsMaximum JSONErrorCode = 170007

	// Event errors

	// JSONErrorCodeCannotUpdateFinishedEvent means: Cannot update a finished event.
	JSONErrorCodeCannotUpdateFinishedEvent JSONErrorCode = 180000
	// JSONErrorCodeFailedToCreateStageForStageEvent means: Failed to create stage needed for stage event.
	JSONErrorCodeFailedToCreateStageForStageEvent JSONErrorCode = 180002

	// Auto moderation

	// JSONErrorCodeMessageBlockedByAutomaticModeration means: Message was blocked by automatic moderation.
	JSONErrorCodeMessageBlockedByAutomaticModeration JSONErrorCode = 200000
	// JSONErrorCodeTitleBlockedByAutomaticModeration means: Title was blocked by automatic moderation.
	JSONErrorCodeTitleBlockedByAutomaticModeration JSONErrorCode = 200001

	// Webhook errors

	// JSONErrorCodeWebhooksPostedToForumChannelsMustHaveThreadNameOrID means: Webhooks posted to forum channels must have a thread_name or thread_id.
	JSONErrorCodeWebhooksPostedToForumChannelsMustHaveThreadNameOrID JSONErrorCode = 220001
	// JSONErrorCodeWebhooksPostedToForumChannelsCannotHaveBothThreadNameAndID means: Webhooks posted to forum channels cannot have both a thread_name and thread_id.
	JSONErrorCodeWebhooksPostedToForumChannelsCannotHaveBothThreadNameAndID JSONErrorCode = 220002
	// JSONErrorCodeWebhooksCanOnlyCreateThreadsInForumChannels means: Webhooks can only create threads in forum channels.
	JSONErrorCodeWebhooksCanOnlyCreateThreadsInForumChannels JSONErrorCode = 220003
	// JSONErrorCodeWebhookServicesCannotBeUsedInForumChannels means: Webhook services cannot be used in forum channels.
	JSONErrorCodeWebhookServicesCannotBeUsedInForumChannels JSONErrorCode = 220004

	// Harmful links

	// JSONErrorCodeMessageBlockedByHarmfulLinksFilter means: Message blocked by harmful links filter.
	JSONErrorCodeMessageBlockedByHarmfulLinksFilter JSONErrorCode = 240000

	// Access errors

	// JSONErrorCodeAccessToJoiningNewServersLimited means: Access to joining new servers has been limited for the user.
	JSONErrorCodeAccessToJoiningNewServersLimited JSONErrorCode = 340015

	// Onboarding errors

	// JSONErrorCodeCannotEnableOnboardingRequirementsNotMet means: Cannot enable onboarding, requirements are not met.
	JSONErrorCodeCannotEnableOnboardingRequirementsNotMet JSONErrorCode = 350000
	// JSONErrorCodeCannotUpdateOnboardingWhileBelowRequirements means: Cannot update onboarding while below requirements.
	JSONErrorCodeCannotUpdateOnboardingWhileBelowRequirements JSONErrorCode = 350001

	// File upload limit

	// JSONErrorCodeAccessToFileUploadsLimitedForGuild means: Access to file uploads has been limited for this guild.
	JSONErrorCodeAccessToFileUploadsLimitedForGuild JSONErrorCode = 400001

	// Failed to ban users

	// JSONErrorCodeFailedToBanUsers means: Failed to ban users.
	JSONErrorCodeFailedToBanUsers JSONErrorCode = 500000

	// Poll errors

	// JSONErrorCodePollVotingBlocked means: Poll voting blocked.
	JSONErrorCodePollVotingBlocked JSONErrorCode = 520000
	// JSONErrorCodePollExpired means: Poll expired.
	JSONErrorCodePollExpired JSONErrorCode = 520001
	// JSONErrorCodeInvalidChannelTypeForPollCreation means: Invalid channel type for poll creation.
	JSONErrorCodeInvalidChannelTypeForPollCreation JSONErrorCode = 520002
	// JSONErrorCodeCannotEditPollMessage means: Cannot edit a poll message.
	JSONErrorCodeCannotEditPollMessage JSONErrorCode = 520003
	// JSONErrorCodeCannotUseEmojiIncludedWithPoll means: Cannot use an emoji included with the poll.
	JSONErrorCodeCannotUseEmojiIncludedWithPoll JSONErrorCode = 520004
	// JSONErrorCodeCannotExpireNonPollMessage means: Cannot expire a non-poll message.
	JSONErrorCodeCannotExpireNonPollMessage JSONErrorCode = 520006

	// Provisional account

	// JSONErrorCodeProvisionalAccountsPermissionNotGranted means: Your Discord application has not been granted the permission to use provisional accounts.
	JSONErrorCodeProvisionalAccountsPermissionNotGranted JSONErrorCode = 530000
	// JSONErrorCodeIdTokenJWTExpired means: The ID token JWT you have provided is expired. You will need to get another one issued from the identity provider.
	JSONErrorCodeIdTokenJWTExpired JSONErrorCode = 530001
	// JSONErrorCodeIdTokenJWTIssuerMismatch means: The issuer in the ID token JWT you have provided does not match what you have configured.
	JSONErrorCodeIdTokenJWTIssuerMismatch JSONErrorCode = 530002
	// JSONErrorCodeIdTokenJWTAudienceMismatch means: The audience in the ID token JWT you have provided does not match the audience you specified in your OIDC configuration. Either update your configuration or pass in an ID token that was issued to your application.
	JSONErrorCodeIdTokenJWTAudienceMismatch JSONErrorCode = 530003
	// JSONErrorCodeIdTokenJWTIssuedTooLongAgo means: The ID token you provided was issued too long ago. Discord will not accept ID tokens issued beyond a week ago. You will need to get a new ID token issued from the identity provider.
	JSONErrorCodeIdTokenJWTIssuedTooLongAgo JSONErrorCode = 530004
	// JSONErrorCodeFailedToGenerateUniqueUsername means: Discord failed to generate a unique username within the allotted time. This is not a terminal error, and should resolve itself upon a retry.
	JSONErrorCodeFailedToGenerateUniqueUsername JSONErrorCode = 530006
	// JSONErrorCodeInvalidClientSecret means: Your client secret is invalid. Double check what you are sending or regenerate your client secret.
	JSONErrorCodeInvalidClientSecret JSONErrorCode = 530007
)

var _ error = (*Error)(nil)

// Error holds the *[http.Request], *[http.Response] & an error related to a REST request.
// It's always a pointer to *Error that is returned by the REST [Client].
type Error struct {
	// Request is the [http.Request] which caused the error.
	Request *http.Request `json:"-"`
	// RqBody is the raw body of the request.
	RqBody []byte `json:"-"`
	// Response is the [http.Response] which was returned by Discord.
	Response *http.Response `json:"-"`
	// RsBody is the raw body of the response.
	RsBody []byte `json:"-"`

	// Code is the [JSONErrorCode] returned by Discord, if any.
	Code JSONErrorCode `json:"code"`
	// Errors contains the detailed per-field errors returned by Discord, if any.
	Errors jsontext.Value `json:"errors"`
	// Message is the error message returned by Discord, if any.
	Message string `json:"message"`
}

// newError returns a new *[Error] with the given [http.Request], [http.Response] and their bodies, and unmarshals the response body into it.
func newError(rq *http.Request, rqBody []byte, rs *http.Response, rsBody []byte) *Error {
	err := &Error{
		Request:  rq,
		RqBody:   rqBody,
		Response: rs,
		RsBody:   rsBody,
	}
	_ = json.Unmarshal(rsBody, &err)

	return err
}

// Is returns true if the target is a *[Error] with the same [JSONErrorCode], or the same HTTP status code if either JSON error code is 0.
func (e *Error) Is(target error) bool {
	var err *Error
	if ok := errors.As(target, &err); !ok {
		return false
	}
	if e.Code != 0 && err.Code != 0 {
		return e.Code == err.Code
	}
	return err.Response != nil && e.Response != nil && err.Response.StatusCode == e.Response.StatusCode
}

// Error returns the error formatted as string.
// For [JSONErrorCodeInvalidFormBody] the detailed field errors are appended.
func (e *Error) Error() string {
	if e.Code != 0 {
		msg := fmt.Sprintf("%d: %s", e.Code, e.Message)
		if e.Code == 50035 {
			msg += fmt.Sprintf("\n%s", printErrors(e.Errors))
		}
		return msg
	}
	return fmt.Sprintf("Status: %s, Body: %s", e.Response.Status, string(e.RsBody))
}

// String returns the error formatted as string.
func (e *Error) String() string {
	return e.Error()
}

func printErrors(errors jsontext.Value) string {
	var m map[string]any
	if err := json.Unmarshal(errors, &m); err != nil {
		return ""
	}

	return parseErrors("", m)
}

func parseErrors(prefix string, err map[string]any) string {
	if errs, ok := err["_errors"]; ok {
		var s []string
		for _, e := range errs.([]any) {
			m := e.(map[string]any)
			s = append(s, fmt.Sprintf("%s -> %s: %s", prefix, m["code"], m["message"]))
		}
		return strings.Join(s, "\n")
	}

	var s []string
	for _, k := range slices.Sorted(maps.Keys(err)) {
		m := err[k].(map[string]any)

		nextPrefix := prefix
		if nextPrefix != "" {
			nextPrefix += " -> "
		}

		s = append(s, parseErrors(nextPrefix+k, m))
	}

	return strings.Join(s, "\n")
}

// IsJSONErrorCode returns true if the error is a *[Error] with one of the given [JSONErrorCode] values.
func IsJSONErrorCode(err error, codes ...JSONErrorCode) bool {
	var restErr *Error
	if ok := errors.As(err, &restErr); !ok {
		return false
	}
	return slices.Contains(codes, restErr.Code)
}
