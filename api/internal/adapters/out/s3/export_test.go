package s3

// SetListPageSize lowers how many keys one listing asks for, so the pagination loop of
// List can be proven with three objects instead of the thousand a real page holds. The
// previous value is restored by the returned function.
func SetListPageSize(n int32) func() {
	previous := listPageSize
	listPageSize = n
	return func() { listPageSize = previous }
}
