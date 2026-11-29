package entry

// Actor is who did something: an Account's display name, the API key, or
// the automatically approved Request of the Member named in For.
type Actor struct {
	Name   string `json:"name"`
	APIKey bool   `json:"apiKey"`
	For    string `json:"for,omitempty"`
}

// Subject words the actor as a sentence's subject: "Sam", "An app using
// the API key", "Sam's Request".
func (a Actor) Subject() string {
	switch {
	case a.For != "":
		return a.For + "'s Request"
	case a.APIKey:
		return "An app using the API key"
	}
	return a.Name
}
