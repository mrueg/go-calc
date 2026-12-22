package calc

import (
	"cmp"
	"slices"
)

// Matrices.  Elements are stored in row-major order in mTable.

// matalloc returns a matrix with room for size elements, all null.
func matalloc(size int) *Matrix {
	return &Matrix{mSize: size, mTable: make([]Value, size)}
}

// matheader returns a new matrix with the dimensions of m and null
// elements, like the C idiom "res = matalloc(m->m_size); *res = *m;".
func matheader(m *Matrix) *Matrix {
	res := matalloc(m.mSize)
	res.mDim = m.mDim
	res.mMin = m.mMin
	res.mMax = m.mMax
	return res
}

// matmap applies f to each element of m, giving a new matrix.
func matmap(m *Matrix, f func(v, res *Value)) *Matrix {
	res := matheader(m)
	for i := range m.mSize {
		f(&m.mTable[i], &res.mTable[i])
	}
	return res
}

// matbounds checks that two matrices can be added and returns the
// dimensions of the result.
func matbounds(m1, m2 *Matrix, op string) *Matrix {
	if m1.mDim != m2.mDim {
		mathError("Incompatible matrix dimensions for %s", op)
	}
	res := matalloc(m1.mSize)
	res.mDim = m1.mDim
	for dim := range m1.mDim {
		min1, max1 := m1.mMin[dim], m1.mMax[dim]
		min2, max2 := m2.mMin[dim], m2.mMax[dim]
		if min1 != 0 && min2 != 0 && min1 != min2 || max1-min1 != max2-min2 {
			mathError("Incompatible matrix bounds for %s", op)
		}
		res.mMin[dim] = cmp.Or(min1, min2)
		res.mMax[dim] = res.mMin[dim] + (max1 - min1)
	}
	return res
}

func matadd(m1, m2 *Matrix) *Matrix {
	res := matbounds(m1, m2, "add")
	for i := range m1.mSize {
		addvalue(&m1.mTable[i], &m2.mTable[i], &res.mTable[i])
	}
	return res
}

func matsub(m1, m2 *Matrix) *Matrix {
	res := matbounds(m1, m2, "sub")
	for i := range m1.mSize {
		subvalue(&m1.mTable[i], &m2.mTable[i], &res.mTable[i])
	}
	return res
}

func matneg(m *Matrix) *Matrix { return matmap(m, negvalue) }

