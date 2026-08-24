package store

import "go.etcd.io/bbolt"

var (
	bucketName = []byte("dkvs")
)

type Store struct {
	db *bbolt.DB
}

func NewStore(dbLocation string) (*Store, error) {
	db, err := bbolt.Open(dbLocation, 0600, nil)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Get(key string) ([]byte, error) {
	var result []byte

	err := s.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			return nil
		}

		value := bucket.Get([]byte(key))
		if value == nil {
			return nil
		}

		result = append([]byte(nil), value...)
		return nil
	})

	return result, err
}

func (s *Store) Put(key string, value []byte) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists(bucketName)
		if err != nil {
			return err
		}

		return bucket.Put([]byte(key), value)
	})
}
