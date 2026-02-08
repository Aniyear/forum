package database

import "forum/internal/models"

func GetCommentsByPostID(postID int) ([]models.Comment, error) {
	var comments []models.Comment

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
	WHERE c.post_id = ?
	ORDER BY c.created_at 
	`, postID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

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
		comments = append(comments, comment)
	}

	return comments, nil
}
