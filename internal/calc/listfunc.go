package calc

// insertlistfirst: Insert an element before the first element of a list.
//
// given:
//
//	lp              list to put element onto
//	vp              value to be inserted
func insertlistfirst(lp *List, vp *Value) {
	ep := elemalloc()
	copyvalue(vp, &ep.eValue)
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

// insertlistlast: Insert an element after the last element of a list.
//
// given:
//
//	lp              list to put element onto
//	vp              value to be inserted
func insertlistlast(lp *List, vp *Value) {
	ep := elemalloc()
	copyvalue(vp, &ep.eValue)
	if lp.lCount == 0 {
		lp.lFirst = ep
	} else {
		lp.lLast.eNext = ep
		ep.ePrev = lp.lLast
	}
	lp.lLast = ep
	lp.lCount++
}

// insertlistmiddle: Insert an element into the middle of list at the given index (zero based).
// The specified index will select the new element, so existing elements
// at or beyond the index will be shifted down one position.  It is legal
// to specify an index which is right at the end of the list, in which
// case the element is appended to the list.
//
// given:
//
//	lp              list to put element onto
//	index           element number to insert in front of
//	vp              value to be inserted
func insertlistmiddle(lp *List, index int, vp *Value) {
	if index == 0 {
		insertlistfirst(lp, vp)
		return
	}
	if index == lp.lCount {
		insertlistlast(lp, vp)
		return
	}
	var oldep *ListElem
	oldep = nil
	if index >= 0 && index < lp.lCount {
		oldep = listelement(lp, index)
	}
	if oldep == nil {
		mathError("Index out of bounds for list insertion")
	}
	ep := elemalloc()
	copyvalue(vp, &ep.eValue)
	ep.eNext = oldep
	ep.ePrev = oldep.ePrev
	ep.ePrev.eNext = ep
	oldep.ePrev = ep
	lp.lCache = ep
	lp.lCacheindex = index
	lp.lCount++
}

// removelistfirst: Remove the first element from a list, returning its value.
// Returns the null value if no more elements exist.
//
// given:
//
//	lp              list to have element removed
//	vp              location of the value
func removelistfirst(lp *List, vp *Value) {
	if lp.lCount == 0 {
		vp.vType = V_NULL
		vp.vSubtype = V_NOSUBTYPE
		return
	}
	*vp = lp.lFirst.eValue
	lp.lFirst.eValue.vType = V_NULL
	lp.lFirst.eValue.vSubtype = V_NOSUBTYPE
	removelistelement(lp, lp.lFirst)
}

// removelistlast: Remove the last element from a list, returning its value.
// Returns the null value if no more elements exist.
//
// given:
//
//	lp              list to have element removed
//	vp              location of the value
func removelistlast(lp *List, vp *Value) {
	if lp.lCount == 0 {
		vp.vType = V_NULL
		vp.vSubtype = V_NOSUBTYPE
		return
	}
	*vp = lp.lLast.eValue
	lp.lLast.eValue.vType = V_NULL
	lp.lLast.eValue.vSubtype = V_NOSUBTYPE
	removelistelement(lp, lp.lLast)
}

// removelistmiddle: Remove the element with the given index from a list, returning its value.
//
// given:
//
//	lp              list to have element removed
//	index           list element to be removed
//	vp              location of the value
func removelistmiddle(lp *List, index int, vp *Value) {
	var ep *ListElem
	ep = nil
	if index >= 0 && index < lp.lCount {
		ep = listelement(lp, index)
	}
	if ep == nil {
		mathError("Index out of bounds for list deletion")
	}
	*vp = ep.eValue
	ep.eValue.vType = V_NULL
	ep.eValue.vSubtype = V_NOSUBTYPE
	removelistelement(lp, ep)
}

// removelistelement: Remove an arbitrary element from a list.
// The value contained in the element is freed.
//
// given:
//
//	lp              list header
//	ep              list element to remove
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
	elemfree(ep)
}

