package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type layout struct {
	root, snapshots, audit, idempotency string
}

func prepareLayout(root string) (layout, error) {
	root = filepath.Clean(root)
	if strings.TrimSpace(root) == "" || root == "." {
		return layout{}, fmt.Errorf("数据目录必须明确指定")
	}
	l := layout{root: root, snapshots: filepath.Join(root, "snapshots"), audit: filepath.Join(root, "audit.jsonl"), idempotency: filepath.Join(root, "idempotency")}
	for _, dir := range []string{l.root, l.snapshots, l.idempotency} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return layout{}, err
		}
	}
	return l, nil
}

func safeName(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func atomicJSON(path string, value any) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".commit-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
