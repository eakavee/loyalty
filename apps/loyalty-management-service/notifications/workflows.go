package notifications

type workflow string

const (
	WELCOME_MEMBER workflow = "welcome-member"
	UNLOCK_REWARD  workflow = "unlock-reward"
	REWARD_SUMMARY workflow = "reward-summary"
)
