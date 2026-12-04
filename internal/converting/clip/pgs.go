package clip

import "encoding/binary"

// pgsOf is a PGS stream for a video of size s, which ffmpeg can copy but
// not encode: one white box at the foot of the frame for the first
// second.
func pgsOf(s Size) []byte {
	const w, h = 160, 20
	x, y := (s.W-w)/2, s.H-h-10
	window := be16(nil, 0x0100, x, y, w, h)
	object := be16([]byte{0, 0, 0, 0}, x, y)
	composition := func(n int, state byte, object []byte) []byte {
		b := append(be16(nil, s.W, s.H), 0x10)
		b = append(be16(b, n), state, 0, 0)
		if object == nil {
			return append(b, 0)
		}
		return append(append(b, 1), object...)
	}
	var rle []byte
	for range h {
		rle = append(rle, 0, 0xC0|byte(w>>8), byte(w), 1, 0, 0)
	}
	const n = 6*h + 4
	ods := append(be16([]byte{0, 0, 0, 0xC0, 0, byte(n >> 8), byte(n & 0xff)}, w, h), rle...)
	const second = 90000
	var out []byte
	for _, seg := range []struct {
		pts  uint32
		kind byte
		body []byte
	}{
		{0, 0x16, composition(0, 0x80, object)},
		{0, 0x17, window},
		{0, 0x14, []byte{0, 0, 1, 235, 128, 128, 255}},
		{0, 0x15, ods},
		{0, 0x80, nil},
		{second, 0x16, composition(1, 0, nil)},
		{second, 0x17, window},
		{second, 0x80, nil},
	} {
		out = append(out, 'P', 'G')
		out = binary.BigEndian.AppendUint32(out, seg.pts)
		out = binary.BigEndian.AppendUint32(out, 0)
		out = append(be16(append(out, seg.kind), len(seg.body)), seg.body...)
	}
	return out
}

func be16(b []byte, vs ...int) []byte {
	for _, v := range vs {
		b = binary.BigEndian.AppendUint16(b, uint16(v)) //nolint:gosec // a PGS field, under 65536
	}
	return b
}
