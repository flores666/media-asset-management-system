package contracts

type InitUploadRequest struct {
	FileName    string
	FileSize    int64
	ContentType string
	ChunkSize   int
}

type CompleteUploadRequest struct {
	Parts []CompleteUploadPart
}

type CompleteUploadPart struct {
	PartNumber int
	Etag       string
}
