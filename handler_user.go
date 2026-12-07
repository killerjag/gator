package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/killerjag/gator/internal/database"
)

//func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("login expects an argument\n")
	}

	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)

	fmt.Printf("The user has been set to %s\n", s.cfg.Current_username)

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("register expects an argument\n")
	}

	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}

	user, err := s.db.CreateUser(context.Background(), newUser)
	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)
	fmt.Printf("New user %s was registered\n", user.Name)

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Database reset successful")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	userList, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range userList {
		if user.Name == s.cfg.Current_username {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("agg expects a time\n")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("addfeed expects a name and a url\n")
	}

	currentUser, err := s.db.GetUser(context.Background(), s.cfg.Current_username)
	if err != nil {
		return err
	}

	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    currentUser.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return err
	}

	newFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	}

	newFeedFollow, err := s.db.CreateFeedFollow(context.Background(), newFollow)
	if err != nil {
		return err
	}

	fmt.Printf("New feed %s at %s was created\n", feed.Name, feed.Url)
	fmt.Printf("%s followed %s\n", newFeedFollow.UserName, newFeedFollow.FeedName)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feedList, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feedList {
		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("Feed's name: %s\n", feed.Name)
		fmt.Printf("URL: %s\n", feed.Url)
		fmt.Printf("Created by: %s\n\n", user.Name)
	}
	return nil
}

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("follow expects a URL")
	}

	currentUser, err := s.db.GetUser(context.Background(), s.cfg.Current_username)
	if err != nil {
		return err
	}

	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	newFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	}

	newFeedFollow, err := s.db.CreateFeedFollow(context.Background(), newFollow)
	if err != nil {
		return err
	}

	fmt.Printf("%s followed %s\n", newFeedFollow.UserName, newFeedFollow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.Current_username)
	if err != nil {
		return err
	}

	followList, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return err
	}

	fmt.Printf("%s follows:\n", currentUser.Name)
	for _, follow := range followList {
		fmt.Printf("%s\n", follow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.Current_username)
	if err != nil {
		return err
	}
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	unfollowedFeed := database.UnfollowParams{
		UserID: currentUser.ID,
		FeedID: feed.ID,
	}

	_, err = s.db.Unfollow(context.Background(), unfollowedFeed)
	if err != nil {
		return err
	}

	fmt.Printf("%s unfollowed %s\n", currentUser.Name, feed.Name)

	return nil
}

func handlerBrowse(s *state, cmd command) error {
	limit := 2
	var err error
	if len(cmd.args) > 0 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
	}

	postList, err := s.db.GetPostsForUser(context.Background(), int32(limit))
	if err != nil {
		return err
	}

	for _, post := range postList {
		fmt.Println(post.Title.String)
		fmt.Println(post.Description.String)
		fmt.Println(post.Url)
	}

	return nil
}
