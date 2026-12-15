package catalog

import "time"

// Member là một bạn đọc của thư viện.
type Member struct {
	ID       int
	Name     string
	Email    string
	JoinedAt time.Time
}