// matmul multiplies two matrices.  0D matrices act as scalars, two 1D
// matrices are multiplied element by element.
func matmul(m1, m2 *Matrix) *Matrix {
	if m1.mDim == 0 {
		res := matheader(m2)
		for i := range m2.mSize {
			mulvalue(&m1.mTable[0], &m2.mTable[i], &res.mTable[i])
		}
		return res
	}
	if m2.mDim == 0 {
		res := matheader(m1)
		for i := range m1.mSize {
			mulvalue(&m1.mTable[i], &m2.mTable[0], &res.mTable[i])
		}
		return res
	}
	if m1.mDim == 1 && m2.mDim == 1 {
		if m1.mMax[0]-m1.mMin[0] != m2.mMax[0]-m2.mMin[0] {
			mathError("Incompatible bounds for 1D * 1D  matmul")
		}
		res := matheader(m1)
		for i := range m1.mSize {
			mulvalue(&m1.mTable[i], &m2.mTable[i], &res.mTable[i])
		}
		return res
	}
	if m1.mDim == 1 && m2.mDim == 2 {
		if m1.mMax[0]-m1.mMin[0] != m2.mMax[0]-m2.mMin[0] {
			mathError("Incompatible bounds for 1D * 2D matmul")
		}
		res := matheader(m2)
		rows := m1.mMax[0] - m1.mMin[0] + 1
		max2 := m2.mMax[1] - m2.mMin[1] + 1
		k := 0
		for i1 := range rows {
			for range max2 {
				mulvalue(&m1.mTable[i1], &m2.mTable[k], &res.mTable[k])
				k++
			}
		}
		return res
	}
	if m1.mDim == 2 && m2.mDim == 1 {
		if m1.mMax[1]-m1.mMin[1] != m2.mMax[0]-m2.mMin[0] {
			mathError("Incompatible bounds for 2D * 1D matmul")
		}
		res := matheader(m1)
		rows := m1.mMax[0] - m1.mMin[0] + 1
		max1 := m1.mMax[1] - m1.mMin[1] + 1
		k := 0
		for range rows {
			for i2 := range max1 {
				mulvalue(&m1.mTable[k], &m2.mTable[i2], &res.mTable[k])
				k++
			}
		}
		return res
	}
	if m1.mDim != 2 || m2.mDim != 2 {
		mathError("Matrix dimensions not compatible for mul")
	}
	if m1.mMax[1]-m1.mMin[1] != m2.mMax[0]-m2.mMin[0] {
		mathError("Incompatible bounds for 2D * 2D matrix mul")
	}
	max1 := m1.mMax[0] - m1.mMin[0] + 1
	max2 := m2.mMax[1] - m2.mMin[1] + 1
	maxindex := m1.mMax[1] - m1.mMin[1] + 1
	res := matalloc(max1 * max2)
	res.mDim = 2
	res.mMin[0], res.mMax[0] = m1.mMin[0], m1.mMax[0]
	res.mMin[1], res.mMax[1] = m2.mMin[1], m2.mMax[1]
	for i1 := range max1 {
		for i2 := range max2 {
			res.mTable[i1*max2+i2] = matrowcol(m1.mTable[i1*maxindex:], m2.mTable[i2:], maxindex, max2)
		}
	}
	return res
}

// matrowcol returns the product of a row, whose n elements follow one
// another, and a column, whose elements are stride apart.
func matrowcol(row, col []Value, n, stride int) Value {
	var sum Value
	for i := range n {
		var tmp1, tmp2 Value
		mulvalue(&row[i], &col[i*stride], &tmp1)
		addvalue(&sum, &tmp1, &tmp2)
		sum = tmp2
	}
	return sum
}

// matsquare squares a matrix.
func matsquare(m *Matrix) *Matrix {
	if m.mDim < 2 {
		return matmap(m, squarevalue)
	}
	if m.mDim != 2 {
		mathError("Matrix dimension exceeds two for square")
	}
	if m.mMax[0]-m.mMin[0] != m.mMax[1]-m.mMin[1] {
		mathError("Squaring non-square matrix")
	}
	n := m.mMax[0] - m.mMin[0] + 1
	res := matalloc(n * n)
	res.mDim = 2
	res.mMin, res.mMax = m.mMin, m.mMax
	for i1 := range n {
		for i2 := range n {
			res.mTable[i1*n+i2] = matrowcol(m.mTable[i1*n:], m.mTable[i2:], n, n)
		}
	}
	return res
}

// matpowi raises a matrix to an integer power.
func matpowi(m *Matrix, q *Number) *Matrix {
	if m.mDim > 2 {
		mathError("Matrix dimension greater than 2 for power")
	}
	if m.mDim == 2 && m.mMax[0]-m.mMin[0] != m.mMax[1]-m.mMin[1] {
		mathError("Raising non-square 2D matrix to a power")
	}
	if qisfrac(q) {
		mathError("Raising matrix to non-integral power")
	}
	if zge31b(q.num) {
		mathError("Raising matrix to very large power")
	}
	power := ztolong(q.num)
	if qisneg(q) {
		power = -power
	}
	switch power {
	case 0:
		return matident(m)
	case 1:
		return matcopy(m)
	case -1:
		return matinv(m)
	case 2:
		return matsquare(m)
	case -2:
		return matsquare(matinv(m))
	case 3:
		return matmul(m, matsquare(m))
	case 4:
		return matsquare(matsquare(m))
	}
	if power < 0 {
		m = matinv(m)
		power = -power
	}
	bit := uint64(TOPFULL)
	for bit&uint64(power) == 0 {
		bit >>= 1
	}
	bit >>= 1
	res := matsquare(m)
	if bit&uint64(power) != 0 {
		res = matmul(res, m)
	}
	for bit >>= 1; bit != 0; bit >>= 1 {
		res = matsquare(res)
		if bit&uint64(power) != 0 {
			res = matmul(res, m)
		}
	}
	return res
}

