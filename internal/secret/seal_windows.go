package secret

import (
	"bytes"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows encrypts with a key tied to the signed-in user, so a copied file is useless.
func seal(content []byte) ([]byte, error) {
	var sealed windows.DataBlob
	err := windows.CryptProtectData(blobOf(content), nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &sealed)
	if err != nil {
		return nil, err
	}
	return take(sealed)
}

func open(sealed []byte) ([]byte, error) {
	if len(sealed) == 0 {
		return nil, errors.New("the saved password file is empty")
	}
	var content windows.DataBlob
	err := windows.CryptUnprotectData(blobOf(sealed), nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &content)
	if err != nil {
		return nil, err
	}
	return take(content)
}

func blobOf(content []byte) *windows.DataBlob {
	return &windows.DataBlob{Size: uint32(len(content)), Data: &content[0]}
}

// take copies memory that Windows allocated, then gives it back.
func take(blob windows.DataBlob) ([]byte, error) {
	content := bytes.Clone(unsafe.Slice(blob.Data, blob.Size))
	_, err := windows.LocalFree(windows.Handle(unsafe.Pointer(blob.Data)))
	return content, err
}
