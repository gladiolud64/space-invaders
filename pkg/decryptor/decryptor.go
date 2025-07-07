package decryptor

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

type Decryptor struct {
	encoded []byte
}

func NewDecryptor(encoded []byte) *Decryptor {
	d := &Decryptor{encoded: encoded}
	return d
}

func (d *Decryptor) Decrypt() ([]byte, error) {
	in := bytes.NewBuffer(d.encoded)
	out := &bytes.Buffer{}
	decryptedReader, err := zlib.NewReader(in)
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %v", err)
	}
	if _, err = io.Copy(out, decryptedReader); err != nil {
		return nil, fmt.Errorf("failed to copy data to out buffer: %v", err)
	}

	return out.Bytes(), nil
}
