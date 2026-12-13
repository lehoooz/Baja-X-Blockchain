package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lehoooz/Baja-X-Blockchain/internal/blockchain"
)

// JSONStore menyimpan rantai blok ke satu file JSON.
type JSONStore struct {
	path string
}

func NewJSONStore(path string) *JSONStore {
	return &JSONStore{path: path}
}

// Load membaca blok tersimpan. Kalau file belum ada, hasilnya kosong.
func (s *JSONStore) Load() ([]blockchain.Block, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var blocks []blockchain.Block
	if err := json.Unmarshal(data, &blocks); err != nil {
		return nil, err
	}
	return blocks, nil
}

// Save menulis blok secara aman lewat file sementara lalu rename.
func (s *JSONStore) Save(blocks []blockchain.Block) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(blocks, "", "  ")
	if err != nil {
		return err
	}
	sementara := s.path + ".tmp"
	if err := os.WriteFile(sementara, data, 0o644); err != nil {
		return err
	}
	return os.Rename(sementara, s.path)
}