// matcross returns the cross product of two 3-element vectors.
func matcross(m1, m2 *Matrix) *Matrix {
	res := matalloc(3)
	res.mDim = 1
	res.mMin[0] = 0
	res.mMax[0] = 2
	v1, v2, vr := m1.mTable, m2.mTable, res.mTable
	for i, ix := range [3][2]int{{1, 2}, {2, 0}, {0, 1}} {
		var tmp1, tmp2 Value
		mulvalue(&v1[ix[0]], &v2[ix[1]], &tmp1)
		mulvalue(&v1[ix[1]], &v2[ix[0]], &tmp2)
		subvalue(&tmp1, &tmp2, &vr[i])
	}
	return res
}

// matdot returns the dot product of two vectors.
func matdot(m1, m2 *Matrix) Value {
	var result Value
	mulvalue(&m1.mTable[0], &m2.mTable[0], &result)
	for i := 1; i < m1.mSize; i++ {
		var tmp1, tmp2 Value
		mulvalue(&m1.mTable[i], &m2.mTable[i], &tmp1)
		addvalue(&result, &tmp1, &tmp2)
		result = tmp2
	}
	return result
}

func matscale(m *Matrix, n int) *Matrix {
	if n == 0 {
		return matcopy(m)
	}
	temp := numValue(itoq(n))
	return matmap(m, func(v, r *Value) { scalevalue(v, &temp, r) })
}

func matshift(m *Matrix, n int) *Matrix {
	if n == 0 {
		return matcopy(m)
	}
	temp := numValue(itoq(n))
	return matmap(m, func(v, r *Value) { shiftvalue(v, &temp, false, r) })
}

func matmulval(m *Matrix, vp *Value) *Matrix {
	return matmap(m, func(v, r *Value) { mulvalue(v, vp, r) })
}

func matquoval(m *Matrix, vp, v3 *Value) *Matrix {
	if vp.vType == V_NUM && qiszero(vp.vNum()) {
		mathError("Division by zero")
	}
	return matmap(m, func(v, r *Value) { quovalue(v, vp, v3, r) })
}

func matmodval(m *Matrix, vp, v3 *Value) *Matrix {
	if vp.vType == V_NUM && qiszero(vp.vNum()) {
		mathError("Division by zero")
	}
	return matmap(m, func(v, r *Value) { modvalue(v, vp, v3, r) })
}

// mattrace returns the sum of the diagonal elements of a square matrix,
// or the sum of all elements of a matrix of dimension below 2.
func mattrace(m *Matrix) Value {
	var sum Value
	if m.mDim < 2 {
		matsum(m, &sum)
		return sum
	}
	if m.mDim != 2 {
		return errorValue(E_MATTRACE_2)
	}
	i := m.mMax[0] - m.mMin[0] + 1
	j := m.mMax[1] - m.mMin[1] + 1
	if i != j {
		return errorValue(E_MATTRACE_3)
	}
	copyvalue(&m.mTable[0], &sum)
	for k := 1; k < i; k++ {
		var tmp Value
		addvalue(&sum, &m.mTable[k*(j+1)], &tmp)
		sum = tmp
	}
	return sum
}

