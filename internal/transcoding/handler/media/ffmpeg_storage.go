package media

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type InputOutputStorage interface {
	PrepareInput(ctx context.Context, input InputRef) (localPath string, cleanup func(), err error)
	PublishOutputFile(ctx context.Context, file PublishedFile) (*PublishedOutput, error)
}

type PublishedFile struct {
	LocalPath   string
	OutputType  string
	BucketHint  string
	ObjectKey   string
	ContentType string
}

type PublishedOutput struct {
	Bucket    string
	ObjectKey string
	SizeBytes *int64
}

type LocalFSStorage struct {
	InputRoot  string
	OutputRoot string
}

func NewLocalFSStorage(inputRoot, outputRoot string) *LocalFSStorage {
	return &LocalFSStorage{
		InputRoot:  inputRoot,
		OutputRoot: outputRoot,
	}
}

func (s *LocalFSStorage) PrepareInput(ctx context.Context, input InputRef) (string, func(), error) {
	if input.ObjectKey == "" {
		return "", nil, fmt.Errorf("empty object key")
	}

	localPath := filepath.Join(s.InputRoot, filepath.FromSlash(input.ObjectKey))
	if _, err := os.Stat(localPath); err != nil {
		return "", nil, fmt.Errorf("input file not found: %w", err)
	}

	return localPath, func() {}, nil
}

func (s *LocalFSStorage) PublishOutputFile(ctx context.Context, file PublishedFile) (*PublishedOutput, error) {
	dest := filepath.Join(s.OutputRoot, filepath.FromSlash(file.ObjectKey))

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return nil, err
	}

	srcF, err := os.Open(file.LocalPath)
	if err != nil {
		return nil, err
	}
	defer srcF.Close()

	dstF, err := os.Create(dest)
	if err != nil {
		return nil, err
	}
	defer dstF.Close()

	n, err := io.Copy(dstF, srcF)
	if err != nil {
		return nil, err
	}

	size := n
	return &PublishedOutput{
		Bucket:    file.BucketHint,
		ObjectKey: file.ObjectKey,
		SizeBytes: &size,
	}, nil
}
