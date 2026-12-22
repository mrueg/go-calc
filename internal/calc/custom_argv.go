package calc

// cArgv prints information about its arguments and returns their count
// (custom/c_argv.c).
func cArgv(name string, vals []*Value) Value {
	for i, v := range vals {
		printf("%sarg[%d]", tern(conf.tabOk, "\t", ""), i)
		printf("\t%-16s", custType2str(v.vType))
		if v.vType != V_FILE {
			printf("\tsize=%d\tsizeof=%d\n", elmCount(v), lsizeof(v))
			continue
		}
		var filelen zvalue
		if getsize(v.vFile(), &filelen) == 0 {
			qprintfd(qzint(filelen), 0)
		} else {
			printf("\tsize=unknown")
		}
		printf("\tsizeof=%d\n", lsizeof(v))
	}
	return numValue(itoq(len(vals)))
}

// custType2str names a value type as the custom functions do.
func custType2str(typ int) string {
	switch typ {
	case V_NULL:
		return "null"
	case V_INT:
		return "int"
	case V_NUM:
		return "rational_value"
	case V_COM:
		return "complex_value"
	case V_ADDR:
		return "address"
	case V_STR:
		return "string"
	case V_MAT:
		return "matrix"
	case V_LIST:
		return "list"
	case V_ASSOC:
		return "assoc"
	case V_OBJ:
		return "object"
	case V_FILE:
		return "file"
	case V_RAND:
		return "rand_state"
	case V_RANDOM:
		return "random_state"
	case V_CONFIG:
		return "config_state"
	case V_HASH:
		return "hash_state"
	case V_BLOCK:
		return "octet_block"
	case V_OCTET:
		return "octet"
	}
	return "unknown"
}
