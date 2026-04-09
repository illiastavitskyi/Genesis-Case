package domain

type Subscription struct {
	ID             int
	RepositoryLink string
	UserEmail      string
	LastSeenTag    string
	Confirmed      bool
}

type Token struct {
	ID             string
	Email          string
	RepositoryLink string
}
