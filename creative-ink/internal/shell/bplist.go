package shell

import (
	"encoding/binary"
	"errors"
	"math"
	"unicode/utf16"
)

// A minimal reader of binary property lists ("bplist00"), the format of
// macOS preferences and of the NSKeyedArchiver blobs inside them. It is enough
// to read a Terminal.app profile; it never writes. The file is untrusted
// input: every offset and count is checked, and nesting is limited.

var errBadPlist = errors.New("plist binario no válido")

// plistUID is a reference into the $objects array of an NSKeyedArchiver.
type plistUID uint64

const (
	maxPlistDepth   = 32
	maxPlistObjects = 1 << 20
	// maxPlistVisits bounds the work: refs may point back to shared or
	// cyclic objects, and depth alone would still allow exponential fan-out.
	maxPlistVisits = 1 << 18
)

type bplist struct {
	data    []byte
	offsets []uint64
	refSize int
	visits  int
}

// parseBinaryPlist decodes data into nil, bool, int64, float64, string,
// []byte, plistUID, []any or map[string]any.
func parseBinaryPlist(data []byte) (v any, err error) {
	// The file comes from outside the app: a corrupt one must never crash it.
	defer func() {
		if recover() != nil {
			v, err = nil, errBadPlist
		}
	}()
	if len(data) < 8+32 || string(data[:8]) != "bplist00" {
		return nil, errBadPlist
	}
	t := data[len(data)-32:]
	offSize, refSize := int(t[6]), int(t[7])
	numObjects := binary.BigEndian.Uint64(t[8:16])
	top := binary.BigEndian.Uint64(t[16:24])
	tableAt := binary.BigEndian.Uint64(t[24:32])
	if offSize < 1 || offSize > 8 || refSize < 1 || refSize > 8 ||
		numObjects == 0 || numObjects > maxPlistObjects || top >= numObjects {
		return nil, errBadPlist
	}
	end := uint64(len(data) - 32)
	if tableAt < 8 || tableAt > end || (end-tableAt)/uint64(offSize) < numObjects {
		return nil, errBadPlist
	}
	p := &bplist{data: data[:end], refSize: refSize, offsets: make([]uint64, numObjects)}
	for i := range p.offsets {
		p.offsets[i] = readUint(data[tableAt+uint64(i*offSize):], offSize)
	}
	return p.object(top, 0)
}

func readUint(b []byte, size int) uint64 {
	var v uint64
	for i := 0; i < size; i++ {
		v = v<<8 | uint64(b[i])
	}
	return v
}

// bytes returns n bytes at off, or an error if they are out of range.
func (p *bplist) bytes(off, n uint64) ([]byte, error) {
	if off > uint64(len(p.data)) || n > uint64(len(p.data))-off {
		return nil, errBadPlist
	}
	return p.data[off : off+n], nil
}

// count reads the length of a data, string, array or dict object: the low
// nibble of the marker, or an int object after it when the nibble is 0xF.
func (p *bplist) count(off uint64, low byte) (n, next uint64, err error) {
	if low != 0x0F {
		return uint64(low), off + 1, nil
	}
	defer func() {
		// Every element takes at least one byte: a larger count is corrupt,
		// and checking it here keeps n*refSize from overflowing.
		if err == nil && n > uint64(len(p.data)) {
			n, next, err = 0, 0, errBadPlist
		}
	}()
	m, err := p.bytes(off+1, 1)
	if err != nil || m[0]>>4 != 0x1 {
		return 0, 0, errBadPlist
	}
	size := uint64(1) << (m[0] & 0x0F)
	if size > 8 {
		return 0, 0, errBadPlist
	}
	b, err := p.bytes(off+2, size)
	if err != nil {
		return 0, 0, err
	}
	return readUint(b, int(size)), off + 2 + size, nil
}

func (p *bplist) ref(off uint64, i uint64) (uint64, error) {
	b, err := p.bytes(off+i*uint64(p.refSize), uint64(p.refSize))
	if err != nil {
		return 0, err
	}
	return readUint(b, p.refSize), nil
}

