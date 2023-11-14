package u_error

func Recover(callback func(interface{})) {
	// https://stackoverflow.com/questions/52103182/how-to-get-the-stacktrace-of-a-panic-and-store-as-a-variable
	if r := recover(); r != nil {
		// TODO: reidenzon - Something interesting!
		if callback != nil {
			callback(r)
		}
	}
}