func listsegment(lp *List, n1 int, n2 int) *List {
	var i int
	newlp := listalloc()
	if (n1 >= lp.lCount && n2 >= lp.lCount) || (n1 < 0 && n2 < 0) {
		return newlp
	}
	if n1 >= lp.lCount {
		n1 = lp.lCount - 1
	}
	if n2 >= lp.lCount {
		n2 = lp.lCount - 1
	}
	if n1 < 0 {
		n1 = 0
	}
	if n2 < 0 {
		n2 = 0
	}
	ep := lp.lFirst
	if n1 <= n2 {
		i = (n2 - n1) + 1
		for postDec(&n1) > 0 && ep != nil {
			ep = ep.eNext
		}
		for postDec(&i) > 0 && ep != nil {
			insertlistlast(newlp, &ep.eValue)
			ep = ep.eNext
		}
	} else {
		i = (n1 - n2) + 1
		for postDec(&n2) > 0 && ep != nil {
			ep = ep.eNext
		}
		for postDec(&i) > 0 && ep != nil {
			insertlistfirst(newlp, &ep.eValue)
			ep = ep.eNext
		}
	}
	return newlp
}

// listsearch: Search a list for the specified value starting at the specified index.
// Returns 0 and stores the element number (zero based) if the value is
// found, otherwise returns 1.
func listsearch(lp *List, vp *Value, i int, j int, index *zvalue) int {
	if i < 0 || j > lp.lCount {
		mathError("This should not happen in call to listsearch")
	}
	ep := listelement(lp, i)
	for i < j {
		if ep == nil {
			mathError("This should not happen in listsearch")
		}
		if acceptvalue(&ep.eValue, vp) {
			lp.lCache = ep
			lp.lCacheindex = i
			*index = utoz(uint64(i))
			return 0
		}
		ep = ep.eNext
		i++
	}
	return 1
}

// listrsearch: Search a list backwards for the specified value starting at the
// specified index.  Returns 0 and stores i if the value is found at
// index i; otherwise returns 1.
func listrsearch(lp *List, vp *Value, i int, j int, index *zvalue) int {
	if i < 0 || j > lp.lCount {
		mathError("This should not happen in call to listrsearch")
	}
	ep := listelement(lp, preDec(&j))
	for j >= i {
		if ep == nil {
			mathError("This should not happen in listsearch")
		}
		if acceptvalue(&ep.eValue, vp) {
			lp.lCache = ep
			lp.lCacheindex = j
			*index = utoz(uint64(j))
			return 0
		}
		ep = ep.ePrev
		j--
	}
	return 1
}

// listfindex: Index into a list and return the address for the value corresponding
// to that index.  Returns NULL if the element does not exist.
//
// given:
//
//	lp              list to index into
//	index           index of desired element
func listfindex(lp *List, index int) *Value {
	ep := listelement(lp, index)
	if ep == nil {
		return nil
	}
	return &ep.eValue
}

// listelement: Return the element at a specified index number of a list.
// The list is indexed starting at zero, and negative indices
// indicate to index from the end of the list.  This routine finds
// the element by chaining through the list from the closest one
// of the first, last, and cached elements.  Returns NULL if the
// element does not exist.
//
// given:
//
//	lp              list to index into
//	index           index of desired element
func listelement(lp *List, index int) *ListElem {
	var ep *ListElem
	var dist int
	if index < 0 {
		index += lp.lCount
	}
	if index < 0 || index >= lp.lCount {
		return nil
	}
	if index == 0 {
		return lp.lFirst
	}
	if index == 1 {
		return lp.lFirst.eNext
	}
	if index == (lp.lCount - 1) {
		return lp.lLast
	}
	if index == lp.lCacheindex && lp.lCache != nil {
		return lp.lCache
	}
	forward := (index * 2) <= lp.lCount
	if forward {
		dist = index
		ep = lp.lFirst
	} else {
		dist = (lp.lCount - 1) - index
		ep = lp.lLast
	}
	if lp.lCache != nil {
		temp := index - lp.lCacheindex
		if temp >= 0 && temp < dist {
			dist = temp
			ep = lp.lCache
			forward = true
		}
		if temp < 0 && -temp < dist {
			dist = -temp
			ep = lp.lCache
			forward = false
		}
	}
	if forward {
		for postDec(&dist) > 0 {
			ep = ep.eNext
		}
	} else {
		for postDec(&dist) > 0 {
			ep = ep.ePrev
		}
	}
	lp.lCache = ep
	lp.lCacheindex = index
	return ep
}

// listcmp: Compare two lists to see if they are identical.
// Returns true if they are different.
func listcmp(lp1 *List, lp2 *List) bool {
	if lp1 == lp2 {
		return false
	}
	if lp1.lCount != lp2.lCount {
		return true
	}
	e1 := lp1.lFirst
	e2 := lp2.lFirst
	count := lp1.lCount
	for postDec(&count) > 0 {
		if comparevalue(&e1.eValue, &e2.eValue) {
			return true
		}
		e1 = e1.eNext
		e2 = e2.eNext
	}
	return false
}

