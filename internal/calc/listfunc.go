package calc

// Lists: doubly linked lists of values.  The element found last by its index
// is cached, so that stepping through a list by index is fast.

// insertlistfirst inserts an element before the first element of a list.
func insertlistfirst(lp *List, vp *Value) {
	ep := newelem(vp)
	if lp.lCount == 0 {
		lp.lLast = ep
	} else {
		lp.lCacheindex++
		lp.lFirst.ePrev = ep
		ep.eNext = lp.lFirst
	}
	lp.lFirst = ep
	lp.lCount++
}

// insertlistlast inserts an element after the last element of a list.
func insertlistlast(lp *List, vp *Value) {
	ep := newelem(vp)
	if lp.lCount == 0 {
		lp.lFirst = ep
	} else {
		lp.lLast.eNext = ep
		ep.ePrev = lp.lLast
	}
	lp.lLast = ep
	lp.lCount++
}

// insertlistmiddle inserts an element at a zero based index of a list, so
// that the elements from there on move up by one.  An index equal to the
// length of the list appends the element.
func insertlistmiddle(lp *List, index int, vp *Value) {
	switch {
	case index == 0:
		insertlistfirst(lp, vp)
		return
	case index == lp.lCount:
		insertlistlast(lp, vp)
		return
	case index < 0 || index > lp.lCount:
		mathError("Index out of bounds for list insertion")
	}
	oldep := listelement(lp, index)
	ep := newelem(vp)
	ep.eNext = oldep
	ep.ePrev = oldep.ePrev
	ep.ePrev.eNext = ep
	oldep.ePrev = ep
	lp.lCache = ep
	lp.lCacheindex = index
	lp.lCount++
}

// newelem returns a list element with a copy of a value.
func newelem(vp *Value) *ListElem {
	ep := &ListElem{}
	copyvalue(vp, &ep.eValue)
	return ep
}

// removelistfirst removes the first element of a list and stores its value
// in vp, the null value if the list is empty.
func removelistfirst(lp *List, vp *Value) {
	if lp.lCount == 0 {
		*vp = Value{}
		return
	}
	*vp = lp.lFirst.eValue
	removelistelement(lp, lp.lFirst)
}

// removelistlast removes the last element of a list and stores its value in
// vp, the null value if the list is empty.
func removelistlast(lp *List, vp *Value) {
	if lp.lCount == 0 {
		*vp = Value{}
		return
	}
	*vp = lp.lLast.eValue
	removelistelement(lp, lp.lLast)
}

// removelistmiddle removes the element with the given index from a list and
// stores its value in vp.
func removelistmiddle(lp *List, index int, vp *Value) {
	if index < 0 || index >= lp.lCount {
		mathError("Index out of bounds for list deletion")
	}
	ep := listelement(lp, index)
	*vp = ep.eValue
	removelistelement(lp, ep)
}

// removelistelement unlinks an element from a list and clears its value.
func removelistelement(lp *List, ep *ListElem) {
	if ep == lp.lCache || (ep != lp.lFirst && ep != lp.lLast) {
		lp.lCache = nil
	}
	if ep.eNext != nil {
		ep.eNext.ePrev = ep.ePrev
	}
	if ep.ePrev != nil {
		ep.ePrev.eNext = ep.eNext
	}
	if ep == lp.lFirst {
		lp.lFirst = ep.eNext
		lp.lCacheindex--
	}
	if ep == lp.lLast {
		lp.lLast = ep.ePrev
	}
	lp.lCount--
	ep.eValue = Value{}
}

// listsegment returns a new list of the elements n1 to n2, reversed if
// n1 > n2.  Indexes beyond the ends select the first or last element, but the
// result is empty if both are beyond the same end.
func listsegment(lp *List, n1, n2 int) *List {
	newlp := &List{}
	last := lp.lCount - 1
	if (n1 > last && n2 > last) || (n1 < 0 && n2 < 0) {
		return newlp
	}
	insert := insertlistlast
	if n1 > n2 {
		insert = insertlistfirst
		n1, n2 = n2, n1
	}
	n1, n2 = max(n1, 0), min(n2, last)
	ep := lp.lFirst
	for range n1 {
		ep = ep.eNext
	}
	for range n2 - n1 + 1 {
		insert(newlp, &ep.eValue)
		ep = ep.eNext
	}
	return newlp
}