// mattrans returns the transpose of a 2D matrix.
func mattrans(m *Matrix) *Matrix {
	if m.mDim < 2 {
		return matcopy(m)
	}
	res := matalloc(m.mSize)
	res.mDim = 2
	res.mMin[0], res.mMax[0] = m.mMin[1], m.mMax[1]
	res.mMin[1], res.mMax[1] = m.mMin[0], m.mMax[0]
	rows := m.mMax[1] - m.mMin[1] + 1
	cols := m.mMax[0] - m.mMin[0] + 1
	k := 0
	for row := range rows {
		for col := range cols {
			copyvalue(&m.mTable[row+col*rows], &res.mTable[k])
			k++
		}
	}
	return res
}

func matconj(m *Matrix) *Matrix { return matmap(m, conjvalue) }

func matround(m *Matrix, v2, v3 *Value) *Matrix {
	return matmap(m, func(v, r *Value) { roundvalue(v, v2, v3, r) })
}

func matbround(m *Matrix, v2, v3 *Value) *Matrix {
	return matmap(m, func(v, r *Value) { broundvalue(v, v2, v3, r) })
}

func matappr(m *Matrix, v2, v3 *Value) *Matrix {
	return matmap(m, func(v, r *Value) { apprvalue(v, v2, v3, r) })
}

func matint(m *Matrix) *Matrix  { return matmap(m, intvalue) }
func matfrac(m *Matrix) *Matrix { return matmap(m, fracvalue) }

// matindex returns the address of an element of a matrix.  Indices beyond
// the dimension of the matrix index into an element that is a matrix.
func matindex(mp *Matrix, create bool, dim int, indices []*Value) *Value {
	if dim < 0 {
		mathError("Negative dimension %d for matrix", dim)
	}
	k := 0
	for {
		if dim < mp.mDim {
			mathError("Indexing a %dd matrix as a %dd matrix", mp.mDim, dim)
		}
		offset := 0
		for i := range mp.mDim {
			ip := indices[k]
			if ip.vType != V_NUM {
				mathError("Non-numeric index for matrix")
			}
			q := ip.vNum()
			if qisfrac(q) {
				mathError("Non-integral index for matrix")
			}
			index := qtoi(q)
			if zge31b(q.num) || index < mp.mMin[i] || index > mp.mMax[i] {
				mathError("Index out of bounds for matrix")
			}
			offset *= mp.mMax[i] - mp.mMin[i] + 1
			offset += index - mp.mMin[i]
			k++
		}
		vp := &mp.mTable[offset]
		dim -= mp.mDim
		if dim == 0 {
			return vp
		}
		if vp.vType != V_MAT {
			mathError("Non-matrix argument for matindex")
		}
		mp = vp.vMat()
	}
}

// matindices returns the indices of the element at a position as a list.
func matindices(mp *Matrix, index int) *List {
	if index < 0 || index >= mp.mSize {
		return nil
	}
	lp := listalloc()
	for j := mp.mDim - 1; j >= 0; j-- {
		d := mp.mMax[j] - mp.mMin[j] + 1
		val := numValue(itoq(index%d + mp.mMin[j]))
		insertlistfirst(lp, &val)
		index /= d
	}
	return lp
}

// matsearch looks for the first element in positions i to j-1 that
// accepts vp.
func matsearch(m *Matrix, vp *Value, i, j int, index *zvalue) int {
	if i < 0 || j > m.mSize {
		mathError("This should not happen in call to matsearch")
	}
	for ; i < j; i++ {
		if acceptvalue(&m.mTable[i], vp) {
			*index = itoz(i)
			return 0
		}
	}
	return 1
}

// matrsearch looks for the last element in positions i to j-1 that
// accepts vp.
func matrsearch(m *Matrix, vp *Value, i, j int, index *zvalue) int {
	if i < 0 || j > m.mSize {
		mathError("This should not happen in call to matrsearch")
	}
	for j--; j >= i; j-- {
		if acceptvalue(&m.mTable[j], vp) {
			*index = itoz(j)
			return 0
		}
	}
	return 1
}