// listcopy: Copy a list
func listcopy(oldlp *List) *List {
	lp := listalloc()
	oldep := oldlp.lFirst
	for oldep != nil {
		insertlistlast(lp, &oldep.eValue)
		oldep = oldep.eNext
	}
	return lp
}

// listround: Round elements of a list to a specified number of decimal digits
func listround(oldlp *List, v2 *Value, v3 *Value) *List {
	var eq *ListElem
	lp := listalloc()
	oldep := oldlp.lFirst
	lp.lCount = oldlp.lCount
	if oldep != nil {
		ep := elemalloc()
		lp.lFirst = ep
		for {
			roundvalue(&oldep.eValue, v2, v3, &ep.eValue)
			oldep = oldep.eNext
			if oldep == nil {
				break
			}
			eq = elemalloc()
			ep.eNext = eq
			eq.ePrev = ep
			ep = eq
		}
		lp.lLast = ep
	}
	return lp
}

// listbround: Round elements of a list to a specified number of binary digits
func listbround(oldlp *List, v2 *Value, v3 *Value) *List {
	var eq *ListElem
	lp := listalloc()
	oldep := oldlp.lFirst
	lp.lCount = oldlp.lCount
	if oldep != nil {
		ep := elemalloc()
		lp.lFirst = ep
		for {
			broundvalue(&oldep.eValue, v2, v3, &ep.eValue)
			oldep = oldep.eNext
			if oldep == nil {
				break
			}
			eq = elemalloc()
			ep.eNext = eq
			eq.ePrev = ep
			ep = eq
		}
		lp.lLast = ep
	}
	return lp
}

// listappr: Approximate a list by approximating elements by multiples of v2,
// type of rounding determined by v3.
func listappr(oldlp *List, v2 *Value, v3 *Value) *List {
	var eq *ListElem
	lp := listalloc()
	oldep := oldlp.lFirst
	lp.lCount = oldlp.lCount
	if oldep != nil {
		ep := elemalloc()
		lp.lFirst = ep
		for {
			apprvalue(&oldep.eValue, v2, v3, &ep.eValue)
			oldep = oldep.eNext
			if oldep == nil {
				break
			}
			eq = elemalloc()
			ep.eNext = eq
			eq.ePrev = ep
			ep = eq
		}
		lp.lLast = ep
	}
	return lp
}

// listquo: Construct a list whose elements are integer quotients of the elements
// of a specified list by a specified number.
func listquo(oldlp *List, v2 *Value, v3 *Value) *List {
	var eq *ListElem
	lp := listalloc()
	oldep := oldlp.lFirst
	lp.lCount = oldlp.lCount
	if oldep != nil {
		ep := elemalloc()
		lp.lFirst = ep
		for {
			quovalue(&oldep.eValue, v2, v3, &ep.eValue)
			oldep = oldep.eNext
			if oldep == nil {
				break
			}
			eq = elemalloc()
			ep.eNext = eq
			eq.ePrev = ep
			ep = eq
		}
		lp.lLast = ep
	}
	return lp
}

// listmod: Construct a list whose elements are the remainders after integral
// division of the elements of a specified list by a specified number.
func listmod(oldlp *List, v2 *Value, v3 *Value) *List {
	var eq *ListElem
	lp := listalloc()
	oldep := oldlp.lFirst
	lp.lCount = oldlp.lCount
	if oldep != nil {
		ep := elemalloc()
		lp.lFirst = ep
		for {
			modvalue(&oldep.eValue, v2, v3, &ep.eValue)
			oldep = oldep.eNext
			if oldep == nil {
				break
			}
			eq = elemalloc()
			ep.eNext = eq
			eq.ePrev = ep
			ep = eq
		}
		lp.lLast = ep
	}
	return lp
}

func listreverse(lp *List) {
	s := lp.lCount / 2
	e1 := lp.lFirst
	e2 := lp.lLast
	lp.lCache = nil
	for postDec(&s) > 0 {
		tmp := e1.eValue
		e1.eValue = e2.eValue
		e2.eValue = tmp
		e1 = e1.eNext
		e2 = e2.ePrev
	}
}

