package database

import (
	"forum/internal/models"
	"strings"
)

func GetAllPosts() ([]models.Post, error) {
	rows, err := DB.Query(`
		SELECT 
		    posts.id, 
		    posts.user_id, 
		    posts.title, 
		    posts.content, 
		    users.username, 
		    posts.created_at,
		    IFNULL(GROUP_CONCAT(c.name, ','),'')
		FROM posts 
		JOIN users ON posts.user_id = users.id
		LEFT JOIN post_categories pc ON pc.post_id = posts.id
		LEFT JOIN categories c ON c.id = pc.category_id
		GROUP BY posts.id
		ORDER BY posts.created_at DESC
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		var categories string

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Title,
			&post.Content,
			&post.Author,
			&post.CreatedAt,
			&categories,
		)

		if err != nil {
			return nil, err
		}

		if categories != "" {
			names := strings.Split(categories, ",")
			for _, name := range names {
				post.Categories = append(post.Categories, models.Category{
					Name: name,
				})
			}
		}

		comments, err := GetCommentsByPostID(post.ID)
		if err != nil {
			return nil, err
		}
		post.Comments = comments

		likes, dislikes, err := GetPostLikes(post.ID)
		if err != nil {
			return nil, err
		}
		post.Likes = likes
		post.Dislikes = dislikes

		posts = append(posts, post)
	}

	return posts, nil
}

func GetPostsByCategory(categoryID int) ([]models.Post, error) {
	rows, err := DB.Query(`
	SELECT 
	    p.id,
	    p.user_id,
	    p.title,
	    p.content,
	    u.username,
	    p.created_at,
	    IFNULL(GROUP_CONCAT(p.name, ','), '')
	FROM posts p
	JOIN users u ON p.user_id = u.id
	JOIN post_categories pc ON pc.post_id = p.id
	JOIN categories c ON c.id = pc.category_id
	WHERE c.id = ?
	GROUP BY p.id
	ORDER BY p.created_at DESC	
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	if rows.Next() {
		var post models.Post
		var categories string
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Title,
			&post.Content,
			&post.Author,
			&post.CreatedAt,
			&categories,
		)
		if err != nil {
			return nil, err
		}
		if categories != "" {
			names := strings.Split(categories, ",")
			for _, name := range names {
				post.Categories = append(post.Categories, models.Category{
					Name: name,
				})
			}
		}
		posts = append(posts, post)
	}
	return posts, nil
}
