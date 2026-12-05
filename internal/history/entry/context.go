package entry

import "github.com/jatassi/slipstream/internal/when"

// Context is what Render may read besides the facts.
type Context struct {
	when.Reader
	// Sender is the name of the Node that sends this message, for Test.
	Sender string
	// Member is the Member the message is worded for, nil for the Admins.
	Member *Reader
}