// matfill sets all elements of a matrix to v1, or for a 2D matrix and v2
// not nil, the diagonal elements to v2.
func matfill(m *Matrix, v1, v2 *Value) {
	var temp1, temp2 Value
	copyvalue(v1, &temp1)
	if m.mDim != 2 || v2 == nil {
		for i := range m.mSize {
			copyvalue(&temp1, &m.mTable[i])
		}
		return
	}
	copyvalue(v2, &temp2)
	rows := m.mMax[0] - m.mMin[0] + 1
	cols := m.mMax[1] - m.mMin[1] + 1
	k := 0
	for i := range rows {
		for j := range cols {
			if i == j {
				copyvalue(&temp2, &m.mTable[k])
			} else {
				copyvalue(&temp1, &m.mTable[k])
			}
			k++
		}
	}
}

// setident sets a square matrix to the identity.
func setident(res *Matrix) {
	rows := res.mMax[0] - res.mMin[0] + 1
	k := 0
	for row := range rows {
		for col := range rows {
			if row == col {
				res.mTable[k] = numValue(qone)
			} else {
				res.mTable[k] = numValue(qzero)
			}
			k++
		}
	}
}

// matident returns the identity matrix with the bounds of m.
func matident(m *Matrix) *Matrix {
	if m.mDim != 2 {
		mathError("Matrix dimension must be two for setting to identity")
	}
	if m.mMax[0]-m.mMin[0] != m.mMax[1]-m.mMin[1] {
		mathError("Matrix must be square for setting to identity")
	}
	res := matheader(m)
	setident(res)
	return res
}

// matinv inverts a matrix by Gauss-Jordan elimination.
func matinv(m *Matrix) *Matrix {
	if m.mDim < 2 {
		return matmap(m, invertvalue)
	}
	if m.mDim != 2 {
		mathError("Matrix dimension exceeds two for inverse")
	}
	if m.mMax[0]-m.mMin[0] != m.mMax[1]-m.mMin[1] {
		mathError("Inverting non-square matrix")
	}
	res := matheader(m)
	setident(res)
	rows := m.mMax[0] - m.mMin[0] + 1
	m = matcopy(m)
	for cur := range rows {
		row := cur
		for !testvalue(&m.mTable[row*rows+cur]) {
			row++
			if row >= rows {
				mathError("Matrix is not invertible")
			}
		}
		var mulval Value
		invertvalue(&m.mTable[row*rows+cur], &mulval)
		if row != cur {
			matswaprow(m, row, cur)
			matswaprow(res, row, cur)
		}
		for row = 0; row < rows; row++ {
			val := &m.mTable[row*rows+cur]
			if row == cur || !testvalue(val) {
				continue
			}
			var tmpval Value
			mulvalue(val, &mulval, &tmpval)
			matsubrow(m, row, cur, &tmpval)
			matsubrow(res, row, cur, &tmpval)
		}
	}
	for row := range rows {
		val := &m.mTable[row*(rows+1)]
		if val.vType != V_NUM || !qisone(val.vNum()) {
			var mulval Value
			invertvalue(val, &mulval)
			matmulrow(res, row, &mulval)
		}
	}
	return res
}

