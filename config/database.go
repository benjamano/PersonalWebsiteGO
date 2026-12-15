package config

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// InitDatabase initializes the SQLite database
func InitDatabase() error {
	var err error
	// busy_timeout makes concurrent writers (background jobs, backups) wait
	// for the lock instead of failing at once with SQLITE_BUSY.
	DB, err = sql.Open("sqlite", "file:./website.db?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}

	// Test the connection
	if err = DB.Ping(); err != nil {
		return err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS blogs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		author TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE TABLE IF NOT EXISTS user_playtime (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_name TEXT NOT NULL,
		date DATE NOT NULL DEFAULT CURRENT_DATE,
		last_login DATETIME,
		playtime INTEGER NOT NULL
	);
	
	CREATE TABLE IF NOT EXISTS public_ip_updates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		new_public_ip_address TEXT NOT NULL,
		old_public_ip_address TEXT,
		changed_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS log_messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		message TEXT NOT NULL,
		level TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS service_status (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service_name TEXT NOT NULL,
		status TEXT NOT NULL,
		checked_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS service_latency (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service_name TEXT NOT NULL,
		latency INTEGER NOT NULL,
		checked_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err = DB.Exec(createTableSQL)
	if err != nil {
		return err
	}

	log.Println("Database initialized successfully")
	return nil
}

func CloseDatabase() {
	if DB != nil {
		DB.Close()
	}
}

func LogMessage(level string, message string) {
	_, err := DB.Exec("INSERT INTO log_messages (level, message) VALUES (?, ?)", level, message)
	if err != nil {
		log.Println("Error logging message:", err)
	}
}