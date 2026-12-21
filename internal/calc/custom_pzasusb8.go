package calc

// cPzasusb8 prints the numerator of a number as octets, one 32 bit word
// per line, in the little endian order of the C implementation
// (custom/c_pzasusb8.c).
func cPzasusb8(name string, count int, vals []*Value) Value {
	if vals[0].vType != V_NUM {
		mathError("Non-real argument for pzasusb8")
	}
	z := vals[0].vNum().num
	for i := 0; i < zhalves(z); i++ {
		printf("%d:\t", i)
		w := zword(z, i)
		for j := 0; j < 4; j++ {
			printf("%02x", (w>>(8*j))&0xff)
		}
		putchar('\n')
	}
	return Value{vType: V_NULL}
}
