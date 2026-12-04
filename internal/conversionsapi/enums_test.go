package conversionsapi

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/encode"
)

func enumOf[T any](t *testing.T, field string) string {
	t.Helper()
	f, ok := reflect.TypeFor[T]().FieldByName(field)
	if !ok {
		t.Fatalf("%s has no field %s", reflect.TypeFor[T](), field)
	}
	return f.Tag.Get("enum")
}

func joined[S ~string](values ...S) string {
	words := make([]string, len(values))
	for i, v := range values {
		words[i] = string(v)
	}
	return strings.Join(words, ",")
}

func TestTheWireEnumsNameEveryDomainValueInOrder(t *testing.T) {
	stages := joined(conversions.StageQueued, conversions.StageCopying, conversions.StageReady, conversions.StageRunning, conversions.StagePaused,
		conversions.StageChecking, conversions.StageReturning, conversions.StageLanding, conversions.StageDone, conversions.StageFailed, conversions.StageCanceled)
	lanes := joined(conversions.LaneMovedUp, conversions.LaneNew, conversions.LaneUpgrade, conversions.LaneBackfill)
	faults := joined(conversions.CodeEncoder, conversions.CodeFilter, conversions.CodeDevice, conversions.CodeCrash, conversions.CodeStalled,
		conversions.CodeShortOutput, conversions.CodeStreams, conversions.CodeCopyFailed, conversions.CodeReturnFailed, conversions.CodeUnreadable,
		conversions.CodeContainerAudio, conversions.CodeRefused)
	adjustFaults := joined(conversions.CodeDVLost, conversions.CodeDVUnconvertible, conversions.CodeSeedGone)
	classes := joined(encode.ClassH264x8, encode.ClassHEVCx8, encode.ClassHEVCx10, encode.ClassAV1x8, encode.ClassAV1x10, encode.ClassHDR10,
		encode.ClassHLG, encode.ClassDV5, encode.ClassDV81, encode.ClassDecodeSDR, encode.ClassDecodeHDR10, encode.ClassAny)
	for _, c := range []struct{ name, got, want string }{
		{"ConversionRow.Action", enumOf[ConversionRow](t, "Action"), joined(conversions.ActionMake, conversions.ActionAdjust)},
		{"FileAdjust.State", enumOf[FileAdjust](t, "State"), joined(conversions.FileWaiting, conversions.FileAdjusting, conversions.FileFailed,
			conversions.FileCanceled, conversions.FileNotAdjusted, conversions.FileOlder)},
		{"Did.Container", enumOf[Did](t, "Container"), joined(encode.MKV, encode.MP4)},
		{"Did.Added", enumOf[Did](t, "Added"), joined(encode.AddStereo, encode.AddAC3)},
		{"Did.Stays", enumOf[Did](t, "Stays"), joined(encode.StayTrueHD, encode.StayDTS, encode.StayPictureSubtitles, encode.StayDolbyVision7, encode.StayAttachments)},
		{"ConversionRow.Stage", enumOf[ConversionRow](t, "Stage"), stages},
		{"ConversionRow.Lane", enumOf[ConversionRow](t, "Lane"), lanes},
		{"laneRows.Lane", enumOf[laneRows](t, "Lane"), lanes},
		{"wait.Code", enumOf[wait](t, "Code"), joined(conversions.WaitInLine, conversions.WaitHours, conversions.WaitRoom, conversions.WaitCopying,
			conversions.WaitAway, conversions.WaitDownload, conversions.WaitTesting, conversions.WaitTranscode, conversions.WaitNoNode, conversions.WaitNoSource,
			conversions.WaitSourceSteps, conversions.WaitMoving, conversions.WaitPlaying)},
		{"failure.Class", enumOf[failure](t, "Class"), joined(conversions.RunClass, conversions.SourceClass)},
		{"failure.Code", enumOf[failure](t, "Code"), faults + "," + adjustFaults},
		{"attempt.Code", enumOf[attempt](t, "Code"), faults + "," + joined(conversions.CodeDiskFull) + "," + adjustFaults},
		{"attempt.Outcome", enumOf[attempt](t, "Outcome"), joined(conversions.AttemptFailed, conversions.AttemptStalled, conversions.AttemptDiskFull, conversions.AttemptPutBack)},
		{"conversionGroup.GroupKind", enumOf[conversionGroup](t, "GroupKind"), joined(conversions.GroupBackfill, conversions.GroupSeason)},
		{"listInput.Band", enumOf[listInput](t, "Band"), joined(conversions.BandAttention, conversions.BandConverting, conversions.BandNext)},
		{"proof.Class", enumOf[proof](t, "Class"), classes},
		{"proof.Step", enumOf[proof](t, "Step"), joined(encode.StepAdjust, encode.StepAdjustDV7)},
		{"proof.Path", enumOf[proof](t, "Path"), joined(encode.Hardware, encode.HardwareOpenCL, encode.Processor, encode.CopyPath)},
		{"proof.API", enumOf[proof](t, "API"), joined(encode.QSV, encode.VAAPI, encode.CUDA, encode.VideoToolbox)},
		{"sentence.API", enumOf[sentence](t, "API"), joined(encode.QSV, encode.VAAPI, encode.CUDA, encode.VideoToolbox)},
		{"shape.Codec", enumOf[shape](t, "Codec"), joined(encode.H264, encode.HEVC, encode.AV1)},
		{"shape.Depth", enumOf[shape](t, "Depth"), strconv.Itoa(int(encode.Bit8)) + "," + strconv.Itoa(int(encode.Bit10))},
		{"shape.Range", enumOf[shape](t, "Range"), joined(encode.SDR, encode.HDR10, encode.SourceRange)},
		{"shape.Curve", enumOf[shape](t, "Curve"), joined(encode.BT2390, encode.Hable, encode.Mobius, encode.Reinhard)},
	} {
		if c.got != c.want {
			t.Errorf("%s enum = %q, want %q", c.name, c.got, c.want)
		}
	}
}
