package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	_ "log"

	"gator-go/internal/config"
	"gator-go/internal/database"
	_ "net/http"
	"os"
)

type state struct {
	cfg *config.Config
	db *database.Queries
}

type command struct {
	name string
	args []string
}

type commands struct {
	cmd map[string]func(*state, command) error
}

func main() {
	cfg := config.Read()
	
	c := initializeCommands()
	

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Printf("Error opening DB: %s\n", err)
		os.Exit(1)
	}
	defer db.Close()

	dbQueries := database.New(db)
	s := &state{
		cfg: &cfg,
		db: dbQueries,
	}

	cmdLine := os.Args[1:]
	if len(cmdLine)<1 {
		fmt.Printf("No command given\n")
		os.Exit(1)
	}

	err = c.run(s, command{
		name: cmdLine[0],
		args: cmdLine[1:],
	})
	if err!= nil {
		fmt.Printf("Error: %s\n", err)
		os.Exit(1)
	}
	
}

func handlerLogin(s *state, cmd command) error {

	if len(cmd.args)!=1 {
		return fmt.Errorf("Wrong syntax: %s <username>\n", cmd.name)
	}
	if cmd.args[0]!="" {
		_, err := s.db.GetUser(context.Background(), cmd.args[0])
		if err != nil {
			return fmt.Errorf("User %s doesn't exist yet. Try registering first", cmd.args[0])
		}
		s.cfg.SetUser(cmd.args[0])
	} else {
		return fmt.Errorf("username cannot be empty")
	}
	fmt.Printf("Set active user to %s\n", cmd.args[0])
	return nil
}

func handlerRegister(s* state, cmd command) error {
	if len(cmd.args)!=1 {
		return fmt.Errorf("Wrong syntax: %s <username>\n", cmd.name)
	}
	params :=database.CreateUserParams{
		Name: cmd.args[0],
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("Couldn't create user: %w\n", err)
	}
	s.cfg.SetUser(cmd.args[0])
	fmt.Printf("User %s created and set as active user\n", cmd.args[0])

	return nil

}

func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't reset users: %w\n", err)
	}

	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't get users: %w\n", err)
	}
	for _, u := range users {
		fmt.Printf("- %s", u.Name)
		if u.Name == s.cfg.CurrentUserName {
			fmt.Printf(" (current)\n")
		} else {
			fmt.Printf("\n")
		}
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	var feed *RSSFeed
	var url string
	if len(cmd.args)<1 {
		//return fmt.Errorf("Wrong syntax: %s <url>\n", cmd.name)
		url = "https://www.wagslane.dev/index.xml" 
	} else {
		url = cmd.args[0]
	}

	feed, err := fetchFeed(context.Background(), url)

	if err != nil {
		return fmt.Errorf("Couldn't fetch feed: %w\n", err)
	}
	printFeed(feed)
	return nil
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.cmd[cmd.name]
	if !ok {
		return fmt.Errorf("invalid command %s", cmd.name)
	}
	return f(s, cmd)
}

func (c *commands) register(name string, fn func(*state, command) error) {
	c.cmd[name] = fn
}

func initializeCommands() *commands {
	c := &commands{
		cmd: make(map[string]func(*state, command) error),
	}
	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	return c
}
