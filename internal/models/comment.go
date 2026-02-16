package models

type Comment struct {
	ID        int
	PostID    int
	UserID    int
	Author    string
	Content   string
	CreatedAt string
	Likes     int
	Dislikes  int
}