// listsearch looks for the first element with an index from i to j-1 that
// accepts vp.  It returns 0 and stores the index if there is one, otherwise 1.
func listsearch(lp *List, vp *Value, i, j int, index *zvalue) int {
	if i < 0 || j > lp.lCount {
		mathError("This should not happen in call to listsearch")
	}
	for ep := listelement(lp, i); i < j; i++ {
		if ep == nil {
			mathError("This should not happen in listsearch")
		}
		if acceptvalue(&ep.eValue, vp) {
			lp.lCache = ep
			lp.lCacheindex = i
			*index = itoz(i)
			return 0
		}
		ep = ep.eNext
	}
	return 1
}

// listrsearch looks for the last element with an index from i to j-1 that
// accepts vp.  It returns 0 and stores the index if there is one, otherwise 1.
func listrsearch(lp *List, vp *Value, i, j int, index *zvalue) int {
	if i < 0 || j > lp.lCount {
		mathError("This should not happen in call to listrsearch")
	}
	j--
	for ep := listelement(lp, j); j >= i; j-- {
		if ep == nil {
			mathError("This should not happen in listsearch")
		}
		if acceptvalue(&ep.eValue, vp) {
			lp.lCache = ep
			lp.lCacheindex = j
			*index = itoz(j)
			return 0
		}
		ep = ep.ePrev
	}
	return 1
}

// listfindex returns the address of the value at an index of a list, or nil
// if there is no such element.
func listfindex(lp *List, index int) *Value {
	ep := listelement(lp, index)
	if ep == nil {
		return nil
	}
	return &ep.eValue
}

// listelement returns the element at a zero based index of a list, or nil if
// there is none.  A negative index counts from the end of the list.  The
// element is found by walking from the closest one of the first, last and
// cached elements.
func listelement(lp *List, index int) *ListElem {
	if index < 0 {
		index += lp.lCount
	}
	switch {
	case index < 0 || index >= lp.lCount:
		return nil
	case index == 0:
		return lp.lFirst
	case index == 1:
		return lp.lFirst.eNext
	case index == lp.lCount-1:
		return lp.lLast
	case index == lp.lCacheindex && lp.lCache != nil:
		return lp.lCache
	}
	// dist is the number of steps from ep, negative if they go backwards.
	ep, dist := lp.lFirst, index
	if index*2 > lp.lCount {
		ep, dist = lp.lLast, index-(lp.lCount-1)
	}
	if d := index - lp.lCacheindex; lp.lCache != nil && max(d, -d) < max(dist, -dist) {
		ep, dist = lp.lCache, d
	}
	for ; dist > 0; dist-- {
		ep = ep.eNext
	}
	for ; dist < 0; dist++ {
		ep = ep.ePrev
	}
	lp.lCache = ep
	lp.lCacheindex = index
	return ep
}

// listcmp reports whether two lists differ.
func listcmp(lp1, lp2 *List) bool {
	if lp1 == lp2 {
		return false
	}
	if lp1.lCount != lp2.lCount {
		return true
	}
	e1, e2 := lp1.lFirst, lp2.lFirst
	for e1 != nil && e2 != nil {
		if comparevalue(&e1.eValue, &e2.eValue) {
			return true
		}
		e1, e2 = e1.eNext, e2.eNext
	}
	return false
}

func listcopy(oldlp *List) *List {
	return listmap(oldlp, copyvalue)
}

// listmap returns a new list whose elements are f applied to those of
// oldlp; f writes its result to res.
func listmap(oldlp *List, f func(v, res *Value)) *List {
	lp := &List{}
	for oldep := oldlp.lFirst; oldep != nil; oldep = oldep.eNext {
		ep := &ListElem{ePrev: lp.lLast}
		f(&oldep.eValue, &ep.eValue)
		if lp.lLast == nil {
			lp.lFirst = ep
		} else {
			lp.lLast.eNext = ep
		}
		lp.lLast = ep
		lp.lCount++
	}
	return lp
}

func listround(oldlp *List, v2, v3 *Value) *List {
	return listmap(oldlp, func(v, res *Value) { roundvalue(v, v2, v3, res) })
}

func listbround(oldlp *List, v2, v3 *Value) *List {
	return listmap(oldlp, func(v, res *Value) { broundvalue(v, v2, v3, res) })
}

func listappr(oldlp *List, v2, v3 *Value) *List {
	return listmap(oldlp, func(v, res *Value) { apprvalue(v, v2, v3, res) })
}

