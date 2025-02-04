package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math/rand/v2"

	database "github.com/sakuexe/taurudesign/internal/queries"
	_ "modernc.org/sqlite"
)

func seedWorks(queries *database.Queries) {
	ctx := context.Background()

	works, err := queries.GetWorks(ctx)
	if err != nil {
		panic("could not get works from database")
	}
	if len(works) != 0 {
		slog.Info("Works found in database, stopped seeding works", "works", len(works))
		return
	}

	err = queries.AddWork(ctx, database.AddWorkParams{
		Name: "Esimerkkityö #1",
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing
    elit. Dolorem sed quod officiis tempore a praesentium sequi.
    Voluptatem eum qui similique neque. Repudiandae libero eaque
    doloremque nulla at corporis quos maiores?`,
		Material: "PBT-muovi",
		Size:     sql.NullString{String: "20cm, 15cm, 20cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 29.99, Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #1", "error", err)
	}

	err = queries.AddWork(ctx, database.AddWorkParams{
		Name: "Esimerkkityö #2",
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing
    elit. Dolorem sed quod officiis tempore a praesentium sequi.
    Voluptatem eum qui similique neque. Repudiandae libero eaque
    doloremque nulla at corporis quos maiores?`,
		Material: "ABS-muovi",
		Size:     sql.NullString{String: "20cm, 15cm, 20cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 42.99, Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #2", "error", err)
	}

	err = queries.AddWork(ctx, database.AddWorkParams{
		Name: "Miljoona makapakaa ja silai etti tiedetteekkee ei voiolla",
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing
    elit. Dolorem sed quod officiis tempore a praesentium sequi.
    Voluptatem eum qui similique neque. Repudiandae libero eaque
    doloremque nulla at corporis quos maiores?`,
		Material: "PVC-muovi",
		Size:     sql.NullString{String: "10cm, 15cm, 10cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 28.99, Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #3", "error", err)
	}

	err = queries.AddWork(ctx, database.AddWorkParams{
		Name: "Esimerkkityö #4",
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing
    elit. Dolorem sed quod officiis tempore a praesentium sequi.
    Voluptatem eum qui similique neque. Repudiandae libero eaque
    doloremque nulla at corporis quos maiores?`,
		Material: "PBT-muovi",
		Size:     sql.NullString{String: "5cm, 5cm, 5cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 18.99, Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #4", "error", err)
	}

	err = queries.AddWork(ctx, database.AddWorkParams{
		Name: "Esimerkkityö #5",
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing
    elit. Dolorem sed quod officiis tempore a praesentium sequi.
    Voluptatem eum qui similique neque. Repudiandae libero eaque
    doloremque nulla at corporis quos maiores?`,
		Material: "ABS-muovi",
		Size:     sql.NullString{String: "20cm, 15cm, 20cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 52.99, Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #5", "error", err)
	}
}

func randomizeImageUrl() string {
	if rand.IntN(5) < 4 {
		return "/static/images/placeholder.png"
	}
	return ""
}

func seedWorkImages(queries *database.Queries) {
	ctx := context.Background()

	images, err := queries.GetAllWorkImages(ctx)
	if err != nil {
		panic("could not get WorkImages from database")
	}
	if len(images) != 0 {
		slog.Info("WorkImages already found in database, stopped seeding", "WorkImages", len(images))
		return
	}

	for index := range 5 {
    if index == 3 {
      continue
    }
		for range 4 {
			imageUrl := randomizeImageUrl()
			if imageUrl == "" {
        continue
			}
			err := queries.AddWorkImage(ctx, database.AddWorkImageParams{
				Workid:   int64(index + 1),
				Imageurl: imageUrl,
			})
			if err != nil {
				panic(fmt.Sprintf("error seeding work images for work #%d", index+1))
			}
		}
	}
}

func main() {
	db, err := sql.Open("sqlite", "db/taurudesign.db")
	queries := database.New(db)

	seedWorks(queries)
	seedWorkImages(queries)

	if err != nil {
		slog.Error("Could not connect to database", "error", err)
		return
	}
}
