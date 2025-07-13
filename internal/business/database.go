package business

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	database "github.com/sakuexe/taurudesign/db/generated"
	_ "modernc.org/sqlite"
)

const databasePath = "db/taurudesign.db"

var (
	Queries            *database.Queries
	DatabaseConnection *sql.DB
	contextTimeout     = time.Second * 10
)

func InitializeDB() {
	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		slog.Error(fmt.Sprintf("could not open sqlite database from %s", databasePath), "error", err.Error())
		panic("shutting down...")
	}

	DatabaseConnection = db
	Queries = database.New(db)
}

func GetDefaultContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), contextTimeout)
}
