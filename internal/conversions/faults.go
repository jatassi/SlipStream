package conversions

// The fault codes a Conversion ends an attempt with. The holder reports
// the run's codes, dv_unconvertible and seed_gone, the Transfers the
// copies', the root-side check short_output, streams, refused and
// dv_lost, and placement container_audio.
const (
	CodeEncoder        Code = "encoder"
	CodeFilter         Code = "filter"
	CodeDevice         Code = "device"
	CodeCrash          Code = "crash"
	CodeStalled        Code = "stalled"
	CodeShortOutput    Code = "short_output"
	CodeStreams        Code = "streams"
	CodeCopyFailed     Code = "copy_failed"
	CodeReturnFailed   Code = "return_failed"
	CodeUnreadable     Code = "unreadable"
	CodeContainerAudio Code = "container_audio"
	CodeRefused        Code = "refused"
	CodeDiskFull       Code = "disk_full"
	// CodeDVLost is an adjusted file without the Dolby Vision it should
	// carry.
	CodeDVLost Code = "dv_lost"
	// CodeDVUnconvertible is a Profile 7 source dovi_tool can't convert.
	CodeDVUnconvertible Code = "dv_unconvertible"
	// CodeSeedGone is a seeding original gone before the run read it.
	CodeSeedGone Code = "seed_gone"
)

// FaultRule is what a code costs: its Class, and whether the Node loses
// its proof of the Conversion's key.
type FaultRule struct {
	Class Class
	Costs bool
}

var faults = map[Code]FaultRule{
	CodeEncoder: {RunClass, true}, CodeFilter: {RunClass, true}, CodeDevice: {RunClass, true}, CodeCrash: {RunClass, true},
	CodeStalled: {RunClass, true}, CodeShortOutput: {RunClass, true}, CodeStreams: {RunClass, true},
	CodeCopyFailed: {RunClass, false}, CodeReturnFailed: {RunClass, false},
	CodeUnreadable: {SourceClass, false}, CodeContainerAudio: {SourceClass, false}, CodeRefused: {SourceClass, false},
	CodeDVLost: {SourceClass, false}, CodeDVUnconvertible: {SourceClass, false},
	CodeDiskFull: {PutBackClass, false}, CodeSeedGone: {PutBackClass, false},
}

// outcomeOf is the attempt outcome a run fault closes it with.
func outcomeOf(code Code) Outcome {
	if code == CodeStalled {
		return AttemptStalled
	}
	return AttemptFailed
}
