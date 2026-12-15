package background

import (
	"PersonalWebsiteGO/config"
	"PersonalWebsiteGO/handlers"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func StartPlaytimeChecker() {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for {
			// fmt.Println("Checking player playtime...")

			handlers.CheckAndUpdatePlaytime()

			<-ticker.C
		}
	}()
}

func StartPublicIpValidator() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			// fmt.Println("Validating public IP address...")

			handlers.CheckToUpdatePublicIp()
			<-ticker.C
		}
	}()
}

// backupsToKeep is how many database backups are kept before the oldest are deleted.
const backupsToKeep = 14

// StartDatabaseBackups snapshots website.db at startup (so every deploy gets
// one) and then once a day. Backups go to BACKUP_DIR (default ./backups).
func StartDatabaseBackups() {
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			if err := backupDatabase(); err != nil {
				log.Println("Database backup failed:", err)
				config.LogMessage("ERROR", "Database backup failed: "+err.Error())
			}
			<-ticker.C
		}
	}()
}

func backupDatabase() error {
	dir := os.Getenv("BACKUP_DIR")
	if dir == "" {
		dir = "./backups"
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	// VACUUM INTO writes a consistent copy of the live database, which a
	// plain file copy cannot guarantee while the site is writing to it.
	dest := filepath.Join(dir, "website-"+time.Now().Format("20060102-150405")+".db")
	if _, err := config.DB.Exec("VACUUM INTO ?", dest); err != nil {
		return err
	}
	config.LogMessage("INFO", "Database backed up to "+dest)

	old, err := filepath.Glob(filepath.Join(dir, "website-*.db"))
	if err != nil {
		return err
	}
	sort.Strings(old) // names sort by timestamp
	for len(old) > backupsToKeep {
		if err := os.Remove(old[0]); err != nil {
			return fmt.Errorf("removing old backup: %w", err)
		}
		old = old[1:]
	}
	return nil
}
