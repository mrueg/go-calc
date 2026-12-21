package calc

// Associations: hash tables indexed by up to MAXDIM values.  The table
// sizes and the order of the chains follow C calc, because they decide the
// order in which elements are listed.

const (
	MINHASHSIZE     = 31         // minimum size of hash tables
	GROWHASHSIZE    = 50         // amount by which tables grow
	CHAINLENGTH     = 10         // desired number of elements on a chain
	QUICKHASH_BASIS = 0x811c9dc5 // initial value of quick hashes
)

// assocNull is returned for elements that do not exist.
var assocNull Value

// associndex returns the address of the element of an association with
// the given indices.  If it does not exist, it is created if create is set,
// otherwise the address of a null value is returned.
func associndex(ap *Assoc, create bool, dim int, indices []*Value) *Value {
	if dim < 0 {
		mathError("Negative dimension for indexing association")
	}
	var hash uint32 = QUICKHASH_BASIS
	for i := 0; i < dim; i++ {
		hash = hashvalue(indices[i], hash)
	}
	listhead := &ap.aTable[hash%uint32(ap.aSize)]
	for ep := *listhead; ep != nil; ep = ep.eNext {
		if ep.eHash != hash || ep.eDim != dim {
			continue
		}
		if compareindexptrs(ep.eIndices, indices, dim) {
			return &ep.eValue
		}
	}
	if !create {
		assocNull = Value{}
		return &assocNull
	}
	ep := &AssocElem{eDim: dim, eHash: hash, eIndices: make([]Value, dim)}
	for i := 0; i < dim; i++ {
		copyvalue(indices[i], &ep.eIndices[i])
	}
	ep.eNext = *listhead
	*listhead = ep
	ap.aCount++
	resize(ap, ap.aCount/CHAINLENGTH)
	return &ep.eValue
}

// assocsearch looks for the first element in positions i to j-1 that
// accepts vp.
func assocsearch(ap *Assoc, vp *Value, i, j int, index *zvalue) int {
	if i < 0 || j > ap.aCount {
		mathError("This should not happen in assocsearch")
	}
	for ; i < j; i++ {
		ep := elemindex(ap, i)
		if ep == nil {
			mathError("This should not happen in assocsearch")
		}
		if acceptvalue(&ep.eValue, vp) {
			*index = itoz(i)
			return 0
		}
	}
	return 1
}

// assocrsearch looks for the last element in positions i to j-1 that
// accepts vp.
func assocrsearch(ap *Assoc, vp *Value, i, j int, index *zvalue) int {
	if i < 0 || j > ap.aCount {
		mathError("This should not happen in assocsearch")
	}
	for j--; j >= i; j-- {
		ep := elemindex(ap, j)
		if ep == nil {
			mathError("This should not happen in assocsearch")
		}
		if acceptvalue(&ep.eValue, vp) {
			*index = itoz(j)
			return 0
		}
	}
	return 1
}

// elemindex returns the element at a position in the listing order.
func elemindex(ap *Assoc, index int) *AssocElem {
	if index < 0 || index > ap.aCount {
		return nil
	}
	for i := 0; i < ap.aSize; i++ {
		for ep := ap.aTable[i]; ep != nil; ep = ep.eNext {
			if index == 0 {
				return ep
			}
			index--
		}
	}
	return nil
}

// assocfindex returns the value at a position in the listing order, nil
// if there is none.
func assocfindex(ap *Assoc, index int) *Value {
	ep := elemindex(ap, index)
	if ep == nil {
		return nil
	}
	return &ep.eValue
}

// associndices returns the indices of the element at a position as a list.
func associndices(ap *Assoc, index int) *List {
	ep := elemindex(ap, index)
	if ep == nil {
		return nil
	}
	lp := listalloc()
	for i := 0; i < ep.eDim; i++ {
		insertlistlast(lp, &ep.eIndices[i])
	}
	return lp
}

