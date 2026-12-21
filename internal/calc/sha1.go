package calc

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"math/bits"
)

// The SHA-1 hash used by the sha1 builtin.  It follows C calc exactly,
// including the way numbers and other non-byte data are fed to the hash,
// which differs from a plain SHA-1 of their bytes.

const (
	SHA1_CHUNKSIZE   = 1 << 6
	SHA1_CHUNKWORDS  = SHA1_CHUNKSIZE / 4
	SHA1_DIGESTSIZE  = 20
	SHA1_DIGESTWORDS = SHA1_DIGESTSIZE / 4
	SHA1_LOW         = 15
	SHA1_HIGH        = 14
	sha1InfoSize     = 4 * (SHA1_DIGESTWORDS + 3 + SHA1_CHUNKWORDS)
)

// sha1Info is the state of a SHA-1 hash.  data holds the words of the
// current chunk as they lie in memory on a little-endian machine in C calc.
type sha1Info struct {
	digest  [SHA1_DIGESTWORDS]uint32
	countLo uint32
	countHi uint32
	datalen uint32
	data    [SHA1_CHUNKWORDS]uint32
}

// setByte stores a byte of the chunk at an offset.
func (d *sha1Info) setByte(off int, c byte) {
	w := &d.data[off/4]
	sh := uint(off%4) * 8
	*w = *w&^(0xff<<sh) | uint32(c)<<sh
}

func (d *sha1Info) getByte(off int) byte { return byte(d.data[off/4] >> (uint(off%4) * 8)) }

func (d *sha1Info) copyIn(off int, b []byte) {
	for i, c := range b {
		d.setByte(off+i, c)
	}
}

func (d *sha1Info) zeroFrom(off int) {
	for i := off; i < SHA1_CHUNKSIZE; i++ {
		d.setByte(i, 0)
	}
}

// swap reverses the bytes of each word of the chunk.
func (d *sha1Info) swap() {
	for i := range d.data {
		d.data[i] = bits.ReverseBytes32(d.data[i])
	}
}

func (d *sha1Info) count(n uint32) {
	old := d.countLo
	d.countLo += n
	if d.countLo < old {
		d.countHi++
	}
}

func sha1Init(state *Hash) {
	dig := &state.sha1
	dig.digest = [5]uint32{0x67452301, 0xEFCDAB89, 0x98BADCFE, 0x10325476, 0xC3D2E1F0}
	dig.countLo = 0
	dig.countHi = 0
	dig.datalen = 0
}

// sha1Transform runs the compression function.  Like the C code it changes
// W in place.
func sha1Transform(digest *[5]uint32, W *[16]uint32) {
	a, b, c, d, e := digest[0], digest[1], digest[2], digest[3], digest[4]
	for i := 0; i < 80; i++ {
		var w uint32
		if i < 16 {
			w = W[i]
		} else {
			t := W[i&15] ^ W[(i-14)&15] ^ W[(i-8)&15] ^ W[(i-3)&15]
			W[i&15] = bits.RotateLeft32(t, 1)
			w = W[i&15]
		}
		var f, k uint32
		switch {
		case i < 20:
			f, k = d^(b&(c^d)), 0x5A827999
		case i < 40:
			f, k = b^c^d, 0x6ED9EBA1
		case i < 60:
			f, k = (b&c)|(d&(b|c)), 0x8F1BBCDC
		default:
			f, k = b^c^d, 0xCA62C1D6
		}
		t := bits.RotateLeft32(a, 5) + f + e + k + w
		e, d, c, b, a = d, c, bits.RotateLeft32(b, 30), a, t
	}
	digest[0] += a
	digest[1] += b
	digest[2] += c
	digest[3] += d
	digest[4] += e
}

func sha1Update(state *Hash, buffer []byte) {
	dig := &state.sha1
	datalen := int(dig.datalen)
	count := len(buffer)
	dig.count(uint32(count))
	cpylen := SHA1_CHUNKSIZE - datalen
	if cpylen > count {
		dig.copyIn(datalen, buffer)
		dig.datalen = uint32(datalen + count)
		return
	}
	dig.copyIn(datalen, buffer[:cpylen])
	for {
		if state.bytes {
			dig.swap()
		}
		sha1Transform(&dig.digest, &dig.data)
		buffer = buffer[cpylen:]
		count -= cpylen
		if count < SHA1_CHUNKSIZE {
			break
		}
		cpylen = SHA1_CHUNKSIZE
		dig.copyIn(0, buffer[:cpylen])
	}
	if count > 0 {
		dig.copyIn(0, buffer[:count])
	}
	dig.datalen = uint32(count)
}

