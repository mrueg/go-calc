package calc

// Blocks of octets and named blocks.

const NBLOCKCHUNK = 16

// Block is a growable array of octets.  data has length maxsize; the bytes
// past datalen are zero.  A freed named block has nil data.
type Block struct {
	blkchunk int
	maxsize  int
	datalen  int
	data     []byte
}

// Nblock is a named block.
type Nblock struct {
	name    string
	subtype int
	id      int
	blk     *Block
}

var (
	nblocks     []*Nblock
	nblocknames StringHead
)

// resizeData changes the storage of a block to newmax octets, keeping the
// contents and zeroing any new octets.
func (blk *Block) resizeData(newmax int) {
	d := make([]byte, newmax)
	copy(d, blk.data)
	blk.data = d
	blk.maxsize = newmax
}

// blkalloc allocates a block of len octets in units of chunk.
func blkalloc(ln, chunk int) *Block {
	ln = max(ln, 0)
	if chunk <= 0 {
		chunk = BLK_CHUNKSIZE
	}
	maxsize := ((ln + chunk) / chunk) * chunk
	return &Block{blkchunk: chunk, maxsize: maxsize, datalen: ln, data: make([]byte, maxsize)}
}

func blkFree(blk *Block) {}

// blkrealloc changes the length and chunk size of a block.  Negative values
// keep the current ones.
func blkrealloc(blk *Block, newlen, newchunk int) *Block {
	if newlen < 0 {
		newlen = blk.datalen
	}
	if newchunk < 0 {
		newchunk = blk.blkchunk
	} else if newchunk == 0 {
		newchunk = BLK_CHUNKSIZE
	}
	newmax := ((newlen + newchunk) / newchunk) * newchunk
	if newmax != blk.maxsize {
		blk.resizeData(newmax)
	}
	if newlen == 0 {
		clear(blk.data[:min(blk.datalen, blk.maxsize)])
		blk.datalen = 0
		return blk
	}
	if newlen > blk.datalen {
		clear(blk.data[blk.datalen:newlen])
	}
	blk.datalen = newlen
	return blk
}

// blktrunc empties a block and reduces its storage to a single octet.
func blktrunc(blk *Block) {
	blk.blkchunk = 1
	blk.maxsize = 1
	blk.datalen = 0
	blk.data = make([]byte, 1)
}

func blkCopy(blk *Block) *Block {
	n := *blk
	if blk.data != nil {
		n.data = append([]byte(nil), blk.data...)
	}
	return &n
}

// blkCmp reports (as 1 or 0) whether two blocks differ.
func blkCmp(a, b *Block) int {
	if a == b {
		return 0
	}
	if a == nil || b == nil || a.datalen != b.datalen {
		return 1
	}
	return b2i(string(a.data[:a.datalen]) != string(b.data[:b.datalen]))
}

func blkPrint(blk *Block) {
	printf("chunksize = %d, maxsize = %d, datalen = %d\n\t", blk.blkchunk, blk.maxsize, blk.datalen)
	n := min(blk.datalen, 30)
	for _, c := range blk.data[:n] {
		printf("%02x", c)
	}
	if blk.datalen > 30 {
		printf("...")
	}
}

func nblockPrint(nblk *Nblock) {
	blk := nblk.blk
	printf("block %d: %s\n\t", nblk.id, nblk.name)
	if blk.data == nil {
		printf("chunksize = %d, maxsize = %d, datalen = %d\n\t", blk.blkchunk, blk.maxsize, blk.datalen)
		printf("NULL")
	} else {
		blkPrint(blk)
	}
}

// reallocnblock changes the length and chunk size of a named block, which
// gets storage again if it was freed.
func reallocnblock(id, ln, chunk int) *Nblock {
	if id < 0 || id >= len(nblocks) {
		mathError("Bad id in call to reallocnblock")
	}
	blk := nblocks[id].blk
	if ln < 0 {
		ln = blk.datalen
	}
	if chunk < 0 {
		chunk = blk.blkchunk
	} else if chunk == 0 {
		chunk = BLK_CHUNKSIZE
	}
	newsize := (1 + ln/chunk) * chunk
	if blk.data == nil || newsize != blk.maxsize {
		blk.resizeData(newsize)
	}
	clear(blk.data[ln:])
	blk.maxsize = newsize
	blk.datalen = ln
	blk.blkchunk = chunk
	return nblocks[id]
}

// createnblock creates a named block.
func createnblock(name string, ln, chunk int) *Nblock {
	if len(nblocks) == 0 {
		initstr(&nblocknames)
	}
	if findstr(&nblocknames, name) >= 0 {
		mathError("Named block already exists!!!")
	}
	res := &Nblock{name: addstr(&nblocknames, name), subtype: V_NOSUBTYPE, id: len(nblocks), blk: blkalloc(ln, chunk)}
	nblocks = append(nblocks, res)
	return res
}

func findnblockid(name string) int { return findstr(&nblocknames, name) }

// removenblock frees the storage of a named block.
func removenblock(id int) int {
	if id < 0 || id >= len(nblocks) {
		return E_BLKFREE_3
	}
	nblk := nblocks[id]
	if nblk.blk.data == nil {
		return 0
	}
	if nblk.subtype&V_NOREALLOC != 0 {
		return E_BLKFREE_5
	}
	nblk.blk.data = nil
	nblk.blk.maxsize = 0
	nblk.blk.datalen = 0
	return 0
}

// countnblocks returns the number of named blocks with storage.
func countnblocks() int {
	n := 0
	for _, nb := range nblocks {
		if nb.blk.data != nil {
			n++
		}
	}
	return n
}

func shownblocks() {
	if countnblocks() == 0 {
		printf("No unfreed named blocks\n\n")
		return
	}
	printf(" id   name\n")
	printf("----  -----\n")
	for id, nb := range nblocks {
		if nb.blk.data != nil {
			printf("%3d   %s\n", id, nb.name)
		}
	}
	printf("\n")
}

func findnblock(id int) *Nblock {
	if id < 0 || id >= len(nblocks) {
		return nil
	}
	return nblocks[id]
}

// copyrealloc returns a new block with the start of the contents of blk.
func copyrealloc(blk *Block, newlen, newchunk int) *Block {
	oldlen := blk.datalen
	if newlen < 0 {
		newlen = oldlen
	}
	if newchunk < 0 {
		newchunk = blk.blkchunk
	} else if newchunk == 0 {
		newchunk = BLK_CHUNKSIZE
	}
	newblk := blkalloc(newlen, newchunk)
	if newlen > 0 {
		copy(newblk.data, blk.data[:min(oldlen, newlen)])
	}
	return newblk
}
