package updates

// Local is config's top-level updates block.
type Local struct {
	// ExtraKey is one more minisign public key whose signature a Node
	// accepts, beside the keys built into it.
	ExtraKey string `yaml:"extra_key"`
}
