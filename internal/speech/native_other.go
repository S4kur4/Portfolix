//go:build !darwin

package speech

func loadNativeBackend() Backend {
	return nil
}

func openDarwinDylib(path string) (Backend, error) {
	return nil, nil
}
