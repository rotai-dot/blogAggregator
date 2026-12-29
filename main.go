package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/rotai-dot/blog_aggregator/internal/config"
	"github.com/rotai-dot/blog_aggregator/internal/database"
)

type state struct{
	config *config.Config
	db *database.Queries
}

func main() {

	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error loading the file: %s", err)
		os.Exit(1)
	}

	dbURL := cfg.DBURL

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("error opening the database: %s", err)
		os.Exit(1)
	}
	

	appState:= state{
		config: &cfg,
		db: database.New(db),
	}

	appCommands := commands{
		cmds: make(map[string]func(*state, command) error),
	}

	appCommands.register("login", handlerLogin)
	appCommands.register("register", handlerRegister)
	appCommands.register("reset", handlerReset)
	appCommands.register("users", handlerUsers)

	arguments:= os.Args[1:]
	if len(arguments) < 1 {
		fmt.Println("a command needs to be provided")
		os.Exit(1)
	}
	cmd := arguments[0]
	args := arguments[1:]

	appCommand := command{
		name: cmd,
		arguments: args,
	}

	err = appCommands.run(&appState, appCommand)
	if err != nil{
		fmt.Println(err)
		os.Exit(1)
	}

}
