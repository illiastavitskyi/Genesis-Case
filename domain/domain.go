package domain

type Subscription struct {
	ID          int
	Repository  string
	Email       string
	LastSeenTag string
	Confirmed   bool
}

type Token struct {
	ID             string
	SubscriptionID int
}

type Release struct {
	TagName     string
	PublishedAt string
}