func sha1Final(state *Hash) {
	dig := &state.sha1
	count := int(dig.datalen)
	dig.zeroFrom(count)
	if state.bytes {
		dig.setByte(count, 0x80)
		dig.swap()
	} else {
		if count%4 != 0 {
			mathError("This should not happen in sha1Final")
		}
		dig.setByte(count+3, 0x80)
	}
	if count >= SHA1_CHUNKSIZE-8 {
		sha1Transform(&dig.digest, &dig.data)
		for i := 0; i < SHA1_HIGH; i++ {
			dig.data[i] = 0
		}
	}
	dig.data[SHA1_HIGH] = dig.countHi<<3 | dig.countLo>>29
	dig.data[SHA1_LOW] = dig.countLo << 3
	sha1Transform(&dig.digest, &dig.data)
	dig.datalen = 0
}

func sha1Chkpt(state *Hash) {
	dig := &state.sha1
	if dig.datalen > 0 {
		dig.zeroFrom(int(dig.datalen))
		if state.bytes {
			dig.swap()
		}
		sha1Transform(&dig.digest, &dig.data)
		dig.count(SHA1_CHUNKSIZE - dig.datalen)
		dig.datalen = 0
	}
}

func sha1Note(special int, state *Hash) {
	dig := &state.sha1
	dig.digest[0] ^= uint32(special)
	for i := 1; i < SHA1_DIGESTWORDS; i++ {
		dig.digest[i] ^= uint32(special) + dig.digest[i-1] + uint32(i)
	}
}

func sha1Type(typ int, state *Hash) {
	if typ == V_NUM || typ == V_COM || typ == V_STR {
		return
	}
	dig := &state.sha1
	dig.digest[0] += uint32(typ)
	for i := 1; i < SHA1_DIGESTWORDS; i++ {
		dig.digest[i] += (uint32(typ) + uint32(i)) ^ dig.digest[i-1]
	}
}

func sha1InitState(state *Hash) {
	state.hashtype = SHA1_HASH_TYPE
	state.bytes = true
	state.update = sha1Update
	state.chkpt = sha1Chkpt
	state.note = sha1Note
	state.typ = sha1Type
	state.final = sha1FinalState
	state.cmp = sha1Cmp
	state.print = sha1Print
	state.base = SHA1_BASE
	state.chunksize = SHA1_CHUNKSIZE
	state.unionsize = sha1InfoSize
	state.sha1 = sha1Info{}
	sha1Init(state)
}

// sha1FinalState finishes the hash and returns the digest as an integer.
func sha1FinalState(state *Hash) zvalue {
	sha1Final(state)
	var b [SHA1_DIGESTSIZE]byte
	for i, w := range state.sha1.digest {
		binary.BigEndian.PutUint32(b[4*i:], w)
	}
	return new(big.Int).SetBytes(b[:])
}

func sha1Cmp(a, b *Hash) int {
	if a == b {
		return 0
	}
	if a == nil || b == nil || a.bytes != b.bytes {
		return 1
	}
	x, y := &a.sha1, &b.sha1
	if x.countLo != y.countLo || x.countHi != y.countHi || x.datalen != y.datalen {
		return 1
	}
	for i := 0; i < int(x.datalen); i++ {
		if x.getByte(i) != y.getByte(i) {
			return 1
		}
	}
	return b2i(x.digest != y.digest)
}

func sha1Print(state *Hash) {
	if conf.calcDebug&CALCDBG_HASH_STATE != 0 {
		d := &state.sha1
		buf := fmt.Sprintf("sha1: 0x%08x%08x%08x%08x%08x data: %d octets",
			d.digest[0], d.digest[1], d.digest[2], d.digest[3], d.digest[4], d.datalen)
		if len(buf) > DEBUG_SIZE-1 {
			buf = buf[:DEBUG_SIZE-1]
		}
		mathStr(buf)
	} else {
		mathStr("sha1 hash state")
	}
}

// sha1StateBytes returns the state as C calc lays out its SHA1_INFO.
func sha1StateBytes(d *sha1Info) []byte {
	b := make([]byte, 0, sha1InfoSize)
	for _, w := range d.digest {
		b = binary.LittleEndian.AppendUint32(b, w)
	}
	b = binary.LittleEndian.AppendUint32(b, d.countLo)
	b = binary.LittleEndian.AppendUint32(b, d.countHi)
	b = binary.LittleEndian.AppendUint32(b, d.datalen)
	for _, w := range d.data {
		b = binary.LittleEndian.AppendUint32(b, w)
	}
	return b
}
