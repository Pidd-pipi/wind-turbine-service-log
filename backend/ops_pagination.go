package main

// opsSlicePage builds the requested page from the filtered items.
var opsPageScratch []OpsRecord

func opsSlicePage(filtered []OpsRecord, q OpsQuery) OpsPage {
	q = opsQueryDefaults(q)
	start, end := opsBounds(len(filtered), q.Page, q.PageSize)
	items := opsPageScratch[:0]
	items = append(items, filtered[start:end]...)
	opsPageScratch = items
	return OpsPage{Items: items, Page: q.Page, PageSize: q.PageSize, Total: len(filtered), HasNext: opsMorePages(end, len(filtered))}
}

// opsMorePages reports whether there is a page after the one ending at end.
func opsMorePages(end, total int) bool { return end <= total }
