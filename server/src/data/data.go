package data

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

type SystemUser struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Uid      string `json:"uid"`
	Gid      string `json:"gid"`
	HomeDir  string `json:"HomeDir"`
}

func SaveToDatabase(msg SystemUser) error {
	db, err := sql.Open("sqlite3", "./database.db")
	if err != nil {
		return err
	}
	defer db.Close()

// its my first time use the sql !
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS system_users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT,
		name TEXT,
		uid TEXT,
		gid TEXT,
		homedir TEXT
	)`)
	
	if err != nil {
		return err
	}

	_, err = db.Exec(`INSERT INTO system_users (username, name, uid, gid, homedir) 
		VALUES (?, ?, ?, ?, ?)`, 
		msg.Username, msg.Name, msg.Uid, msg.Gid, msg.HomeDir)
		
	return err
}