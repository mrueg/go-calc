package calc

var (
	labels     []*Label
	labelnames StringHead
)

func initlabels() {
	labels = nil
	initstr(&labelnames)
}

// clearlabel makes a label undefined and unused.
func clearlabel(lp *Label) { *lp = Label{lOffset: -1, lChain: -1} }

// newlabel returns a label that is neither defined nor used.
func newlabel() *Label { return &Label{lOffset: -1, lChain: -1} }

// userlabel returns the label with a name chosen by the user, nil if there
// are too many of them.
func userlabel(name string) *Label {
	if i := findstr(&labelnames, name); i >= 0 {
		return labels[i]
	}
	if len(labels) >= MAXLABELS {
		scanerror(T_NULL, "Too many labels in use")
		return nil
	}
	lp := newlabel()
	lp.lName = addstr(&labelnames, name)
	labels = append(labels, lp)
	return lp
}

// definelabel defines a user label at the current offset.
func definelabel(name string) {
	lp := userlabel(name)
	if lp == nil {
		return
	}
	if lp.lOffset >= 0 {
		scanerror(T_NULL, "Label \"%s\" is multiply defined", name)
		return
	}
	setlabel(lp)
}

// addlabel adds the address of a user label to the current function.
func addlabel(name string) {
	if lp := userlabel(name); lp != nil {
		uselabel(lp)
	}
}

// checklabels reports user labels that were not defined.
func checklabels() {
	for _, lp := range labels {
		if lp.lOffset < 0 {
			scanerror(T_NULL, "Label \"%s\" was never defined", lp.lName)
		}
	}
}

// setlabel defines a label at the current offset and fixes up the opcodes
// that already refer to it.  These form a chain.
func setlabel(lp *Label) {
	offset := len(curfunc.fOpcodes)
	for fix := lp.lChain; fix >= 0; {
		next := curfunc.fOpcodes[fix]
		curfunc.fOpcodes[fix] = offset
		fix = next
	}
	lp.lChain = -1
	lp.lOffset = offset
	clearopt()
}

// uselabel adds the address of a label to the current function.
func uselabel(lp *Label) {
	if lp.lOffset >= 0 {
		emit(lp.lOffset)
		return
	}
	offset := len(curfunc.fOpcodes)
	emit(lp.lChain)
	lp.lChain = offset
}

// Numeric constants, referred to by index from compiled code.
var (
	consttable []*Number
	constindex = map[string]int{}
)

// initialConstants is the number of constants set up by initconstants.
// C calc does not list them in "show constants".
const initialConstants = 8

func initconstants() {
	for _, q := range []*Number{qzero, qone, qtwo, qten, qnegone, qonehalf, qneghalf, qonesqbase} {
		addqconstant(q)
	}
}

// addnumber returns the index of the constant with the given spelling.
func addnumber(str string) int { return addqconstant(str2q(str)) }

// addqconstant returns the index of a constant, adding it if needed.
func addqconstant(q *Number) int {
	key := q.num.Text(62) + "/" + q.den.Text(62)
	if i, ok := constindex[key]; ok {
		return i
	}
	constindex[key] = len(consttable)
	consttable = append(consttable, q)
	return len(consttable) - 1
}

func constvalue(index int) *Number {
	if index < 0 || index >= len(consttable) {
		mathError("Bad index value for constvalue")
	}
	return consttable[index]
}

// showconstants lists the numeric constants.
func showconstants() {
	count := 0
	for i, q := range consttable {
		if i < initialConstants {
			continue
		}
		if count == 0 {
			printf("\n   Index   Links   Value\n")
		}
		count++
		printf("\n%8d%8d    ", i, 1)
		fitprint(q, 40)
	}
	printf("\n\nNumber = %d\n", count)
}
