package database

import (
	"forum/internal/models"
	"strings"
)

// scanPosts is a shared helper that scans post rows and enriches them
// with comments and likes in batch (solving N+1).
func scanPosts(rows rowScanner) ([]models.Post, error) {
	defer rows.Close()

	var posts []models.Post
	var postIDs []int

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

		posts = append(posts, post)
		postIDs = append(postIDs, post.ID)
	}

	if len(posts) == 0 {
		return posts, nil
	}

	// Batch load post likes (1 query instead of N)
	if err := batchLoadPostLikes(posts, postIDs); err != nil {
		return nil, err
	}

	// Batch load comments (1 query instead of N)
	commentsMap, err := batchLoadComments(postIDs)
	if err != nil {
		return nil, err
	}

	// Collect all comment IDs for batch loading comment likes
	var allCommentIDs []int
	for _, comments := range commentsMap {
		for _, c := range comments {
			allCommentIDs = append(allCommentIDs, c.ID)
		}
	}

	// Batch load comment likes (1 query instead of M)
	if len(allCommentIDs) > 0 {
		if err := batchLoadCommentLikes(commentsMap, allCommentIDs); err != nil {
			return nil, err
		}
	}

	// Assign comments to posts
	for i := range posts {
		posts[i].Comments = commentsMap[posts[i].ID]
	}

	return posts, nil
}

// batchLoadPostLikes loads likes/dislikes for all posts in one query.
func batchLoadPostLikes(posts []models.Post, postIDs []int) error {
	placeholders := makeplaceholders(len(postIDs))
	args := intsToArgs(postIDs)

	rows, err := DB.Query(`
		SELECT 
			post_id,
			IFNULL(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0),
			IFNULL(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0)
		FROM likes
		WHERE post_id IN (`+placeholders+`)
		GROUP BY post_id
	`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	likesMap := make(map[int][2]int) // post_id -> [likes, dislikes]
	for rows.Next() {
		var postID, likes, dislikes int
		if err := rows.Scan(&postID, &likes, &dislikes); err != nil {
			return err
		}
		likesMap[postID] = [2]int{likes, dislikes}
	}

	for i := range posts {
		if ld, ok := likesMap[posts[i].ID]; ok {
			posts[i].Likes = ld[0]
			posts[i].Dislikes = ld[1]
		}
	}

	return nil
}

// batchLoadComments loads all comments for the given post IDs in one query.
func batchLoadComments(postIDs []int) (map[int][]models.Comment, error) {
	placeholders := makeplaceholders(len(postIDs))
	args := intsToArgs(postIDs)

	rows, err := DB.Query(`
		SELECT 
			c.id,
			c.post_id,
			c.user_id,
			u.username,
			c.content,
			c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.post_id IN (`+placeholders+`)
		ORDER BY c.created_at
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	commentsMap := make(map[int][]models.Comment)
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.UserID,
			&comment.Author,
			&comment.Content,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		commentsMap[comment.PostID] = append(commentsMap[comment.PostID], comment)
	}

	return commentsMap, nil
}

// batchLoadCommentLikes loads likes/dislikes for all comments in one query.
func batchLoadCommentLikes(commentsMap map[int][]models.Comment, commentIDs []int) error {
	placeholders := makeplaceholders(len(commentIDs))
	args := intsToArgs(commentIDs)

	rows, err := DB.Query(`
		SELECT 
			comment_id,
			IFNULL(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0),
			IFNULL(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0)
		FROM comment_likes
		WHERE comment_id IN (`+placeholders+`)
		GROUP BY comment_id
	`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	likesMap := make(map[int][2]int)
	for rows.Next() {
		var commentID, likes, dislikes int
		if err := rows.Scan(&commentID, &likes, &dislikes); err != nil {
			return err
		}
		likesMap[commentID] = [2]int{likes, dislikes}
	}

	for postID := range commentsMap {
		for i := range commentsMap[postID] {
			if ld, ok := likesMap[commentsMap[postID][i].ID]; ok {
				commentsMap[postID][i].Likes = ld[0]
				commentsMap[postID][i].Dislikes = ld[1]
			}
		}
	}

	return nil
}

// Helper: generate "?,?,?" placeholders
func makeplaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

// Helper: convert []int to []interface{} for query args
func intsToArgs(ids []int) []interface{} {
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

// rowScanner interface to abstract *sql.Rows
type rowScanner interface {
	Next() bool
	Scan(dest ...interface{}) error
	Close() error
}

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

	return scanPosts(rows)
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

	return scanPosts(rows)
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

	return scanPosts(rows)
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

	return scanPosts(rows)
}

func GetPostByID(postID int) (*models.Post, error) {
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
		WHERE posts.id = ?
		GROUP BY posts.id
	`, postID)
	if err != nil {
		return nil, err
	}

	posts, err := scanPosts(rows)
	if err != nil {
		return nil, err
	}

	if len(posts) == 0 {
		return nil, nil
	}

	return &posts[0], nil
}

func DeletePost(postID int) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		DELETE FROM comment_likes 
		WHERE comment_id IN (SELECT id FROM comments WHERE post_id = ?)
	`, postID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`DELETE FROM comments WHERE post_id = ?`, postID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`DELETE FROM likes WHERE post_id = ?`, postID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`DELETE FROM post_categories WHERE post_id = ?`, postID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`DELETE FROM posts WHERE id = ?`, postID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
