package database

import "log"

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
		log.Fatal(err)
		return 0, 0, err
	}

	return likes, dislikes, nil
}
