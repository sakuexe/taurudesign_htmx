package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math/rand/v2"

	database "github.com/sakuexe/taurudesign/db/generated"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func seedMaterials(queries *database.Queries) {
	ctx := context.Background()

	materials, err := queries.GetMaterials(ctx)
	if err != nil {
		slog.Error("could not get works from database", "error", err.Error())
	}
	if len(materials) != 0 {
		slog.Info("Materials found in database, stopped seeding works", "works", len(materials))
		return
	}

	err = queries.AddMaterial(ctx, database.AddMaterialParams{
		Name: "PLA-muovi",
		PriceCents: 49,
		Description: sql.NullString{
			String: "Helppokäyttöinen, jäykkä ja biohajoava muovi. Tulostuu matalassa lämpötilassa ja vääntyy vähän, mutta kestää heikosti kuumuutta (~55–60 °C) ja iskuja.",
			Valid: true,
		},
	})

	err = queries.AddMaterial(ctx, database.AddMaterialParams{
		Name: "PETG-muovi",
		PriceCents: 109,
		Description: sql.NullString{
			String: "Kestävä, joustava ja kosteutta hyvin sietävä muovi; yhdistää PLA:n helppokäytön ja ABS:n lujuuden, kestää paremmin kuumuutta (~70–80 °C) ja iskuja.",
			Valid: true,
		},
	})

	err = queries.AddMaterial(ctx, database.AddMaterialParams{
		Name: "ABS-muovi",
		PriceCents: 129,
		Description: sql.NullString{
			String: "Lujuudeltaan erinomainen ja kuumuutta (jopa ~100 °C) hyvin kestävä muovi; ihanteellinen kestävien ja teknisten osien valmistukseen.",
			Valid: true,
		},
	})
	
	err = queries.AddMaterial(ctx, database.AddMaterialParams{
		Name: "TPU-muovi",
		PriceCents: 149,
		Description: sql.NullString{
			String: "Erittäin joustava ja kulutusta kestävä materiaali; sopii iskunkestäviin, taipuisiin ja pitävän pinnan omaaviin osiin. Lämmönkesto noin ~60-80 °C",
			Valid: true,
		},
	})

	materials, err = queries.GetMaterials(ctx)
	if err != nil {
		slog.Error("could not fetch Materials from database after creating them", "error", err)
	}
	slog.Info(fmt.Sprintf("Crated %d Materials into the database", len(materials)))
}

