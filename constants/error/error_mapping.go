package error

// fungsi ini digunakan untuk me mapping error-error yang ada di general error dan user error, yang nantinya error ini di satukan variable allerrors, lalu di looping. jika ada error yang sama dengan error yang ada di general error atau user error maka return true, jika tidak return false
func ErrMapping(err error) bool {
	// allErrors := make([]error, 0)
	// allErrors = append(append(GeneralErrors[:], UserErrors[:]...))

	allErrors := append(GeneralErrors, UserErrors...) // bisa langsung

	for _, item := range allErrors {
		if err.Error() == item.Error() {
			return true
		}
	}

	return false
}
