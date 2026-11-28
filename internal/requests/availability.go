package requests

import "github.com/jatassi/slipstream/internal/files"

// availabilityOf is what a search result reads: playable when the Work is
// in the library and every released live Item is Playable, one at least;
// partly when some Item is Playable; requested when an active Request
// names it.
func availabilityOf(w files.WorkReadiness, inLibrary, requested bool) Availability {
	released, playable, missing := 0, 0, false
	if inLibrary {
		for _, it := range w.Tree.Items {
			if !it.Live() {
				continue
			}
			ready := w.Items[it.ID]
			if ready.Playable {
				playable++
			}
			if ready.Released {
				released++
				missing = missing || !ready.Playable
			}
		}
	}
	switch {
	case released > 0 && !missing:
		return AvailabilityPlayable
	case playable > 0:
		return AvailabilityPartly
	case requested:
		return AvailabilityRequested
	}
	return AvailabilityNone
}
