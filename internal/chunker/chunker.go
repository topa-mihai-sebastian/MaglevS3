package chunker

import (
	"crypto/sha256"
	"errors"
	"io"
)

const chunkSize = 4 << 20

type Chunk struct {
	Hash [32]byte
	Data []byte
}

func Split(r io.Reader, onChunk func(c Chunk) error) error {
	buf := make([]byte, chunkSize)

	for {
		n, err := io.ReadFull(r, buf)
		if err == nil {
			// s-au citit exact 4 mb
			hash := sha256.Sum256(buf[:n])
			c := Chunk{hash, buf[:n]}

			if err := onChunk(c); err != nil {
				return err
			}
		} else if errors.Is(err, io.ErrUnexpectedEOF) {
			// ultima bucata a fost mai mica de 4mb
			hash := sha256.Sum256(buf[:n])
			c := Chunk{hash, buf[:n]}

			if err := onChunk(c); err != nil {
				return err
			}
			return nil
		} else if err == io.EOF {
			// nu s-a mai citit nimic
			return nil
		} else {
			// o alta eroare
			return err
		}
	}
}
