package calc

// evp evaluates a polynomial given by its list of coefficients.
func evp(cp *ListElem, x *ListElem, vres *Value) bool {
	var tmp1 Value
	var tmp2 Value
	s := false
	for cp != nil {
		if s {
			mulvalue(vres, &x.eValue, &tmp1)
			freevalue(vres)
			*vres = tmp1
		}
		v := cp.eValue
		if v.vType == V_LIST {
			if evalpoly(v.vList(), x.eNext, &tmp1) {
				if s {
					addvalue(&tmp1, vres, &tmp2)
					freevalue(&tmp1)
					freevalue(vres)
					*vres = tmp2
				} else {
					s = true
					*vres = tmp1
				}
			}
		} else {
			if s {
				addvalue(&v, vres, &tmp1)
				freevalue(vres)
				*vres = tmp1
			} else {
				s = true
				copyvalue(&v, vres)
			}
		}
		cp = cp.ePrev
	}
	return s
}

func evalpoly(clist *List, x *ListElem, vres *Value) bool {
	cp := clist.lFirst
	if cp == nil {
		return false
	}
	if x == nil {
		v := cp.eValue
		if v.vType == V_LIST {
			return evalpoly(v.vList(), x.eNext, vres)
		}
		copyvalue(&v, vres)
		return true
	}
	return evp(clist.lLast, x, vres)
}

func insertitems(lp1 *List, lp2 *List) {
	var ep *ListElem
	for ep = lp2.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType == V_LIST {
			insertitems(lp1, ep.eValue.vList())
		} else {
			insertlistlast(lp1, &ep.eValue)
		}
	}
}

func countlistitems(lp *List) int {
	var ep *ListElem
	n := 0
	for ep = lp.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType == V_LIST {
			n += countlistitems(ep.eValue.vList())
		} else {
			n++
		}
	}
	return n
}

func addlistitems(lp *List, vres *Value) {
	// The sum is kept in a value of its own: addvalue may keep the
	// address of its first argument, and passing vres would make every
	// caller's result escape to the heap, not only list sums.
	acc := new(Value)
	*acc = *vres
	defer func() { *vres = *acc }()
	var tmp Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		addvalue(acc, &ep.eValue, &tmp)
		freevalue(acc)
		*acc = tmp
		if acc.vType < 0 {
			return
		}
	}
}

func addlistinv(lp *List, vres *Value) {
	var ep *ListElem
	var tmp1 Value
	var tmp2 Value
	for ep = lp.lFirst; ep != nil; ep = ep.eNext {
		if ep.eValue.vType == V_LIST {
			addlistinv(ep.eValue.vList(), vres)
		} else {
			invertvalue(&ep.eValue, &tmp1)
			addvalue(vres, &tmp1, &tmp2)
			freevalue(&tmp1)
			freevalue(vres)
			*vres = tmp2
		}
		if vres.vType < 0 {
			return
		}
	}
}
