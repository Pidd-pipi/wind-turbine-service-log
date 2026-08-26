package main

// opsSlicePage builds the requested page from the filtered items. The returned
// slice is freshly allocated, so later searches or pages can never mutate a
// page that was already handed back to a caller.
func opsSlicePage(filtered []OpsRecord, q OpsQuery) OpsPage {
	q = opsQueryDefaults(q)
	start, end := opsBounds(len(filtered), q.Page, q.PageSize)
	items := make([]OpsRecord, end-start)
	copy(items, filtered[start:end])
	return OpsPage{Items: items, Page: q.Page, PageSize: q.PageSize, Total: len(filtered), HasNext: opsMorePages(end, len(filtered))}
}

// opsMorePages reports whether there is a page after the one ending at end.
// end == total means this page consumed the final item, so there is no next
// page; only a strictly-smaller end leaves more to show.
func opsMorePages(end, total int) bool { return end < total }