// matdet returns the determinant of a square matrix, computed by
// fraction-free elimination.
func matdet(m *Matrix) Value {
	var res Value
	if m.mDim < 2 {
		copyvalue(&m.mTable[0], &res)
		for i := 1; i < m.mSize; i++ {
			var tmp Value
			mulvalue(&res, &m.mTable[i], &tmp)
			res = tmp
		}
		return res
	}
	if m.mDim != 2 {
		return errorValue(E_DET_2)
	}
	if m.mMax[0]-m.mMin[0] != m.mMax[1]-m.mMin[1] {
		return errorValue(E_DET_3)
	}
	neg := false
	m = matcopy(m)
	t := m.mTable
	n := m.mMax[0] - m.mMin[0] + 1
	pivot, div := 0, 0
	for k := n; k > 0; k-- {
		val := pivot
		i := k
		for !testvalue(&t[val]) {
			i--
			if i <= 0 {
				return numValue(qzero)
			}
			val += n
		}
		if i < k {
			for j := 0; j < k; j++ {
				t[pivot+j], t[val+j] = t[val+j], t[pivot+j]
			}
			neg = !neg
		}
		val = pivot
		for i = k - 1; i > 0; i-- {
			val += n
			for j := 1; j < k; j++ {
				vv := &t[val+j]
				var tmp1, tmp2, tmp3 Value
				mulvalue(&t[pivot], vv, &tmp1)
				mulvalue(&t[val], &t[pivot+j], &tmp2)
				subvalue(&tmp1, &tmp2, &tmp3)
				*vv = Value{}
				if k < n {
					divvalue(&tmp3, &t[div], vv)
				} else {
					*vv = tmp3
				}
			}
		}
		div = pivot
		pivot += n + 1
	}
	if neg {
		negvalue(&t[div], &res)
	} else {
		copyvalue(&t[div], &res)
	}
	return res
}

func matswaprow(m *Matrix, r1, r2 int) {
	if r1 == r2 {
		return
	}
	rows := m.mMax[0] - m.mMin[0] + 1
	for i := range rows {
		m.mTable[r1*rows+i], m.mTable[r2*rows+i] = m.mTable[r2*rows+i], m.mTable[r1*rows+i]
	}
}

// matsubrow subtracts mulval times row baserow from row oprow.
func matsubrow(m *Matrix, oprow, baserow int, mulval *Value) {
	entries := m.mMax[0] - m.mMin[0] + 1
	for i := range entries {
		vop := &m.mTable[oprow*entries+i]
		var tmp1, tmp2 Value
		mulvalue(&m.mTable[baserow*entries+i], mulval, &tmp1)
		subvalue(vop, &tmp1, &tmp2)
		*vop = tmp2
	}
}

func matmulrow(m *Matrix, row int, mulval *Value) {
	rows := m.mMax[0] - m.mMin[0] + 1
	for i := range rows {
		val := &m.mTable[row*rows+i]
		var tmp Value
		mulvalue(val, mulval, &tmp)
		*val = tmp
	}
}

// matcopy returns a copy of a matrix.
func matcopy(m *Matrix) *Matrix { return matmap(m, copyvalue) }

// mattest reports whether a matrix has a nonzero element.
func mattest(m *Matrix) bool {
	for i := range m.mTable {
		if testvalue(&m.mTable[i]) {
			return true
		}
	}
	return false
}

// matsum returns the sum of the elements of a matrix.
func matsum(m *Matrix, vres *Value) {
	var sum Value
	copyvalue(&m.mTable[0], &sum)
	for i := 1; i < m.mSize; i++ {
		var tmp Value
		addvalue(&sum, &m.mTable[i], &tmp)
		sum = tmp
	}
	*vres = sum
}

// matcmp reports whether two matrices differ.
func matcmp(m1, m2 *Matrix) bool {
	if m1 == m2 {
		return false
	}
	if m1.mDim != m2.mDim || m1.mSize != m2.mSize {
		return true
	}
	for i := range m1.mDim {
		if m1.mMax[i]-m1.mMin[i] != m2.mMax[i]-m2.mMin[i] {
			return true
		}
	}
	for i := range m1.mSize {
		if comparevalue(&m1.mTable[i], &m2.mTable[i]) {
			return true
		}
	}
	return false
}

func matreverse(m *Matrix) { slices.Reverse(m.mTable) }