func listsort(lp *List) {
	var a *ListElem
	var a1 *ListElem
	var b *ListElem
	S := make([]*ListElem, 65)
	ln := make([]int, 65)
	var i int
	var j int
	var k int
	if lp.lCount < 2 {
		return
	}
	lp.lCache = nil
	start := elemalloc()
	next := lp.lFirst
	last := start
	start.eNext = next
	for k = 0; next != nil && k < 64; k++ {
		next.ePrev = last
		last = next
		S[k] = next
		next = next.eNext
		ln[k] = 1
		for k > 0 && (next == nil || ln[k] >= ln[k-1]) {
			j = ln[k]
			b = S[postDec(&k)]
			i = ln[k]
			a = S[k]
			a1 = b.ePrev
			ln[k] = i + j
			if precvalue(&b.eValue, &a.eValue) {
				S[k] = b
				a.ePrev.eNext = b
				b.ePrev = a.ePrev
				j--
				for j > 0 {
					b = b.eNext
					if !precvalue(&b.eValue, &a.eValue) {
						break
					}
					j--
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
				i--
				for i > 0 {
					a = a.eNext
					if precvalue(&b.eValue, &a.eValue) {
						break
					}
					i--
				}
				if i == 0 {
					break
				}
				a.ePrev.eNext = b
				b.ePrev = a.ePrev
				j--
				for j > 0 {
					b = b.eNext
					if !precvalue(&b.eValue, &a.eValue) {
						break
					}
					j--
				}
				if j != 0 {
					b.ePrev.eNext = a
					a.ePrev = b.ePrev
				}
				if !(j != 0) {
					break
				}
			}
			if i == 0 {
				a.eNext = b
				b.ePrev = a
			} else if j == 0 {
				b.eNext = a
				a.ePrev = b
				last = a1
			}
		}
	}
	if k >= 64 {
		mathError("impossible k overflow in listsort!")
	}
	lp.lFirst = start.eNext
	lp.lFirst.ePrev = nil
	lp.lLast = last
	lp.lLast.eNext = nil
	elemfree(start)
}

func listrandperm(lp *List) {
	var ep *ListElem
	s := lp.lCount
	for ep = lp.lLast; s > 1; ep = ep.ePrev {
		i := irand(postDec(&s))
		if i < s {
			eq := listelement(lp, i)
			val := eq.eValue
			eq.eValue = ep.eValue
			ep.eValue = val
		}
	}
}

// elemalloc: Allocate an element for a list.
func elemalloc() *ListElem {
	ep := &ListElem{}
	ep.eNext = nil
	ep.ePrev = nil
	ep.eValue.vType = V_NULL
	ep.eValue.vSubtype = V_NOSUBTYPE
	return ep
}

// elemfree: Free a list element, along with any contained value.
func elemfree(ep *ListElem) {
	if ep.eValue.vType != V_NULL {
		freevalue(&ep.eValue)
	}
}

// listalloc: Allocate a new list header.
func listalloc() *List {
	lp := &List{}
	lp.lFirst = nil
	lp.lLast = nil
	lp.lCache = nil
	lp.lCacheindex = 0
	lp.lCount = 0
	return lp
}

// listfree: Free a list header, along with all of its list elements.
func listfree(lp *List) {
	for postDec(&lp.lCount) > 0 {
		ep := lp.lFirst
		lp.lFirst = ep.eNext
		elemfree(ep)
	}
}

// listprint: Print out a list along with the specified number of its elements.
// The elements are printed out in shortened form.
func listprint(lp *List, maxPrint int) {
	if maxPrint > lp.lCount {
		maxPrint = lp.lCount
	}
	count := 0
	ep := lp.lFirst
	index := lp.lCount
	for postDec(&index) > 0 {
		if ep.eValue.vType != V_NUM || !qiszero(ep.eValue.vNum()) {
			count++
		}
		ep = ep.eNext
	}
	if maxPrint > 0 {
		mathStr("\n")
	}
	mathFmt("list (%d element%s, %d nonzero)", lp.lCount, tern(lp.lCount == 1, "", "s"), count)
	if maxPrint <= 0 {
		return
	}
	mathStr(":\n")
	ep = lp.lFirst
	for index = 0; index < maxPrint; index++ {
		mathFmt("\t[[%d]] = ", index)
		printvalue(&ep.eValue, PRINT_SHORT|PRINT_UNAMBIG)
		mathStr("\n")
		ep = ep.eNext
	}
	if maxPrint < lp.lCount {
		mathStr("  ...\n")
	}
}
