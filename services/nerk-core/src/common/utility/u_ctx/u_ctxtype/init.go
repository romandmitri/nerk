package u_ctxtype

func RegisterEntry(ei EntryInfo) {
	entryInfoMap[ei.Entry] = ei
}
