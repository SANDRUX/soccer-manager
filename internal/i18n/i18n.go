// Package i18n provides simple key-based message translation.
// Supported languages: "en" (English) and "ka" (Georgian).
// Add new keys to both maps simultaneously to keep them in sync.
package i18n

// messages is a two-level map: language → key → translated string.
var messages = map[string]map[string]string{
	"en": {
		// Success messages
		"user.created":    "User created successfully",
		"user.login":      "Login successful",
		"team.updated":    "Team updated successfully",
		"player.updated":  "Player updated successfully",
		"transfer.listed": "Player listed for transfer",
		"transfer.bought": "Player purchased successfully",

		// Error messages
		"error.bad_request":         "Bad request: missing or invalid fields",
		"error.unauthorized":        "Unauthorized: please log in",
		"error.forbidden":           "Forbidden: you do not own this resource",
		"error.not_found":           "Resource not found",
		"error.email_taken":         "This email address is already registered",
		"error.invalid_credentials": "Invalid email or password",
		"error.insufficient_funds":  "Your team does not have enough budget",
		"error.own_player":          "You cannot buy a player from your own team",
		"error.already_listed":      "This player is already on the transfer list",
		"error.transfer_complete":   "This transfer has already been completed",
		"error.internal":            "Internal server error",
	},
	"ka": {
		// წარმატების შეტყობინებები
		"user.created":    "მომხმარებელი წარმატებით დარეგისტრირდა",
		"user.login":      "შესვლა წარმატებულია",
		"team.updated":    "გუნდი წარმატებით განახლდა",
		"player.updated":  "მოთამაშე წარმატებით განახლდა",
		"transfer.listed": "მოთამაშე ტრანსფერის სიაში დაემატა",
		"transfer.bought": "მოთამაშე წარმატებით შეძენილია",

		// შეცდომის შეტყობინებები
		"error.bad_request":         "არასწორი მოთხოვნა: გამოტოვებული ან არასწორი მონაცემები",
		"error.unauthorized":        "არაავტორიზებული: გთხოვთ შეხვიდეთ სისტემაში",
		"error.forbidden":           "აკრძალული: ეს რესურსი თქვენ არ გეკუთვნით",
		"error.not_found":           "რესურსი ვერ მოიძებნა",
		"error.email_taken":         "ეს ელ-ფოსტა უკვე დარეგისტრირებულია",
		"error.invalid_credentials": "არასწორი ელ-ფოსტა ან პაროლი",
		"error.insufficient_funds":  "გუნდს არ აქვს საკმარისი ბიუჯეტი",
		"error.own_player":          "საკუთარი გუნდის მოთამაშის შეძენა არ შეიძლება",
		"error.already_listed":      "ეს მოთამაშე უკვე ტრანსფერის სიაშია",
		"error.transfer_complete":   "ეს ტრანსფერი უკვე დასრულებულია",
		"error.internal":            "შიდა სერვერის შეცდომა",
	},
}

// T returns the translated string for key in lang.
func T(lang, key string) string {
	if langMap, ok := messages[lang]; ok {
		if msg, ok := langMap[key]; ok {
			return msg
		}
	}
	if msg, ok := messages["en"][key]; ok {
		return msg
	}
	return key
}