func listquo(oldlp *List, v2, v3 *Value) *List {
	return listmap(oldlp, func(v, res *Value) { quovalue(v, v2, v3, res) })
}

func listmod(oldlp *List, v2, v3 *Value) *List {
	return listmap(oldlp, func(v, res *Value) { modvalue(v, v2, v3, res) })
}

// listreverse reverses a list in place.
func listreverse(lp *List) {
	lp.lCache = nil
	e1, e2 := lp.lFirst, lp.lLast
	for range lp.lCount / 2 {
		e1.eValue, e2.eValue = e2.eValue, e1.eValue
		e1, e2 = e1.eNext, e2.ePrev
	}
}

// listsort sorts a list in place with the same merge sort as C calc.  The
// comparisons may call the user function precedes, which can see their
// order.  S and ln hold the first element and the length of each sorted run.
func listsort(lp *List) {
	const LONG_BITS = 64
	if lp.lCount < 2 {
		return
	}
	lp.lCache = nil
	var S [LONG_BITS + 1]*ListElem
	var ln [LONG_BITS + 1]int
	next := lp.lFirst
	start := &ListElem{eNext: next}
	last := start
	k := 0
	for ; next != nil && k < LONG_BITS; k++ {
		next.ePrev = last
		last = next
		S[k] = next
		next = next.eNext
		ln[k] = 1
		for k > 0 && (next == nil || ln[k] >= ln[k-1]) {
			// Merge the last run, of j elements from b on, into the one
			// before it, of i elements from a on.
			j, b := ln[k], S[k]
			k--
			i, a := ln[k], S[k]
			a1 := b.ePrev
			ln[k] = i + j
			if precvalue(&b.eValue, &a.eValue) {
				S[k] = b
				a.ePrev.eNext = b
				b.ePrev = a.ePrev
				for j--; j > 0; j-- {
					b = b.eNext
					if !precvalue(&b.eValue, &a.eValue) {
						break
					}
				}
				if j == 0 {
					b.eNext = a
					a.ePrev = b
					last = a1
					continue
				}
				b.ePrev.eNext = a
				a.ePrev = b.ePrev
			}
			for {
				for i--; i > 0; i-- {
					a = a.eNext
					if precvalue(&b.eValue, &a.eValue) {
						break
					}
				}
				if i == 0 {
					a.eNext = b
					b.ePrev = a
					break
				}
				a.ePrev.eNext = b
				b.ePrev = a.ePrev
				for j--; j > 0; j-- {
					b = b.eNext
					if !precvalue(&b.eValue, &a.eValue) {
						break
					}
				}
				if j == 0 {
					b.eNext = a
					a.ePrev = b
					last = a1
					break
				}
				b.ePrev.eNext = a
				a.ePrev = b.ePrev
			}
		}
	}
	if k >= LONG_BITS {
		mathError("impossible k overflow in listsort!")
	}
	lp.lFirst = start.eNext
	lp.lFirst.ePrev = nil
	lp.lLast = last
	lp.lLast.eNext = nil
}

// listrandperm permutes the elements of a list randomly.
func listrandperm(lp *List) {
	ep := lp.lLast
	for s := lp.lCount; s > 1; s-- {
		if i := irand(s); i < s-1 {
			eq := listelement(lp, i)
			eq.eValue, ep.eValue = ep.eValue, eq.eValue
		}
		ep = ep.ePrev
	}
}

// listalloc returns a new empty list.
func listalloc() *List { return &List{} }

// listprint prints a list with up to maxPrint of its elements.
func listprint(lp *List, maxPrint int) {
	count := 0
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType != V_NUM || !qiszero(ep.eValue.vNum()) {
			count++
		}
	}
	if maxPrint > 0 && lp.lCount > 0 {
		mathStr("\n")
	}
	mathFmt("list (%d element%s, %d nonzero)", lp.lCount, pluralSuffix(lp.lCount), count)
	if maxPrint <= 0 || lp.lCount == 0 {
		return
	}
	mathStr(":\n")
	ep := lp.lFirst
	for index := range min(maxPrint, lp.lCount) {
		mathFmt("\t[[%d]] = ", index)
		printvalue(&ep.eValue, PRINT_SHORT|PRINT_UNAMBIG)
		mathStr("\n")
		ep = ep.eNext
	}
	if maxPrint < lp.lCount {
		mathStr("  ...\n")
	}
}

// pluralSuffix returns the ending of a noun that follows a count.
func pluralSuffix(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}
