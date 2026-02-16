package database

import "database/sql"

func GetPostLikes(postID int) (int, int, error) {
	var likes int
	var dislikes int

	err := DB.QueryRow(`
	SELECT 
	    IFNULL(SUM(CASE WHEN VALUE = 1 THEN 1 ELSE 0 END), 0),
	    IFNULL(SUM(CASE WHEN VALUE =-1 THEN 1 ELSE 0 END), 0)
	FROM likes
	WHERE post_id = ?
	`, postID).Scan(&likes, &dislikes)

	if err != nil {
		return 0, 0, err
	}

	return likes, dislikes, nil
}

func GetCommentLikes(commentID int) (int, int, error) {
	var likes int
	var dislikes int

	err := DB.QueryRow(`
	SELECT 
	    IFNULL(SUM(CASE WHEN VALUE = 1 THEN 1 ELSE 0 END), 0),
	    IFNULL(SUM(CASE WHEN VALUE = -1 THEN 1 ELSE 0 END), 0)
	FROM comment_likes
	WHERE comment_id = ?
	`, commentID).Scan(&likes, &dislikes)

	if err != nil {
		return 0, 0, err
	}

	return likes, dislikes, nil
}

func RatePost(postID, userID, value int) error {
	var storedValue int
	err := DB.QueryRow(`
		SELECT value FROM likes WHERE post_id = ? AND user_id = ?
	`, postID, userID).Scan(&storedValue)

	if err == sql.ErrNoRows {
		_, err := DB.Exec(`
			INSERT INTO likes (post_id, user_id, value) VALUES (?, ?, ?)
		`, postID, userID, value)
		return err
	}
	if err != nil {
		return err
	}

	if storedValue == value {
		_, err = DB.Exec(`
			DELETE FROM likes WHERE post_id = ? AND user_id = ?
		`, postID, userID)
		return err
	}

	_, err = DB.Exec(`
		UPDATE likes SET value = ? WHERE post_id = ? AND user_id = ?
	`, value, postID, userID)

	return err
}

func RateComment(commentID, userID, value int) error {
	var storedValue int
	err := DB.QueryRow(`
		SELECT value FROM comment_likes WHERE comment_id = ? AND user_id = ?
	`, commentID, userID).Scan(&storedValue)

	if err == sql.ErrNoRows {
		_, err := DB.Exec(`
			INSERT INTO comment_likes (comment_id, user_id, value) VALUES (?, ?, ?)
		`, commentID, userID, value)
		return err
	}
	if err != nil {
		return err
	}

	if storedValue == value {
		_, err = DB.Exec(`
			DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?
		`, commentID, userID)
		return err
	}

	_, err = DB.Exec(`
		UPDATE comment_likes SET value = ? WHERE comment_id = ? AND user_id = ?
	`, value, commentID, userID)

	return err
}
