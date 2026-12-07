# Gator

# How to use gator

You need to have postgres and Go installed

## postgres commands

- start: sudo service postgresql start
- connect to db: psql 'postgres://postgres:postgres@localhost:5432/gator'

## migrations

- goose postgres 'postgres://postgres:postgres@localhost:5432/gator' up
- goose postgres 'postgres://postgres:postgres@localhost:5432/gator' down

## commands

- register: create a new user and log in
- login: changes to a pre existing user
- users: list all users
- addfeed: adds a new rss feed with a url and follows it
- feeds: list all the feeds
- follow: follows a pre existing feed
- unfollow: unfollows a feed
- agg: starts a loop that aggregates content from the followed feeds
- browse: displays the most recent posts added to the database