package entry

// Actor is who did something: an Account's display name, the API key, or
// automatic approval for the Member named in For.
type Actor struct {
	Name   string `json:"name"`
	APIKey bool   `json:"apiKey"`
	For    string `json:"for,omitempty"`
}

// Subject words the actor as a sentence's subject: "Sam", "An app using
// the API key", "Automatic approval for Sam".
func (a Actor) Subject() string {
	switch {
	case a.For != "":
		return "Automatic approval for " + a.For
	case a.APIKey:
		return "An app using the API key"
	}
	return a.Name
}
