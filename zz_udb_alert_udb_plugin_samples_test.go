package udb_plugin_samples

func udbAlertValue[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
