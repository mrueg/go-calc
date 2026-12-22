package calc

// cSysinfo returns, or lists, calc build values (custom/c_sysinfo.c).
func cSysinfo(name string, vals []*Value) Value {
	switch {
	case len(vals) == 0:
		sysinfoNameMeaning()
	case vals[0].vType == V_NUM:
		q := vals[0].vNum()
		if qisneg(q) || qisfrac(q) || zge31b(q.num) {
			mathError("sysinfo: arg must be string, 0, 1 or 2")
		}
		switch z1tol(q.num) {
		case 0:
			sysinfoNameMeaning()
		case 1:
			sysinfoNameValue()
		case 2:
			sysinfoMeaningValue()
		default:
			mathError("sysinfo: arg must be string, 0, 1 or 2")
		}
	case vals[0].vType == V_STR:
		buf := stringtoupper(makestring(vals[0].vStr().text())).text()
		for _, p := range sysInfo {
			if p.name != buf {
				continue
			}
			if p.isStr {
				return strValue(makenewstring(p.str))
			}
			return numValue(utoq(p.nmbr))
		}
	default:
		mathError("sysinfo: arg must be string, 0, 1 or 2")
	}
	return Value{}
}

func sysinfoTab() string { return tern(conf.tabOk, "\t", "") }

func sysinfoNameMeaning() {
	for _, p := range sysInfo {
		printf("%s%-23s\t%s\n", sysinfoTab(), p.name, p.meaning)
	}
}

func sysinfoNameValue() {
	for _, p := range sysInfo {
		if p.isStr {
			printf("%s%-23s\t\"%s\"\n", sysinfoTab(), p.name, p.str)
		} else {
			printf("%s%-23s\t%-8d\t(0x%x)\n", sysinfoTab(), p.name, p.nmbr, p.nmbr)
		}
	}
}

func sysinfoMeaningValue() {
	for _, p := range sysInfo {
		m := p.meaning
		if len(m) > 36 {
			m = m[:36]
		}
		if p.isStr {
			printf("%s%-36s\t\"%s\"\n", sysinfoTab(), m, p.str)
		} else {
			printf("%s%-36s\t%-8d\t(0x%x)\n", sysinfoTab(), m, p.nmbr, p.nmbr)
		}
	}
}
