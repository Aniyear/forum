package models

type Post struct {
	ID         int
	UserID     int
	Title      string
	Content    string
	Author     string
	Categories []Category
	Comments   []Comment
	Likes      int
	Dislikes   int
	CreatedAt  string
}
