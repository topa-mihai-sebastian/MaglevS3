package storage

type Storage interface {
	Put(hash [32]byte, data []byte) error
	Has(hash [32]byte) (bool, error)
	Get(hash [32]byte) ([]byte, error)
}
