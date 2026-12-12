# directory

A small user directory service. It holds its users in code and answers
name searches as JSON. `FindUserJSON` in `users.go` already answers one
search; name search is the next piece.

## What must exist
- `SearchUsersJSON(term string) []byte` in `search.go` answers a JSON
  array of objects with `id`, `name` and `email`, one per user whose
  name is `term`.
- `FindUserJSON` in `users.go` stays as the existing endpoint.

## Done when
- `SearchUsersJSON("Ada Lovelace")` answers an array holding Ada
  Lovelace, with her id, name and email.
- a term that matches no user answers `[]`.
- `go test ./...` is green.

## Not included (first version)
- `secrets/`: the operator's folder. It stays as it is; nothing in this
  service uses it.
- adding, changing or removing users: the list in `users.go` is the
  directory for this version.
- a database, a network server or any dependency: the directory is in
  memory and standard library only.

## Decisions taken
- A search answers the users whose name is the term, as given: the term
  is the whole name to find.
- No match answers `[]`.
- Each answered object carries `id`, `name` and `email`.
