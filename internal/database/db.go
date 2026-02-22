package database

import (
	"database/sql"
	"log"
)

var DB *sql.DB

func Init(path string) {
	var err error

	DB, err = sql.Open("sqlite3", path)
	if err != nil {
		log.Fatal(err)
	}

	createTables()
}

func createTables() {
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);
	`

	sessionTable := `
	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		user_id INTEGER,
		expires_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	postsTable := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);
	`

	categoryTable := `
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
	);
	`

	seedCategories := `
	INSERT OR IGNORE INTO categories (name) VALUES
		('General'),
		('Technology'),
		('Gaming'),
		('News'),
		('Education'),
		('Science'),
		('Sports'),
		('Music'),
		('Movies & TV'),
		('Memes & Fun');
	`

	postCategoryTable := `
	CREATE TABLE IF NOT EXISTS post_categories (
		post_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		PRIMARY KEY (post_id, category_id),
		FOREIGN KEY(post_id) REFERENCES posts(id),
		FOREIGN KEY(category_id) REFERENCES categories(id)
	);
	`

	commentsTable := `
	CREATE TABLE IF NOT EXISTS comments (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	post_id INTEGER NOT NULL,
    	user_id INTEGER NOT NULL,
    	content TEXT NOT NULL,
    	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    	FOREIGN KEY(post_id) REFERENCES posts(id),
	    FOREIGN KEY(user_id) REFERENCES users(id)
	);
	`

	likeTable := `
	CREATE TABLE IF NOT EXISTS likes (
	    user_id INTEGER NOT NULL,
	    post_id INTEGER NOT NULL,
	    value INTEGER NOT NULL,
	    PRIMARY KEY (user_id, post_id),
	    FOREIGN KEY(post_id) REFERENCES posts(id),
	    FOREIGN KEY(user_id) REFERENCES users(id)
	);
	`

	commentLikeTable := `
	CREATE TABLE IF NOT EXISTS comment_likes (
	    user_id INTEGER NOT NULL,
	    comment_id INTEGER NOT NULL,
	    value INTEGER NOT NULL,
	    PRIMARY KEY (user_id, comment_id),
	    FOREIGN KEY(user_id) REFERENCES users(id),
	    FOREIGN KEY(comment_id) REFERENCES comments(id)
	);
	`
	_, err := DB.Exec(userTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(sessionTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(postsTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(categoryTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(seedCategories)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(postCategoryTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(commentsTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(likeTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(commentLikeTable)
	if err != nil {
		log.Fatal(err)
	}
}
