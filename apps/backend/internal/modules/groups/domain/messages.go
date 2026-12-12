package domain

import "contractors-platform/backend/internal/modules/groups/definitions"

func VendorMissingMessage() string   { return definitions.MessageVendorMissing }
func GroupMissingMessage() string    { return definitions.MessageGroupMissing }
func ScheduleMissingMessage() string { return definitions.MessageScheduleMissing }
func NoActiveMessage() string        { return definitions.MessageNoActive }
func ClientMissingMessage() string   { return definitions.MessageClientMissing }
func PausedMessage() string          { return definitions.MessagePaused }
func ReviewMessage() string          { return definitions.MessageReview }
func SaveMessage() string            { return definitions.MessageSave }
func RunMessage() string             { return definitions.MessageRun }
func PeyMessage() string             { return definitions.MessagePey }
func JSONMessage() string            { return definitions.MessageJSON }
func OneObjectMessage() string       { return definitions.MessageOneObject }
func ContentTypeMessage() string     { return definitions.MessageContentType }
func TooLargeMessage() string        { return definitions.MessageTooLarge }
