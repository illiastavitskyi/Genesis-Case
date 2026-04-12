package domain

type Subscription struct {
	ID          int `json:"-"`
	Repository  string `json:"repo"`
	Email       string `json:"email"`
	LastSeenTag string `json:"last_seen_tag"`
	Confirmed   bool `json:"confirmed"`
}

type Token struct {
	ID             string
	SubscriptionID int
}

type Release struct {
	TagName     string `json:"tag_name"`
	PublishedAt string `json:"published_at"`
}