// matsort sorts the elements of a matrix with the same merge sort as C
// calc, so that equal elements end up in the same order and a user function
// precedes sees the same comparisons.  S and ln hold the start and the length
// of each sorted run.
func matsort(m *Matrix) {
	const LONG_BITS = 64
	if m.mSize <= 0 {
		mathError("Invalid matrix size for matsort")
	}
	t := m.mTable
	buf := make([]Value, 0, m.mSize)
	var S, ln [LONG_BITS]int
	next, k := 0, 0
	for ; next < m.mSize && k < LONG_BITS; k++ {
		S[k] = next
		ln[k] = 1
		next++
		for k > 0 && (next == m.mSize || ln[k] >= ln[k-1]) {
			// Merge the last run, t[b:bEnd], into the one before it,
			// t[a:aEnd].
			b, bEnd := S[k], S[k]+ln[k]
			k--
			a, aEnd := S[k], S[k]+ln[k]
			ln[k] += ln[k+1]
			buf = buf[:0]
			fromB := precvalue(&t[b], &t[a])
			for a < aEnd && b < bEnd {
				if fromB {
					buf = append(buf, t[b])
					b++
				} else {
					buf = append(buf, t[a])
					a++
				}
				if a < aEnd && b < bEnd {
					fromB = precvalue(&t[b], &t[a])
				}
			}
			// What is left of the second run is in place already.
			buf = append(buf, t[a:aEnd]...)
			copy(t[S[k]:], buf)
		}
	}
	if k >= LONG_BITS {
		mathError("impossible k overflow in matsort!")
	}
}

// matrandperm permutes the elements of a matrix randomly.
func matrandperm(m *Matrix) {
	t := m.mTable
	for v, s := 0, m.mSize; s > 1; v, s = v+1, s-1 {
		if i := irand(s); i > 0 {
			t[v], t[v+i] = t[v+i], t[v]
		}
	}
}

// matisident reports whether a matrix is an identity matrix.
func matisident(m *Matrix) bool {
	stride := 1 // distance of the elements that must be 1
	switch m.mDim {
	case 0, 1:
	case 2:
		if m.mMax[0]-m.mMin[0] != m.mMax[1]-m.mMin[1] {
			return false
		}
		stride = m.mMax[1] - m.mMin[1] + 2
	default:
		return false
	}
	for k := range m.mTable {
		v := &m.mTable[k]
		if v.vType != V_NUM {
			return false
		}
		if k%stride == 0 {
			if !qisone(v.vNum()) {
				return false
			}
		} else if !qiszero(v.vNum()) {
			return false
		}
	}
	return true
}

// matprint prints a matrix with up to maxPrint elements.
func matprint(m *Matrix, maxPrint int) {
	var sizes [MAXDIM]int
	dim := m.mDim
	fullsize := 1
	for i := dim - 1; i >= 0; i-- {
		sizes[i] = fullsize
		fullsize *= m.mMax[i] - m.mMin[i] + 1
	}
	if maxPrint > 0 && dim > 0 {
		mathStr("\n")
	}
	mathStr("mat [")
	sep := ""
	for i := range dim {
		if m.mMin[i] != 0 {
			mathFmt("%s%d:%d", sep, m.mMin[i], m.mMax[i])
		} else {
			mathFmt("%s%d", sep, m.mMax[i]+1)
		}
		sep = ","
	}
	count := 0
	for i := range m.mTable {
		vp := &m.mTable[i]
		if vp.vType != V_NUM || !qiszero(vp.vNum()) {
			count++
		}
	}
	mathFmt("] (%d element%s, %d nonzero)", fullsize, pluralSuffix(fullsize), count)
	if maxPrint <= 0 {
		return
	}
	mathStr(":\n")
	for index := range min(maxPrint, fullsize) {
		mathStr("  [")
		j := index
		sep = ""
		for i := range dim {
			mathFmt("%s%d", sep, m.mMin[i]+j/sizes[i])
			j %= sizes[i]
			sep = ","
		}
		mathStr("] = ")
		printvalue(&m.mTable[index], PRINT_SHORT|PRINT_UNAMBIG)
		mathStr("\n")
	}
	if maxPrint < fullsize {
		mathStr("  ...\n")
	}
}
