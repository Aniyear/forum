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

		likes, dislikes, err := GetCommentLikes(comment.ID)
		if err != nil {
			return nil, err
		}
		comment.Likes = likes
		comment.Dislikes = dislikes

		comments = append(comments, comment)
	}

	return comments, nil
}

func GetCommentByID(commentID int) (*models.Comment, error) {
	var comment models.Comment
	err := DB.QueryRow(`
		SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.id = ?
	`, commentID).Scan(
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
	return &comment, nil
}

func DeleteComment(commentID int) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`DELETE FROM comment_likes WHERE comment_id = ?`, commentID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`DELETE FROM comments WHERE id = ?`, commentID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
