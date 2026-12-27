//go:build darwin && !cgo && !ci && !wasm && !test_web_driver && !mobile && !tinygo

package app

// newSecretStore returns the portable encrypted store in the cgo-free build.
func (a *fyneApp) newSecretStore(password []byte) secretStore {
	return a.newEncryptedSecretStore(password)
}
