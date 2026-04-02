package api

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

const localStorageScheme = "local://"

func localArtifactReference(parts ...string) string {
	return localStorageScheme + filepath.ToSlash(filepath.Join(parts...))
}

func isLocalArtifact(ref string) bool {
	return strings.HasPrefix(ref, localStorageScheme)
}

func resolveLocalArtifactPath(ref string) string {
	relative := strings.TrimPrefix(ref, localStorageScheme)
	return filepath.Join(localStorageRoot(), filepath.FromSlash(relative))
}

func localStorageRoot() string {
	if dir := os.Getenv("LOCAL_STORAGE_DIR"); dir != "" {
		return dir
	}

	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Join(".", ".localdata")
	}

	switch filepath.Base(cwd) {
	case "backend", "workers", "frontend":
		return filepath.Join(filepath.Dir(cwd), ".localdata")
	default:
		return filepath.Join(cwd, ".localdata")
	}
}

func copyFile(srcPath, dstPath string) error {
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}

	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}

	return nil
}
