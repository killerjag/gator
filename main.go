package main

import (
	"fmt"
	"os"

	"github.com/killerjag/gator/internal/config"
	"github.com/killerjag/gator/internal/database"

	"database/sql"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	config_file := config.Read()
	s := state{
		cfg: &config_file,
	}

	dbURL := s.cfg.Db_url

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		os.Exit(1)
	}

	s.db = database.New(db)

	cmds := commands{
		command_list: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", handlerAddFeed)
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", handlerFollow)
	cmds.register("following", handlerFollowing)
	cmds.register("unfollow", handlerUnfollow)
	cmds.register("browse", handlerBrowse)

	args := os.Args
	if len(args) < 2 {
		fmt.Print("Not enough arguments\n")
		os.Exit(1)
	}

	new_command := command{
		name: args[1],
		args: args[2:],
	}

	err = cmds.run(&s, new_command)
	if err != nil {
		fmt.Print("", err)
		os.Exit(1)
	}
}
