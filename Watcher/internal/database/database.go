package database

import (
	"errors"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"
)

var database *bolt.DB
var bucket []byte = []byte("kv")

func InitDatabase() error {
	db, err := bolt.Open("data.db", 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		return err
	}
	database = db

	return nil
}

func AddHash(filename string, hash string) error {
	if database == nil {
		return errors.New("Database has not been initalized!")
	}

	err := database.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		return b.Put([]byte(filename), []byte(hash))
	})
	if err != nil {
		return err
	}

	return nil
}

func GetFilenameHash(filename string) (string, error) {
	if database == nil {
		return "", errors.New("Database has not been initalized!")
	}

	foundHash := ""

	err := database.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		if b == nil {
			return fmt.Errorf("bucket %q not found", bucket)
		}
		videoHash := string(b.Get([]byte(filename)))
		foundHash = videoHash
		return nil
	})
	if err != nil {
		return "", err
	}

	return foundHash, nil
}

func GetAllFilenames() (map[string]struct{}, error) {
	if database == nil {
		return nil, errors.New("Database has not been initalized!")
	}

	values := make(map[string]struct{}, 0)

	err := database.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		if b == nil {
			return fmt.Errorf("bucket %q not found", bucket)
		}
		return b.ForEach(func(k, v []byte) error {
			values[string(k)] = struct{}{}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}

	return values, nil
}

func GetAllHashes() ([]string, error) {
	if database == nil {
		return nil, errors.New("Database has not been initalized!")
	}
	values := make([]string, 0)

	err := database.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		if b == nil {
			return fmt.Errorf("bucket %q not found", bucket)
		}
		return b.ForEach(func(k, v []byte) error {
			values = append(values, string(v))
			return nil
		})
	})
	if err != nil {
		return nil, err
	}

	return values, nil
}

func RemoveHash(filename string) error {
	if database == nil {
		return errors.New("Database has not been initalized!")
	}

	return database.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucket))
		if b == nil {
			return fmt.Errorf("bucket %q not found", bucket)
		}
		return b.Delete([]byte(filename))
	})
}
