package objectstore

import "context"

type ObjectStore interface {
	DownloadToFile(ctx context.Context, bucket, objectKey string) (string, error)
	UploadFile(ctx context.Context, bucket, objectKey, localPath, contentType string) (int64, error)
}
