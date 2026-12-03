## postgres commands

- start: sudo service postgresql start
- connect to db: psql 'postgres://postgres:postgres@localhost:5432/gator'

## mmigrations

- goose postgres 'postgres://postgres:postgres@localhost:5432/gator' up
- goose postgres 'postgres://postgres:postgres@localhost:5432/gator' down