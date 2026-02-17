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
		WHERE posts.id IN (SELECT post_id FROM post_categories WHERE category_id = ?)
		GROUP BY posts.id
		ORDER BY posts.created_at DESC
	`, categoryID)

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

func GetPostsByUserID(userID int) ([]models.Post, error) {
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
		WHERE posts.user_id = ?
		GROUP BY posts.id
		ORDER BY posts.created_at DESC
	`, userID)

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

func GetLikedPostsByUserID(userID int) ([]models.Post, error) {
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
		JOIN likes l ON l.post_id = posts.id
		WHERE l.user_id = ? AND l.value = 1
		GROUP BY posts.id
		ORDER BY l.post_id DESC
	`, userID)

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