// assoccmp reports whether two associations differ.
func assoccmp(ap1, ap2 *Assoc) bool {
	if ap1 == ap2 {
		return false
	}
	if ap1.aCount != ap2.aCount {
		return true
	}
	size2 := uint32(ap2.aSize)
	for _, ep1 := range ap1.aTable[:ap1.aSize] {
		for ; ep1 != nil; ep1 = ep1.eNext {
			hash := ep1.eHash
			dim := ep1.eDim
			ep2 := ap2.aTable[hash%size2]
			for ; ; ep2 = ep2.eNext {
				if ep2 == nil {
					return true
				}
				if ep2.eHash == hash && ep2.eDim == dim && compareindices(ep1.eIndices, ep2.eIndices, dim) {
					break
				}
			}
			if comparevalue(&ep1.eValue, &ep2.eValue) {
				return true
			}
		}
	}
	return false
}

// assoccopy returns a copy of an association.
func assoccopy(oldap *Assoc) *Assoc {
	ap := assocalloc(oldap.aCount / CHAINLENGTH)
	ap.aCount = oldap.aCount
	for oldhi := 0; oldhi < oldap.aSize; oldhi++ {
		for oldep := oldap.aTable[oldhi]; oldep != nil; oldep = oldep.eNext {
			ep := &AssocElem{eDim: oldep.eDim, eHash: oldep.eHash, eIndices: make([]Value, oldep.eDim)}
			for i := 0; i < ep.eDim; i++ {
				copyvalue(&oldep.eIndices[i], &ep.eIndices[i])
			}
			copyvalue(&oldep.eValue, &ep.eValue)
			listhead := &ap.aTable[ep.eHash%uint32(ap.aSize)]
			ep.eNext = *listhead
			*listhead = ep
		}
	}
	return ap
}

// resize grows the hash table of an association if newsize is large
// enough.
func resize(ap *Assoc, newsize int) {
	if newsize < ap.aSize+GROWHASHSIZE {
		return
	}
	newsize = int(nextPrime(uint64(newsize)))
	newtable := make([]*AssocElem, newsize)
	for i := 0; i < ap.aSize; i++ {
		for ap.aTable[i] != nil {
			ep := ap.aTable[i]
			ap.aTable[i] = ep.eNext
			newlist := &newtable[ep.eHash%uint32(newsize)]
			ep.eNext = *newlist
			*newlist = ep
		}
	}
	ap.aTable = newtable
	ap.aSize = newsize
}

// assocalloc returns a new association with a table of at least initsize
// chains.
func assocalloc(initsize int) *Assoc {
	if initsize < MINHASHSIZE {
		initsize = MINHASHSIZE
	}
	return &Assoc{aSize: initsize, aTable: make([]*AssocElem, initsize)}
}

func assocfree(ap *Assoc) {
	ap.aTable = nil
	ap.aCount = 0
}

// assocprint prints an association with up to maxPrint elements.
func assocprint(ap *Assoc, maxPrint int) {
	plural := tern(ap.aCount == 1, "", "s")
	if maxPrint <= 0 {
		mathFmt("assoc (%d element%s)", ap.aCount, plural)
		return
	}
	mathFmt("\n  assoc (%d element%s):\n", ap.aCount, plural)
	for index := 0; index < maxPrint && index < ap.aCount; index++ {
		ep := elemindex(ap, index)
		if ep == nil {
			continue
		}
		mathStr("  [")
		for i := 0; i < ep.eDim; i++ {
			if i != 0 {
				mathChr(',')
			}
			savemode := mathSetmode(MODE_FRAC)
			printvalue(&ep.eIndices[i], PRINT_SHORT|PRINT_UNAMBIG)
			mathSetmode(savemode)
		}
		mathStr("] = ")
		printvalue(&ep.eValue, PRINT_SHORT|PRINT_UNAMBIG)
		mathChr('\n')
	}
	if maxPrint < ap.aCount {
		mathStr("  ...\n")
	}
}

// compareindices reports whether two sets of indices are the same.
func compareindices(v1, v2 []Value, dim int) bool {
	for i := 0; i < dim; i++ {
		if v1[i].vType != v2[i].vType {
			return false
		}
	}
	for i := 0; i < dim; i++ {
		if comparevalue(&v1[i], &v2[i]) {
			return false
		}
	}
	return true
}

// compareindexptrs is compareindices for indices given by address.
func compareindexptrs(v1 []Value, v2 []*Value, dim int) bool {
	for i := 0; i < dim; i++ {
		if v1[i].vType != v2[i].vType {
			return false
		}
	}
	for i := 0; i < dim; i++ {
		if comparevalue(&v1[i], v2[i]) {
			return false
		}
	}
	return true
}
