package notifications

type workflow string

const (
	WELCOME_MEMBER     workflow = "welcome-member"
	UNLOCK_REWARD      workflow = "unlock-reward"
	BIRTHDAY           workflow = "birthday"
	REWARD_SUMMARY     workflow = "reward-summary"
	REWARD_SUMMARY_SMS workflow = "reward-summary-sms"
)
