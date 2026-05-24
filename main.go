package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("Please login first: %w\n", err)
		}
		return handler(s, cmd, currentUser)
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
	
	var interval time.Duration

	if len(cmd.args)<1 {
		interval, _ = time.ParseDuration("10m")
	}
	interval, err := time.ParseDuration(cmd.args[0])
	if err!=nil {
		return fmt.Errorf("Invalid interval %s. Please use a valid time duration (e.g., 10m, 1h)", cmd.args[0])
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for ; ; <-ticker.C {
		scrapeAllFeeds(s)
	}

}

func handlerAddFeed(s *state, cmd command, currentUser database.User) error {
	// addfeed <name> <url>
	// adds a new feed to the database under the currently logged in user
	if len(cmd.args)!=2 {

		return fmt.Errorf("Wrong syntax: %s <name> <url>\n", cmd.name)
	}
	
	f, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.args[0],
		Url: cmd.args[1],
		UserID: currentUser.ID,
	})
	// if feed exists, print notification, but don't return an error
	if err != nil && strings.Contains(err.Error(),"duplicate key") {
		fmt.Printf("Feed with name %s already exists\n", cmd.args[0])
		return nil
	}
	if err != nil {
		return fmt.Errorf("Couldn't create feed: %w\n", err)
	}
	fmt.Printf("Created feed %s with url %s\n", f.Name, f.Url)
	fmt.Printf("Feed ID: %v\n", f.ID)
	_, err = fetchFeed(context.Background(), f.Url)
	if err != nil {
		return fmt.Errorf("Couldn't fetch feed: %w\n", err)
	}

	// Create a feed follow for the newly created feed
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UserID: currentUser.ID,
		FeedID: f.ID,
	})
	fmt.Printf("Followed feed %s for user %s\n", f.Name, s.cfg.CurrentUserName)
	fmt.Printf("Feed added successfully\n")
	
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't get feeds: %w\n", err)
	}
	for _, f := range feeds {
		user, err := s.db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return fmt.Errorf("Couldn't get user: %w\n", err)
		}
		fmt.Printf("- %s (%s): %s\n", f.Name, user.Name, f.Url)
	}
	return nil
}

func handlerFollow(s *state, cmd command, currentUser database.User) error {
	// syntax: follow <url>
	if len(cmd.args)!=1 {
		return fmt.Errorf("Wrong syntax: %s <url>\n", cmd.name)
	}
	
	// check if feed already exists
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Couldn't get feed: %w\nRegister it first\n", err)
	}
	// follow the feed
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UserID: currentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Couldn't follow feed: %w\n", err)
	}
	fmt.Printf("Followed feed %s for user %s\n", feed.Name, s.cfg.CurrentUserName)
	return nil
}

func handlerFollowing(s *state, cmd command, currentUser database.User) error {
	
	// get all feeds followed by current user
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("Couldn't get feeds: %w\n", err)
	}
	for i, f := range feeds {
		if i==0 {
			fmt.Printf("Feeds followed by %s:\n", s.cfg.CurrentUserName)
		}
		fmt.Printf("%d - %s\n", i+1, f.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.args)!=1 {
		return fmt.Errorf("Wrong syntax: %s <url>\n", cmd.name)
	}
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Couldn't get feed: %w\n", err)
	}
	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: currentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Couldn't unfollow feed: %w\n", err)
	}
	fmt.Printf("Unfollowed feed %s for user %s\n", feed.Name, s.cfg.CurrentUserName)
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
	c.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	c.register("feeds", handlerFeeds)
	c.register("follow", middlewareLoggedIn(handlerFollow))
	c.register("following",middlewareLoggedIn(handlerFollowing))
	c.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	return c
}

func scrapeAllFeeds(s *state) {
	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		fmt.Printf("Couldn't get feeds: %s\n", err)
		return
	}
	for _, f := range feeds {
		fmt.Printf("Scraping feed %s\n", f.Name)
		_, err := fetchFeed(context.Background(), f.Url)
		if err != nil {
			fmt.Printf("Couldn't fetch feed: %s\n", err)
			continue
		}
		fmt.Printf("Scraped feed %s\n", f.Name)
		// wait 1 second between scraping feeds
		time.Sleep(1 * time.Second)
	}
	fmt.Printf("Done scraping all feeds\n")
}