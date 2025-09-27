package campaign

func GenerateMessages(intent string, channels []string) map[string]string {
	messages := make(map[string]string)

	for _, ch := range channels {
		switch ch {
		case "Email":
			messages[ch] = "Check out our new arrivals – full catalog inside!"
		case "SMS":
			messages[ch] = "New arrivals are here. Shop now!"
		case "Push":
			messages[ch] = "🔥 Fresh products just dropped!"
		case "WhatsApp":
			messages[ch] = "Hi 👋 We’ve got new arrivals for you. Want to see?"
		default:
			messages[ch] = "Hello — check this out!"
		}
	}
	return messages
}
