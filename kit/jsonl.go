package kit

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
)

type JSONLStore struct {
	file *os.File
}

func OpenJSONL[T any](path string) (*JSONLStore, []T, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	records, err := readRecords[T](path)
	if err != nil {
		return nil, nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, nil, err
	}
	return &JSONLStore{file: file}, records, terminate(file)
}

func (s *JSONLStore) Append(rec any) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = s.file.Write(append(line, '\n'))
	return err
}

func (s *JSONLStore) Close() {
	s.file.Close()
}

func readRecords[T any](path string) ([]T, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseRecords[T](bufio.NewScanner(file))
}

func parseRecords[T any](scanner *bufio.Scanner) ([]T, error) {
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	var records []T
	for scanner.Scan() {
		var rec T
		if json.Unmarshal(scanner.Bytes(), &rec) == nil {
			records = append(records, rec)
		}
	}
	return records, scanner.Err()
}

func terminate(file *os.File) error {
	info, err := file.Stat()
	if err != nil || info.Size() == 0 {
		return err
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, info.Size()-1); err != nil || last[0] == '\n' {
		return err
	}
	_, err = file.Write([]byte{'\n'})
	return err
}