func seedWorks(queries *database.Queries) {
	ctx := context.Background()

	works, err := queries.GetWorks(ctx)
	if err != nil {
		slog.Error("could not get works from database", "error", err.Error())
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
		MaterialID: 1,
		Size:       sql.NullString{String: "20cm, 15cm, 20cm", Valid: true},
		Price:      sql.NullFloat64{Float64: 29.99, Valid: true},
		ModelUrl:   sql.NullString{String: "/static/models/planetary_gear.stl", Valid: true},
		ModelColor: sql.NullString{String: "#583ca6", Valid: true},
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
		MaterialID: 2,
		Size:     sql.NullString{String: "20cm, 15cm, 20cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 42.99, Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #2", "error", err)
	}

	err = queries.AddWork(ctx, database.AddWorkParams{
		Name: "Lorem ipsum dolor sit amet, consectetur adipiscing elit.",
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing
        elit. Dolorem sed quod officiis tempore a praesentium sequi.
        Voluptatem eum qui similique neque. Repudiandae libero eaque
        doloremque nulla at corporis quos maiores?`,
		MaterialID: 3,
		Size:     sql.NullString{String: "10cm, 15cm, 10cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 28.99, Valid: true},
		ModelUrl: sql.NullString{String: "/static/models/planetary_spinner.stl", Valid: true},
		ModelColor: sql.NullString{String: "#58a63c", Valid: true},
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
		MaterialID: 1,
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
		MaterialID: 3,
		Size:     sql.NullString{String: "20cm, 15cm, 20cm", Valid: true},
		Price:    sql.NullFloat64{Float64: 52.99, Valid: true},
		ModelUrl: sql.NullString{String: "/static/models/pawl.stl", Valid: true},
	})
	if err != nil {
		slog.Error("Could not seed database with work #5", "error", err)
	}

	works, err = queries.GetWorks(ctx)
	if err != nil {
		slog.Error("could not fetch Works from database after creating them", "error", err)
	}
	slog.Info(fmt.Sprintf("Crated %d Works into the database", len(works)))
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
		slog.Error("could not get WorkImages from database", "error", err.Error())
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
				WorkID:   int64(index + 1),
				ImageUrl: imageUrl,
			})
			if err != nil {
				panic(fmt.Sprintf("error seeding work images for work #%d", index+1))
			}
		}
	}

	images, err = queries.GetAllWorkImages(ctx)
	if err != nil {
		slog.Error("could not fetch WorkImages from database after creating them", "error", err.Error())
	}
	slog.Info(fmt.Sprintf("Crated %d WorkImages into the database", len(images)))
}

func seedUsers(queries *database.Queries) {
	ctx := context.Background()
	users, err := queries.GetUsers(ctx)
	if err != nil {
		slog.Error("Error while fetching users from database", "error", err.Error())
		return
	}
	if len(users) != 0 {
		slog.Info("Users already found in database, stopped seeding", "Users", len(users))
		return
	}

	devPassword, err := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.DefaultCost)
	if err != nil {
		slog.Info("Failed to generate a hash for the development password", "error", err.Error())
	}

	err = queries.AddUser(ctx, database.AddUserParams{
		Username: "saku",
		Password: string(devPassword),
		IsAdmin:  true,
	})
	if err != nil {
		slog.Error("Could not create User with name 'saku'", "error", err.Error())
	}

	queries.AddUser(ctx, database.AddUserParams{
		Username: "jere",
		Password: string(devPassword),
		IsAdmin:  false,
	})
	if err != nil {
		slog.Error("Could not create User with name 'jere'", "error", err.Error())
	}

	queries.AddUser(ctx, database.AddUserParams{
		Username: "tom",
		Password: string(devPassword),
		IsAdmin:  false,
	})
	if err != nil {
		slog.Error("Could not create User with name 'tom'", "error", err.Error())
	}

	users, err = queries.GetUsers(ctx)
	if err != nil {
		slog.Error("could not fetch WorkImages from database after creating them", "error", err.Error())
	}

	slog.Info(fmt.Sprintf("Crated %d Users into the database", len(users)))
}

func seedServices(queries *database.Queries) {
	ctx := context.Background()
	services, err := queries.GetServices(ctx)
	if err != nil {
		slog.Error("Error while fetching prices from database", "error", err.Error())
		return
	}
	if len(services) != 0 {
		slog.Info("Services already found in database, stopped seeding", "prices", len(services))
		return
	}

	err = queries.AddService(ctx, database.AddServiceParams{
		Name: "Suunnittelu ja mallinnus",
		PriceCents: 1699,
		HasDesign: true,
		HasPrinting: false,
		HasPostage: false,
	})
	if err != nil {
		slog.Error("Could not create service into database", "name", "Design")
	}

	err = queries.AddService(ctx, database.AddServiceParams{
		Name: "3D-tulostuspalvelu",
		PriceCents: 2599,
		HasDesign: false,
		HasPrinting: true,
		HasPostage: true,
	})
	if err != nil {
		slog.Error("Could not create service into database", "name", "Printing")
	}

	err = queries.AddService(ctx, database.AddServiceParams{
		Name: "3D-mallinnus",
		PriceCents: 3999,
		HasDesign: true,
		HasPrinting: true,
		HasPostage: true,
	})
	if err != nil {
		slog.Error("Could not create service into database", "name", "Modeling")
		return
	}

	services, err = queries.GetServices(ctx)
	if err != nil {
		slog.Error("could not fetch services from database after creating them", "error", err.Error())
	}

	slog.Info(fmt.Sprintf("Crated %d services into the database", len(services)))
}

func main() {
	db, err := sql.Open("sqlite", "db/taurudesign.db")
	if err != nil {
		slog.Error("Could not connect to database", "error", err)
		return
	}

	queries := database.New(db)

	seedMaterials(queries)
	seedWorks(queries)
	seedWorkImages(queries)
	seedUsers(queries)
	seedServices(queries)
}