func (p *bplist) object(index uint64, depth int) (any, error) {
	p.visits++
	if index >= uint64(len(p.offsets)) || depth > maxPlistDepth || p.visits > maxPlistVisits {
		return nil, errBadPlist
	}
	off := p.offsets[index]
	m, err := p.bytes(off, 1)
	if err != nil {
		return nil, err
	}
	kind, low := m[0]>>4, m[0]&0x0F
	switch kind {
	case 0x0:
		switch low {
		case 0x8:
			return false, nil
		case 0x9:
			return true, nil
		}
		return nil, nil
	case 0x1: // int: 1, 2, 4 or 8 bytes (16-byte ints are not needed here)
		size := uint64(1) << low
		if size > 8 {
			return nil, errBadPlist
		}
		b, err := p.bytes(off+1, size)
		if err != nil {
			return nil, err
		}
		return int64(readUint(b, int(size))), nil
	case 0x2, 0x3: // real, date
		size := uint64(1) << low
		if kind == 0x3 {
			size = 8
		}
		b, err := p.bytes(off+1, size)
		if err != nil {
			return nil, err
		}
		switch size {
		case 4:
			return float64(math.Float32frombits(binary.BigEndian.Uint32(b))), nil
		case 8:
			return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
		}
		return nil, errBadPlist
	case 0x4, 0x5, 0x6:
		n, at, err := p.count(off, low)
		if err != nil {
			return nil, err
		}
		if kind == 0x6 {
			if n > uint64(len(p.data)) {
				return nil, errBadPlist
			}
			b, err := p.bytes(at, 2*n)
			if err != nil {
				return nil, err
			}
			u := make([]uint16, n)
			for i := range u {
				u[i] = binary.BigEndian.Uint16(b[2*i:])
			}
			return string(utf16.Decode(u)), nil
		}
		b, err := p.bytes(at, n)
		if err != nil {
			return nil, err
		}
		if kind == 0x5 {
			return string(b), nil
		}
		return append([]byte(nil), b...), nil
	case 0x8:
		b, err := p.bytes(off+1, uint64(low)+1)
		if err != nil || low > 7 {
			return nil, errBadPlist
		}
		return plistUID(readUint(b, int(low)+1)), nil
	case 0xA:
		n, at, err := p.count(off, low)
		if err != nil {
			return nil, err
		}
		if _, err := p.bytes(at, n*uint64(p.refSize)); err != nil {
			return nil, err
		}
		out := make([]any, 0, n)
		for i := uint64(0); i < n; i++ {
			r, err := p.ref(at, i)
			if err != nil {
				return nil, err
			}
			v, err := p.object(r, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 0xD:
		n, at, err := p.count(off, low)
		if err != nil {
			return nil, err
		}
		if _, err := p.bytes(at, 2*n*uint64(p.refSize)); err != nil {
			return nil, err
		}
		out := make(map[string]any, n)
		for i := uint64(0); i < n; i++ {
			kr, err := p.ref(at, i)
			if err != nil {
				return nil, err
			}
			vr, err := p.ref(at, n+i)
			if err != nil {
				return nil, err
			}
			k, err := p.object(kr, depth+1)
			if err != nil {
				return nil, err
			}
			key, ok := k.(string)
			if !ok {
				return nil, errBadPlist
			}
			v, err := p.object(vr, depth+1)
			if err != nil {
				return nil, err
			}
			out[key] = v
		}
		return out, nil
	}
	return nil, errBadPlist
}

// keyedArchive is an NSKeyedArchiver blob: its root object and the table its
// UIDs point into.
type keyedArchive struct {
	objects []any
	root    map[string]any
}

func parseKeyedArchive(data []byte) (*keyedArchive, error) {
	v, err := parseBinaryPlist(data)
	if err != nil {
		return nil, err
	}
	top, _ := v.(map[string]any)
	objects, _ := top["$objects"].([]any)
	t, _ := top["$top"].(map[string]any)
	a := &keyedArchive{objects: objects}
	root, ok := a.resolve(t["root"]).(map[string]any)
	if !ok {
		return nil, errBadPlist
	}
	a.root = root
	return a, nil
}

// resolve follows a UID to its object; any other value is returned as is.
func (a *keyedArchive) resolve(v any) any {
	if uid, ok := v.(plistUID); ok {
		if uint64(uid) < uint64(len(a.objects)) {
			return a.objects[uid]
		}
		return nil
	}
	return v
}

func (a *keyedArchive) field(key string) any { return a.resolve(a.root[key]) }
