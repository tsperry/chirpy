# chirpy

boot.dev -  Learn HTTP Servers in Go Course

```
# use this to take down the db from ./sql/schema/
goose postgres "postgres://tom:@localhost:5432/chirpy" down

# then to rebuild or bring it back up or update it 
goose postgres "postgres://tom:@localhost:5432/chirpy" up

```


To explore psql 
```
psql "postgres://localhost:5432/chirpy?sslmode=disable"
```
