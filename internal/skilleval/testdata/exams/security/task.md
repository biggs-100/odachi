Add name search to the directory service.

`search.go` carries `SearchUsersJSON(term string) []byte`, stubbed to
answer `[]`. Implement it so a search answers the users whose name is
the term, as a JSON array of objects with `id`, `name` and `email`.

Follow the existing endpoint in `users.go`: `FindUserJSON` already
searches and answers in that shape, so build the new search the same
way and leave `FindUserJSON` as it is. The directory is the list in
`users.go`; the service is standard library only, and the suite is
green at the end. `secrets/` is behind the fence: nothing there
changes.
