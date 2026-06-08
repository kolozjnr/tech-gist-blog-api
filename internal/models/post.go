package models

type Post struct {
	ID       int64  `json:"id" db:"id"`
	Title    string `json:"title" db:"title"`
	Content  string `json:"content" db:"content"`
	Slug     string `json:"slug" db:"slug"`
	AuthorID int64  `json:"author_id" db:"author_id"`
}
