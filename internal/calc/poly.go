package calc

// evp evaluates a polynomial by Horner's rule.  cp is its last coefficient;
// x holds the argument, which is followed by those for coefficients that are
// themselves polynomials.  It returns false if there is no coefficient.
func evp(cp, x *ListElem, vres *Value) bool {
	var tmp Value
	started := false
	for ; cp != nil; cp = cp.ePrev {
		if started {
			mulvalue(vres, &x.eValue, &tmp)
			freevalue(vres)
			*vres = tmp
		}
		v := cp.eValue
		nested := v.vType == V_LIST
		if nested {
			var sub Value
			if !evalpoly(v.vList(), x.eNext, &sub) {
				continue
			}
			v = sub
		}
		if !started {
			started = true
			copyvalue(&v, vres)
			continue
		}
		addvalue(&v, vres, &tmp)
		if nested {
			freevalue(&v)
		}
		freevalue(vres)
		*vres = tmp
	}
	return started
}

// evalpoly evaluates the polynomial with the coefficients in clist for the
// arguments starting at x.  Missing arguments are taken to be zero.  It
// returns false if there is no coefficient.
func evalpoly(clist *List, x *ListElem, vres *Value) bool {
	if clist.lFirst == nil {
		return false
	}
	if x != nil {
		return evp(clist.lLast, x, vres)
	}
	v := clist.lFirst.eValue
	if v.vType == V_LIST {
		return evalpoly(v.vList(), nil, vres)
	}
	copyvalue(&v, vres)
	return true
}

// insertitems appends the items of lp2 and of all lists within it to lp1.
func insertitems(lp1, lp2 *List) {
	for ep := lp2.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType == V_LIST {
			insertitems(lp1, ep.eValue.vList())
		} else {
			insertlistlast(lp1, &ep.eValue)
		}
	}
}

// countlistitems counts the items of a list and of all lists within it.
func countlistitems(lp *List) int {
	n := 0
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType == V_LIST {
			n += countlistitems(ep.eValue.vList())
		} else {
			n++
		}
	}
	return n
}

// addlistitems adds the items of a list to vres.
func addlistitems(lp *List, vres *Value) {
	// The sum is kept in a value of its own: addvalue may keep the
	// address of its first argument, and passing vres would make every
	// caller's result escape to the heap, not only list sums.
	acc := new(Value)
	*acc = *vres
	var tmp Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		addvalue(acc, &ep.eValue, &tmp)
		freevalue(acc)
		*acc = tmp
		if acc.vType < 0 {
			break
		}
	}
	*vres = *acc
}

// addlistinv adds the inverses of the items of a list and of all lists
// within it to vres.
func addlistinv(lp *List, vres *Value) {
	var inv, sum Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType == V_LIST {
			addlistinv(ep.eValue.vList(), vres)
		} else {
			invertvalue(&ep.eValue, &inv)
			addvalue(vres, &inv, &sum)
			freevalue(&inv)
			freevalue(vres)
			*vres = sum
		}
		if vres.vType < 0 {
			return
		}
	}
}
