package directory

// searchResult is one answered user, as a JSON object.
type searchResult struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// SearchUsersJSON answers the users whose name is term, as a JSON
// array. It is the endpoint still to build.
func SearchUsersJSON(term string) []byte {
	return []byte("[]")
}
