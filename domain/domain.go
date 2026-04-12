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
	TagName     string `json:"tag_name"`
	PublishedAt string `json:"published_at"`
}
